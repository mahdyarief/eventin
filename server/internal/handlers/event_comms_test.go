package handlers

import (
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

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

func TestShouldSyncTicketReminders(t *testing.T) {
	valid := models.Event{
		ID:       uuid.New(),
		Status:   models.EventStatusPublished,
		StartsAt: time.Now().UTC().Add(48 * time.Hour),
		Timezone: "Asia/Jakarta",
	}
	if !shouldSyncTicketReminders(valid) {
		t.Errorf("valid published event should sync reminders")
	}

	closed := valid
	closed.Status = models.EventStatusClosed
	if !shouldSyncTicketReminders(closed) {
		t.Errorf("valid closed event should sync reminders")
	}

	cases := []struct {
		name  string
		event models.Event
	}{
		{"missing id", models.Event{Status: models.EventStatusPublished, StartsAt: valid.StartsAt, Timezone: valid.Timezone}},
		{"draft status", models.Event{ID: valid.ID, Status: models.EventStatusDraft, StartsAt: valid.StartsAt, Timezone: valid.Timezone}},
		{"cancelled status", models.Event{ID: valid.ID, Status: models.EventStatusCancelled, StartsAt: valid.StartsAt, Timezone: valid.Timezone}},
		{"empty starts_at", models.Event{ID: valid.ID, Status: models.EventStatusPublished, Timezone: valid.Timezone}},
		{"empty timezone", models.Event{ID: valid.ID, Status: models.EventStatusPublished, StartsAt: valid.StartsAt, Timezone: "  "}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if shouldSyncTicketReminders(tc.event) {
				t.Errorf("%s must not sync reminders", tc.name)
			}
		})
	}
}
