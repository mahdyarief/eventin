package webhooks

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/google/uuid"
)

func TestValidateURLBlocksInternalHosts(t *testing.T) {
	blocked := []string{
		"http://127.0.0.1/hook", "https://localhost/hook", "http://[::1]/hook",
		"http://169.254.169.254/latest/meta-data", "http://10.0.0.5/", "http://192.168.1.1/",
		"http://172.16.0.1/", "http://100.64.0.1/", "http://0.0.0.0/", "http://[::ffff:127.0.0.1]/",
		"ftp://93.184.216.34/", "https://user:pass@93.184.216.34/", "not a url", "https:///nohost",
	}
	for _, raw := range blocked {
		if err := ValidateURL(context.Background(), raw); !errors.Is(err, ErrBlockedURL) {
			t.Errorf("ValidateURL(%q) = %v, want ErrBlockedURL", raw, err)
		}
	}
	for _, raw := range []string{"https://93.184.216.34/hook", "http://8.8.8.8:8080/x"} {
		if err := ValidateURL(context.Background(), raw); err != nil {
			t.Errorf("ValidateURL(%q) = %v, want nil", raw, err)
		}
	}
}

func TestSignAndVerify(t *testing.T) {
	body := []byte(`{"event":"ticket.created"}`)
	sig := Sign("s3cret", body)
	if !Verify("s3cret", body, sig) {
		t.Fatal("signature must verify with the same secret and body")
	}
	// Known vector: HMAC-SHA256("key", "The quick brown fox jumps over the lazy dog").
	want := "sha256=f7bc83f430538424b13298e6aa6fb143ef4d59a14946175997479dbc2d1a3cd8"
	if got := Sign("key", []byte("The quick brown fox jumps over the lazy dog")); got != want {
		t.Fatalf("Sign = %s, want %s", got, want)
	}
	for _, bad := range []struct{ secret, body, header string }{
		{"other", string(body), sig},
		{"s3cret", string(body) + " ", sig},
		{"s3cret", string(body), sig[len("sha256="):]},
	} {
		if Verify(bad.secret, []byte(bad.body), bad.header) {
			t.Errorf("Verify(%+v) = true", bad)
		}
	}
}

type fakeStore struct {
	targets []Target
	mu      sync.Mutex
	results map[uuid.UUID]Result
}

func (s *fakeStore) ActiveTargets(context.Context, string) ([]Target, error) { return s.targets, nil }

func (s *fakeStore) RecordDelivery(_ context.Context, id uuid.UUID, r Result) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.results[id] = r
	return nil
}

func TestDispatchSignsBodyAndRecordsResult(t *testing.T) {
	var got *http.Request
	var gotBody []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got, gotBody = r, mustRead(t, r.Body)
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	id := uuid.New()
	store := &fakeStore{targets: []Target{{ID: id, URL: srv.URL, Secret: "whsec_test"}}, results: map[uuid.UUID]Result{}}
	d := &Dispatcher{Store: store, Client: srv.Client()}
	if err := d.Dispatch(context.Background(), "ticket.created", map[string]string{"code": "A1"}); err != nil {
		t.Fatal(err)
	}
	if got.Header.Get(HeaderEvent) != "ticket.created" || got.Header.Get(HeaderDelivery) == "" {
		t.Fatalf("missing event headers: %v", got.Header)
	}
	if !Verify("whsec_test", gotBody, got.Header.Get(HeaderSignature)) {
		t.Fatal("receiver could not verify the signature")
	}
	if r := store.results[id]; r.Status != http.StatusNoContent || r.Error != "" {
		t.Fatalf("recorded %+v", r)
	}
}

func TestSafeClientRefusesLoopbackAtDialTime(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		t.Error("loopback server must not be reached")
	}))
	defer srv.Close()

	id := uuid.New()
	store := &fakeStore{targets: []Target{{ID: id, URL: srv.URL, Secret: "whsec_test"}}, results: map[uuid.UUID]Result{}}
	if err := New(store, nil).Dispatch(context.Background(), "ticket.created", nil); err != nil {
		t.Fatal(err)
	}
	r := store.results[id]
	if r.Status != 0 || r.Error == "" {
		t.Fatalf("want a dial failure, recorded %+v", r)
	}
}

func mustRead(t *testing.T, r io.Reader) []byte {
	t.Helper()
	b, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	return b
}
