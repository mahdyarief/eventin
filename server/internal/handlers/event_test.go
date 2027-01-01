package handlers

import (
	"math"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"eventin/internal/models"
)

func validEventForTest() models.Event {
	now := time.Date(2026, 12, 27, 10, 0, 0, 0, time.UTC)
	return models.Event{
		Slug:                 "kajian-jumat",
		Title:                "Kajian Jumat",
		Speaker:              "Ustadz Fulan",
		Location:             "Masjid Utama",
		Gate:                 "Pintu A",
		StartsAt:             now.Add(24 * time.Hour),
		Timezone:             "Asia/Jakarta",
		RegistrationOpensAt:  now,
		RegistrationClosesAt: now.Add(12 * time.Hour),
		Capacity:             100,
		Status:               models.EventStatusDraft,
	}
}

func TestValidateEventStatus(t *testing.T) {
	for _, tc := range []struct {
		name    string
		id      uuid.UUID
		status  string
		invalid bool
	}{
		{"new draft", uuid.Nil, models.EventStatusDraft, false},
		{"new published", uuid.Nil, models.EventStatusPublished, false},
		{"new closed", uuid.Nil, models.EventStatusClosed, false},
		{"new cancelled rejected", uuid.Nil, models.EventStatusCancelled, true},
		{"new archived rejected", uuid.Nil, models.EventStatusArchived, true},
		{"existing cancelled accepted", uuid.New(), models.EventStatusCancelled, false},
		{"existing archived accepted", uuid.New(), models.EventStatusArchived, false},
		{"unknown status rejected", uuid.New(), "deleted", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ev := validEventForTest()
			ev.ID = tc.id
			ev.Status = tc.status
			err := validateEvent(&ev)
			if (err != nil) != tc.invalid {
				t.Fatalf("validateEvent(id=%v, status=%q) err = %v, want invalid=%v", tc.id, tc.status, err, tc.invalid)
			}
		})
	}
}

func TestValidateEventPrice(t *testing.T) {
	for price, ok := range map[int]bool{0: true, 50_000: true, math.MaxInt32: true, -1: false, math.MaxInt32 + 1: false} {
		ev := validEventForTest()
		ev.Price = price
		if err := validateEvent(&ev); (err == nil) != ok {
			t.Errorf("price %d: err = %v, want ok=%v", price, err, ok)
		}
	}
}

func TestNormalizeCancelReason(t *testing.T) {
	for _, tc := range []struct {
		name    string
		input   string
		want    string
		invalid bool
	}{
		{"empty", "", "", false},
		{"trimmed", "  Cuaca buruk  ", "Cuaca buruk", false},
		{"exact max", strings.Repeat("a", 500), strings.Repeat("a", 500), false},
		{"too long", strings.Repeat("a", 501), "", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := normalizeCancelReason(tc.input)
			if got != tc.want || (err != nil) != tc.invalid {
				t.Fatalf("normalizeCancelReason(%d bytes) = %q, %v", len(tc.input), got, err)
			}
		})
	}
}

func TestValidateEventDescriptionSanitized(t *testing.T) {
	ev := validEventForTest()
	ev.DescriptionHTML = `<p onclick="evil()">Info</p><script>alert(1)</script>`
	if err := validateEvent(&ev); err != nil {
		t.Fatalf("validateEvent() unexpected error: %v", err)
	}
	if ev.DescriptionHTML != `<p>Info</p>` {
		t.Fatalf("DescriptionHTML = %q, want %q", ev.DescriptionHTML, `<p>Info</p>`)
	}

	over := validEventForTest()
	over.DescriptionHTML = strings.Repeat("a", maxDescriptionBytes+1)
	if err := validateEvent(&over); err == nil {
		t.Fatalf("expected error for oversized description")
	}
}
