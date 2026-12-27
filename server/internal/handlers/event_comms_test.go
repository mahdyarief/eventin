package handlers

import (
	"strings"
	"testing"

	"eventin/internal/models"
)

func TestValidateAnnouncementRequest(t *testing.T) {
	req := models.EventAnnouncementRequest{
		Subject: "  Perubahan Jadwal  ",
		Message: "  Acara mundur 30 menit.  ",
	}
	if err := validateAnnouncementRequest(&req); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if req.Subject != "Perubahan Jadwal" || req.Message != "Acara mundur 30 menit." {
		t.Errorf("expected trimmed fields, got %+v", req)
	}
	if req.IdempotencyKey == "" {
		t.Errorf("expected generated idempotency key")
	}

	cases := []struct {
		name string
		req  models.EventAnnouncementRequest
	}{
		{"empty subject", models.EventAnnouncementRequest{Subject: " ", Message: "ok"}},
		{"subject too long", models.EventAnnouncementRequest{Subject: strings.Repeat("a", 161), Message: "ok"}},
		{"empty message", models.EventAnnouncementRequest{Subject: "ok", Message: "  "}},
		{"message too long", models.EventAnnouncementRequest{Subject: "ok", Message: strings.Repeat("a", 5001)}},
		{"key too long", models.EventAnnouncementRequest{Subject: "ok", Message: "ok", IdempotencyKey: strings.Repeat("k", 121)}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := tc.req
			if err := validateAnnouncementRequest(&r); err == nil {
				t.Fatalf("expected error for %s", tc.name)
			}
		})
	}
}

func TestIsSchedulableEventStatus(t *testing.T) {
	if !isSchedulableEventStatus(models.EventStatusPublished) {
		t.Errorf("published must be schedulable")
	}
	if !isSchedulableEventStatus(models.EventStatusClosed) {
		t.Errorf("closed must be schedulable")
	}
	for _, s := range []string{models.EventStatusDraft, models.EventStatusCancelled, models.EventStatusArchived} {
		if isSchedulableEventStatus(s) {
			t.Errorf("%s must not be schedulable", s)
		}
	}
}
