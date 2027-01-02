package mcpserver_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"eventin/internal/mcpserver"
)

const (
	testAPIKey    = "evk_test_synthetic_key_only"
	testPublicURL = "https://acara.example.com"
	testVersion   = "1.2.3-test"
)

type recordedCall struct {
	key    string
	method string
	path   string
	body   any
}

type fakeCaller struct {
	mu               sync.Mutex
	calls            []recordedCall
	retryAfter       string
	handle           func(ctx context.Context, key, method, path string, body any) (int, []byte, error)
	handleRetryAfter func(ctx context.Context, key, method, path string, body any) (int, []byte, string, error)
}

func (f *fakeCaller) Call(ctx context.Context, key, method, path string, body any) (int, []byte, error) {
	status, resp, _, err := f.CallWithRetryAfter(ctx, key, method, path, body)
	return status, resp, err
}

func (f *fakeCaller) CallWithRetryAfter(ctx context.Context, key, method, path string, body any) (int, []byte, string, error) {
	f.mu.Lock()
	f.calls = append(f.calls, recordedCall{key: key, method: method, path: path, body: body})
	fn := f.handle
	fnRetry := f.handleRetryAfter
	retryAfter := f.retryAfter
	f.mu.Unlock()
	if fnRetry != nil {
		return fnRetry(ctx, key, method, path, body)
	}
	if fn == nil {
		return http.StatusInternalServerError, []byte(`{"message":"unconfigured fake caller"}`), "", nil
	}
	status, resp, err := fn(ctx, key, method, path, body)
	return status, resp, retryAfter, err
}

func (f *fakeCaller) snapshot() []recordedCall {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]recordedCall, len(f.calls))
	copy(out, f.calls)
	return out
}

type keyRoundTripper struct {
	base http.RoundTripper
	key  string
}

func (rt keyRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	cloned := req.Clone(req.Context())
	if rt.key != "" {
		cloned.Header.Set("X-API-Key", rt.key)
	}
	return rt.base.RoundTrip(cloned)
}

func newTestClient(t *testing.T, caller mcpserver.Caller, key string) (*mcp.ClientSession, *httptest.Server) {
	t.Helper()
	handler := mcpserver.New(caller, mcpserver.Options{
		Version:   testVersion,
		PublicURL: testPublicURL,
	})
	ts := httptest.NewServer(handler)
	t.Cleanup(ts.Close)

	httpClient := &http.Client{
		Transport: keyRoundTripper{
			base: ts.Client().Transport,
			key:  key,
		},
	}
	transport := &mcp.StreamableClientTransport{
		Endpoint:             ts.URL,
		HTTPClient:           httpClient,
		DisableStandaloneSSE: true,
	}
	client := mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "0.1.0"}, nil)
	session, err := client.Connect(context.Background(), transport, nil)
	if err != nil {
		t.Fatalf("connect MCP client: %v", err)
	}
	t.Cleanup(func() { _ = session.Close() })
	return session, ts
}

func resultText(t *testing.T, res *mcp.CallToolResult) string {
	t.Helper()
	if len(res.Content) == 0 {
		return ""
	}
	tc, ok := res.Content[0].(*mcp.TextContent)
	if !ok {
		t.Fatalf("expected TextContent, got %T", res.Content[0])
	}
	return tc.Text
}

func structuredJSON(t *testing.T, res *mcp.CallToolResult) map[string]any {
	t.Helper()
	raw, err := json.Marshal(res.StructuredContent)
	if err != nil {
		t.Fatalf("marshal structured content: %v", err)
	}
	var out map[string]any
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("unmarshal structured content: %v", err)
	}
	return out
}

func TestGetMethodNotAllowed(t *testing.T) {
	handler := mcpserver.New(&fakeCaller{}, mcpserver.Options{Version: testVersion, PublicURL: testPublicURL})
	ts := httptest.NewServer(handler)
	defer ts.Close()

	resp, err := ts.Client().Get(ts.URL)
	if err != nil {
		t.Fatalf("GET handler: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusMethodNotAllowed {
		t.Fatalf("expected status 405, got %d", resp.StatusCode)
	}
}

func TestToolsListContractAndUnknownFields(t *testing.T) {
	caller := &fakeCaller{}
	session, _ := newTestClient(t, caller, testAPIKey)

	initRes := session.InitializeResult()
	if initRes == nil || initRes.ServerInfo == nil {
		t.Fatal("missing initialize result server info")
	}
	if initRes.ServerInfo.Name != "eventin" || initRes.ServerInfo.Version != testVersion {
		t.Fatalf("unexpected server info: %+v", initRes.ServerInfo)
	}

	listed, err := session.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatalf("tools/list: %v", err)
	}

	wantNames := []string{"get_event", "get_installation_info", "get_site_identity", "list_events"}
	gotNames := make([]string, 0, len(listed.Tools))
	for _, tool := range listed.Tools {
		gotNames = append(gotNames, tool.Name)
		if tool.Annotations == nil || !tool.Annotations.ReadOnlyHint {
			t.Errorf("tool %q must set readOnlyHint=true", tool.Name)
		}
		schema, ok := tool.InputSchema.(map[string]any)
		if !ok {
			t.Fatalf("tool %q inputSchema type %T, want map[string]any", tool.Name, tool.InputSchema)
		}
		if ap, exists := schema["additionalProperties"]; !exists || ap != false {
			t.Errorf("tool %q inputSchema must set additionalProperties=false, got %v", tool.Name, ap)
		}
		if tool.Name == "get_event" {
			desc := strings.ToLower(tool.Description)
			if !strings.Contains(desc, "description_html") || !strings.Contains(desc, "data") || !strings.Contains(desc, "instruksi") {
				t.Errorf("get_event description should mention description_html and data/not-instructions warning, got %q", tool.Description)
			}
		}
	}
	slices.Sort(gotNames)
	if !slices.Equal(gotNames, wantNames) {
		t.Fatalf("tools/list names = %v, want %v", gotNames, wantNames)
	}

	// Verify the server actively rejects unknown arguments before invoking Caller.
	for _, tc := range []struct {
		name string
		args map[string]any
	}{
		{name: "get_installation_info", args: map[string]any{"extra": "x"}},
		{name: "get_site_identity", args: map[string]any{"extra": "x"}},
		{name: "list_events", args: map[string]any{"extra": "x"}},
		{name: "get_event", args: map[string]any{"event_id": "019b0000-0000-7000-8000-000000000001", "extra": "x"}},
	} {
		t.Run("reject_unknown_"+tc.name, func(t *testing.T) {
			res, err := session.CallTool(context.Background(), &mcp.CallToolParams{
				Name:      tc.name,
				Arguments: tc.args,
			})
			if err != nil {
				t.Fatalf("expected tool error (not protocol error), got: %v", err)
			}
			if !res.IsError {
				t.Fatalf("expected isError=true for unknown field on %s", tc.name)
			}
		})
	}
	if calls := caller.snapshot(); len(calls) != 0 {
		t.Fatalf("expected 0 caller invocations on rejected unknown fields, got %d", len(calls))
	}
}

func TestReadToolsHappyPaths(t *testing.T) {
	const eventID = "019b0000-0000-7000-8000-000000000001"
	caller := &fakeCaller{
		handle: func(_ context.Context, _, method, path string, _ any) (int, []byte, error) {
			switch method + " " + path {
			case "GET /api/v1/installation":
				return http.StatusOK, []byte(`{
					"data": {
						"version": "1.2.0",
						"commit": "abc1234",
						"storefront_schema_version": null,
						"capabilities": ["events.read"],
						"scopes": ["events.view"],
						"key_expires_at": null
					}
				}`), nil
			case "GET /api/v1/organizer":
				return http.StatusOK, []byte(`{
					"data": {
						"app_name": "Eventin Uji",
						"name": "Panitia Uji",
						"description": "Deskripsi uji",
						"contact": "uji@example.com"
					}
				}`), nil
			case "GET /api/v1/manage/events":
				return http.StatusOK, []byte(`{
					"data": [{
						"id": "` + eventID + `",
						"slug": "kajian-pagi",
						"title": "Kajian Pagi",
						"status": "published",
						"starts_at": "2027-02-01T01:00:00Z",
						"timezone": "Asia/Jakarta",
						"location": "Aula Utama",
						"attendees": [{"name": "RAHASIA"}]
					}]
				}`), nil
			case "GET /api/v1/events/" + eventID + "/summary":
				return http.StatusOK, []byte(`{
					"data": {
						"id": "` + eventID + `",
						"slug": "kajian-pagi",
						"title": "Kajian Pagi",
						"status": "published",
						"starts_at": "2027-02-01T01:00:00Z",
						"timezone": "Asia/Jakarta",
						"location": "Aula Utama",
						"description_html": "<p>Materi kajian</p>",
						"speaker": "Ustadz Uji",
						"capacity": 120,
						"price": 0,
						"theme_color": "#065f46",
						"is_private": true,
						"attendees": [{"name": "RAHASIA"}]
					}
				}`), nil
			default:
				return http.StatusNotFound, []byte(`{"message":"unexpected path"}`), nil
			}
		},
	}

	session, _ := newTestClient(t, caller, testAPIKey)

	t.Run("get_installation_info", func(t *testing.T) {
		res, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: "get_installation_info"})
		if err != nil || res.IsError {
			t.Fatalf("get_installation_info failed: err=%v res=%+v", err, res)
		}
		got := structuredJSON(t, res)
		want := map[string]any{
			"version":                   "1.2.0",
			"commit":                    "abc1234",
			"storefront_schema_version": nil,
			"capabilities":              []any{"events.read"},
			"scopes":                    []any{"events.view"},
			"key_expires_at":            nil,
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("get_installation_info output mismatch:\ngot:  %#v\nwant: %#v", got, want)
		}
	})

	t.Run("get_site_identity", func(t *testing.T) {
		res, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: "get_site_identity"})
		if err != nil || res.IsError {
			t.Fatalf("get_site_identity failed: err=%v res=%+v", err, res)
		}
		got := structuredJSON(t, res)
		want := map[string]any{
			"app_name":    "Eventin Uji",
			"name":        "Panitia Uji",
			"description": "Deskripsi uji",
			"contact":     "uji@example.com",
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("get_site_identity output mismatch:\ngot:  %#v\nwant: %#v", got, want)
		}
	})

	t.Run("list_events_strips_attendees", func(t *testing.T) {
		res, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: "list_events"})
		if err != nil || res.IsError {
			t.Fatalf("list_events failed: err=%v res=%+v", err, res)
		}
		raw := resultText(t, res)
		if strings.Contains(raw, "attendees") || strings.Contains(raw, "RAHASIA") {
			t.Fatalf("list_events leaked attendees field: %s", raw)
		}
		got := structuredJSON(t, res)
		want := map[string]any{
			"events": []any{
				map[string]any{
					"id":        eventID,
					"slug":      "kajian-pagi",
					"title":     "Kajian Pagi",
					"status":    "published",
					"starts_at": "2027-02-01T01:00:00Z",
					"timezone":  "Asia/Jakarta",
					"location":  "Aula Utama",
					"url":       testPublicURL + "/e/kajian-pagi",
				},
			},
			"total": float64(1),
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("list_events output mismatch:\ngot:  %#v\nwant: %#v", got, want)
		}
	})

	t.Run("get_event_strips_attendees", func(t *testing.T) {
		res, err := session.CallTool(context.Background(), &mcp.CallToolParams{
			Name:      "get_event",
			Arguments: map[string]any{"event_id": eventID},
		})
		if err != nil || res.IsError {
			t.Fatalf("get_event failed: err=%v res=%+v", err, res)
		}
		raw := resultText(t, res)
		if strings.Contains(raw, "attendees") || strings.Contains(raw, "RAHASIA") {
			t.Fatalf("get_event leaked attendees field: %s", raw)
		}
		got := structuredJSON(t, res)
		want := map[string]any{
			"id":               eventID,
			"slug":             "kajian-pagi",
			"title":            "Kajian Pagi",
			"status":           "published",
			"starts_at":        "2027-02-01T01:00:00Z",
			"timezone":         "Asia/Jakarta",
			"location":         "Aula Utama",
			"url":              testPublicURL + "/e/kajian-pagi",
			"description_html": "<p>Materi kajian</p>",
			"speaker":          "Ustadz Uji",
			"capacity":         float64(120),
			"price":            float64(0),
			"theme_color":      "#065f46",
			"is_private":       true,
			"version":          "",
			"banner_url":       "",
			"extra_links":      []any{},
		}
		for _, field := range []string{"speaker_id", "location_id", "ikhwan_capacity", "akhwat_capacity"} {
			want[field] = nil
		}
		for _, field := range []string{
			"subtitle", "organizer_name", "gate", "hijri_date", "end_time_label", "registration_opens_at", "registration_closes_at",
			"ikhwan_gate", "akhwat_gate", "consumption_field_key", "consumption_note", "cta_text", "ticket_holder_info",
		} {
			want[field] = ""
		}
		for _, field := range []string{"max_tickets_per_contact", "waitlist_offer_hours", "consumption_portions_per_person"} {
			want[field] = float64(0)
		}
		for _, field := range []string{
			"enable_area_quota", "allow_family_registration", "require_phone", "require_approval", "allow_reentry", "is_series", "consumption_enabled",
		} {
			want[field] = false
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("get_event output mismatch:\ngot:  %#v\nwant: %#v", got, want)
		}
	})

	calls := caller.snapshot()
	wantCalls := []recordedCall{
		{key: testAPIKey, method: http.MethodGet, path: "/api/v1/installation"},
		{key: testAPIKey, method: http.MethodGet, path: "/api/v1/organizer"},
		{key: testAPIKey, method: http.MethodGet, path: "/api/v1/manage/events"},
		{key: testAPIKey, method: http.MethodGet, path: "/api/v1/events/" + eventID + "/summary"},
	}
	if len(calls) != len(wantCalls) {
		t.Fatalf("got %d calls, want %d: %+v", len(calls), len(wantCalls), calls)
	}
	for i, want := range wantCalls {
		if calls[i].key != want.key || calls[i].method != want.method || calls[i].path != want.path {
			t.Errorf("call[%d] = %+v, want %+v", i, calls[i], want)
		}
	}
}
