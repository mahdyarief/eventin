package handlers

import (
	"strings"
	"testing"
	"time"

	"eventin/internal/lib/apperr"
	"eventin/internal/models"
)

func TestNormalizeWaitlistOfferHours(t *testing.T) {
	ev := models.Event{WaitlistOfferHours: 0}
	if err := normalizeWaitlistOfferHours(&ev); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ev.WaitlistOfferHours != models.DefaultWaitlistOfferHours {
		t.Fatalf("got %d, want %d", ev.WaitlistOfferHours, models.DefaultWaitlistOfferHours)
	}

	ev.WaitlistOfferHours = 48
	if err := normalizeWaitlistOfferHours(&ev); err != nil {
		t.Fatalf("unexpected error for valid hours: %v", err)
	}
	if ev.WaitlistOfferHours != 48 {
		t.Fatalf("got %d, want 48", ev.WaitlistOfferHours)
	}

	for _, invalid := range []int{-1, 169, 500} {
		ev.WaitlistOfferHours = invalid
		err := normalizeWaitlistOfferHours(&ev)
		if err == nil {
			t.Fatalf("expected error for %d hours", invalid)
		}
		if status, _ := apperr.From(err); status != 400 {
			t.Fatalf("expected 400 for %d hours, got %d", invalid, status)
		}
	}
}

func TestValidateWaitlistJoinRequest(t *testing.T) {
	req := models.WaitlistJoinRequest{
		Name:  "  Ahmad Fauzi  ",
		Email: "  Ahmad@Example.COM ",
		Phone: " 08123456789 ",
	}
	if err := validateWaitlistJoinRequest(&req); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if req.Name != "Ahmad Fauzi" || req.Email != "ahmad@example.com" || req.Phone != "08123456789" {
		t.Fatalf("unexpected normalized values: %+v", req)
	}

	cases := []struct {
		name string
		req  models.WaitlistJoinRequest
	}{
		{name: "empty name", req: models.WaitlistJoinRequest{Name: "   ", Email: "a@b.com"}},
		{name: "bad email", req: models.WaitlistJoinRequest{Name: "Ahmad", Email: "not-an-email"}},
		{name: "phone too long", req: models.WaitlistJoinRequest{Name: "Ahmad", Email: "a@b.com", Phone: "123456789012345678901234567890123"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := validateWaitlistJoinRequest(&tc.req)
			if err == nil {
				t.Fatal("expected error, got nil")
			}
			if status, _ := apperr.From(err); status != 400 {
				t.Fatalf("expected 400, got %d", status)
			}
		})
	}
}

func TestWaitlistOfferTextUsesIndonesianDate(t *testing.T) {
	expires := time.Date(2027, 8, 1, 2, 0, 0, 0, time.UTC)
	event := models.Event{Title: "Kajian Uji", Location: "Aula", Timezone: "Asia/Jakarta"}
	entry := models.WaitlistEntry{Name: "Siti", OfferExpiresAt: &expires}
	text := waitlistOfferText(event, entry, "https://situs.example/e/uji")
	if want := "sebelum Ahad, 1 Agustus 2027 · 09.00 WIB melalui"; !strings.Contains(text, want) {
		t.Errorf("text misses %q: %s", want, text)
	}
}
