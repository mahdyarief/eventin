package handlers

import (
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"eventin/internal/models"
)

func mustTime(t *testing.T, value string) time.Time {
	t.Helper()
	at, err := time.Parse(time.RFC3339, value)
	if err != nil {
		t.Fatal(err)
	}
	return at
}

func wantDateError(t *testing.T, err error, label string) {
	t.Helper()
	if err == nil || !strings.Contains(err.Error(), label+" harus antara tahun 2000 dan 2100") {
		t.Errorf("err = %v, want it to name %q", err, label)
	}
}

// Every date here is valid RFC 3339 whose UTC year differs from the written one.
func TestEventDatesAreBoundedInUTC(t *testing.T) {
	for _, tc := range []struct{ name, label, starts, opens, closes string }{
		{"start, year 10000", "Waktu mulai", "9999-12-31T23:59:59-01:00", "2027-01-01T00:00:00Z", "2027-01-02T00:00:00Z"},
		{"start, past the limit", "Waktu mulai", "2100-12-31T23:59:59-01:00", "2027-01-01T00:00:00Z", "2027-01-02T00:00:00Z"},
		{"start, before the limit", "Waktu mulai", "2000-01-01T00:00:00+07:00", "2027-01-01T00:00:00Z", "2027-01-02T00:00:00Z"},
		{"opens, year 10000", "Waktu buka pendaftaran", "2027-01-03T00:00:00Z", "9999-12-31T22:00:00-23:59", "9999-12-31T23:59:59-23:59"},
		{"opens, year -1", "Waktu buka pendaftaran", "2027-01-03T00:00:00Z", "0000-01-01T00:00:00+23:59", "2027-01-02T00:00:00Z"},
		{"closes, year 10000", "Waktu tutup pendaftaran", "2027-01-03T00:00:00Z", "2027-01-01T00:00:00Z", "9999-12-31T23:59:59-23:59"},
		{"edges", "", "2100-12-31T23:59:59Z", "2000-01-01T00:00:00Z", "2100-12-31T23:59:59Z"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ev := validEventForTest()
			ev.StartsAt, ev.RegistrationOpensAt, ev.RegistrationClosesAt = mustTime(t, tc.starts), mustTime(t, tc.opens), mustTime(t, tc.closes)
			err := validateEvent(&ev)
			if tc.label != "" {
				wantDateError(t, err, tc.label)
				return
			}
			if err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}

func TestSessionAndShiftDatesAreBounded(t *testing.T) {
	inRange := mustTime(t, "2027-01-03T00:00:00Z")
	for _, tc := range []struct {
		label      string
		start, end time.Time
	}{
		{"waktu mulai", mustTime(t, "0001-01-01T00:00:00-01:00"), inRange},
		{"waktu selesai", inRange, mustTime(t, "9999-12-31T23:59:59-01:00")},
	} {
		_, err := validateSessionInput(sessionInput{Title: "Kajian", StartsAt: tc.start, EndsAt: tc.end}, -1, "Sesi")
		wantDateError(t, err, "Sesi: "+tc.label)
		_, err = validateVolunteerShiftInput(models.VolunteerShiftInput{VolunteerID: uuid.New(), Task: "Jaga", StartsAt: tc.start, EndsAt: tc.end})
		wantDateError(t, err, "Giliran: "+tc.label)
	}
}

func TestCopiedEventDatesAreBounded(t *testing.T) {
	source := validEventForTest()
	far := mustTime(t, "9999-12-31T23:59:59-23:59")
	_, _, err := buildDuplicateEvent(source, duplicateEventRequest{StartsAt: &far})
	wantDateError(t, err, "Waktu mulai")
	_, _, err = buildDuplicateEvent(source, duplicateEventRequest{RegistrationClosesAt: &far})
	wantDateError(t, err, "Waktu tutup pendaftaran")

	source.StartsAt = mustTime(t, "2100-12-20T00:00:00Z")
	_, err = buildRecurringEvents(source, recurrenceRequest{Frequency: "weekly", Count: 2})
	wantDateError(t, err, "Waktu mulai")

	// A session may run past the event it belongs to.
	sessions := []models.EventSession{{StartsAt: source.StartsAt, EndsAt: source.StartsAt.Add(24 * time.Hour)}}
	_, err = shiftEventSessions(sessions, 11*24*time.Hour)
	wantDateError(t, err, "Sesi 1: waktu selesai")
}
