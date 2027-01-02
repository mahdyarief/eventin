package handlers

import (
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"eventin/internal/models"
)

func TestValidateSessionInput(t *testing.T) {
	loc, _ := time.LoadLocation("Asia/Jakarta")
	start := time.Date(2027, 1, 10, 8, 0, 0, 0, loc)
	end := time.Date(2027, 1, 10, 9, 30, 0, 0, loc)

	got, err := validateSessionInput(sessionInput{
		Title:     "  Sesi Pembukaan  ",
		StartsAt:  start,
		EndsAt:    end,
		Location:  "  Aula Utama ",
		Speaker:   "  Ustadz Ahmad ",
		SortOrder: 2,
	}, -1, "Sesi")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.Title != "Sesi Pembukaan" || got.Location != "Aula Utama" || got.Speaker != "Ustadz Ahmad" {
		t.Fatalf("fields not trimmed: %+v", got)
	}
	if !got.StartsAt.Equal(start) || !got.EndsAt.Equal(end) {
		t.Fatalf("timestamps mismatch: %+v", got)
	}
	if got.StartsAt.Location() != time.UTC || got.EndsAt.Location() != time.UTC {
		t.Fatalf("expected UTC timestamps, got %v / %v", got.StartsAt.Location(), got.EndsAt.Location())
	}
	if got.SortOrder != 2 {
		t.Fatalf("SortOrder = %d, want 2", got.SortOrder)
	}

	for _, tc := range []struct {
		name string
		in   sessionInput
	}{
		{"empty title", sessionInput{Title: "   ", StartsAt: start, EndsAt: end}},
		{"title too long", sessionInput{Title: strings.Repeat("a", maxSessionTitleRunes+1), StartsAt: start, EndsAt: end}},
		{"location too long", sessionInput{Title: "Sesi", Location: strings.Repeat("a", maxSessionLocRunes+1), StartsAt: start, EndsAt: end}},
		{"speaker too long", sessionInput{Title: "Sesi", Speaker: strings.Repeat("a", maxSessionSpeakerRunes+1), StartsAt: start, EndsAt: end}},
		{"missing start", sessionInput{Title: "Sesi", EndsAt: end}},
		{"missing end", sessionInput{Title: "Sesi", StartsAt: start}},
		{"end equals start", sessionInput{Title: "Sesi", StartsAt: start, EndsAt: start}},
		{"end before start", sessionInput{Title: "Sesi", StartsAt: end, EndsAt: start}},
		{"negative order", sessionInput{Title: "Sesi", StartsAt: start, EndsAt: end, SortOrder: -1}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := validateSessionInput(tc.in, -1, "Sesi"); err == nil {
				t.Fatalf("expected error for %s", tc.name)
			}
		})
	}
}

func TestValidateReplaceSessions(t *testing.T) {
	base := time.Date(2027, 1, 10, 1, 0, 0, 0, time.UTC)

	empty, err := validateReplaceSessions(replaceSessionsRequest{Sessions: []sessionInput{}})
	if err != nil || len(empty) != 0 {
		t.Fatalf("expected empty slice allowed, got len=%d err=%v", len(empty), err)
	}

	got, err := validateReplaceSessions(replaceSessionsRequest{
		Sessions: []sessionInput{
			{Title: "Pembukaan", StartsAt: base, EndsAt: base.Add(30 * time.Minute), SortOrder: 9},
			{Title: "Materi Inti", StartsAt: base.Add(30 * time.Minute), EndsAt: base.Add(90 * time.Minute), SortOrder: 4},
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 2 || got[0].SortOrder != 0 || got[1].SortOrder != 1 {
		t.Fatalf("expected sequential sort orders 0,1; got %+v", got)
	}

	tooMany := make([]sessionInput, maxEventSessions+1)
	for i := range tooMany {
		tooMany[i] = sessionInput{
			Title:    "Sesi",
			StartsAt: base,
			EndsAt:   base.Add(time.Hour),
		}
	}
	if _, err := validateReplaceSessions(replaceSessionsRequest{Sessions: tooMany}); err == nil {
		t.Fatalf("expected error when exceeding maxEventSessions")
	}

	if _, err := validateReplaceSessions(replaceSessionsRequest{
		Sessions: []sessionInput{
			{Title: "Valid", StartsAt: base, EndsAt: base.Add(time.Hour)},
			{Title: "Invalid", StartsAt: base.Add(time.Hour), EndsAt: base},
		},
	}); err == nil {
		t.Fatalf("expected error for invalid session time range")
	}

	existingID := uuid.New()
	preserved, err := validateReplaceSessions(replaceSessionsRequest{
		Sessions: []sessionInput{
			{ID: &existingID, Title: "Sesi Lama", StartsAt: base, EndsAt: base.Add(time.Hour)},
			{Title: "Sesi Baru", StartsAt: base.Add(time.Hour), EndsAt: base.Add(2 * time.Hour)},
		},
	})
	if err != nil {
		t.Fatalf("unexpected error preserving session ID: %v", err)
	}
	if preserved[0].ID != existingID || preserved[1].ID != uuid.Nil {
		t.Fatalf("expected IDs [%s, nil], got [%s, %s]", existingID, preserved[0].ID, preserved[1].ID)
	}

	if _, err := validateReplaceSessions(replaceSessionsRequest{
		Sessions: []sessionInput{
			{ID: &existingID, Title: "Duplikat 1", StartsAt: base, EndsAt: base.Add(time.Hour)},
			{ID: &existingID, Title: "Duplikat 2", StartsAt: base.Add(time.Hour), EndsAt: base.Add(2 * time.Hour)},
		},
	}); err == nil {
		t.Fatalf("expected error for duplicate session IDs")
	}
}

func TestShiftEventSessions(t *testing.T) {
	if got, err := shiftEventSessions(nil, 24*time.Hour); got != nil || err != nil {
		t.Fatalf("expected nil for empty sessions, got %+v, %v", got, err)
	}

	base := time.Date(2027, 1, 10, 1, 0, 0, 0, time.UTC)
	src := []models.EventSession{
		{
			ID:        uuid.New(),
			EventID:   uuid.New(),
			Title:     "Pembukaan",
			StartsAt:  base,
			EndsAt:    base.Add(30 * time.Minute),
			Location:  "Aula",
			Speaker:   "MC",
			SortOrder: 5,
		},
		{
			ID:        uuid.New(),
			EventID:   uuid.New(),
			Title:     "Kajian",
			StartsAt:  base.Add(30 * time.Minute),
			EndsAt:    base.Add(90 * time.Minute),
			Location:  "Masjid",
			Speaker:   "Ustadz",
			SortOrder: 10,
		},
	}

	shift := 7 * 24 * time.Hour
	got, err := shiftEventSessions(src, shift)
	if err != nil || len(got) != 2 {
		t.Fatalf("got %d shifted sessions, %v, want 2", len(got), err)
	}
	for i, s := range got {
		if s.ID != uuid.Nil || s.EventID != uuid.Nil {
			t.Fatalf("expected cleared IDs on clone session %d: %+v", i, s)
		}
		if s.SortOrder != i {
			t.Fatalf("sort_order = %d, want %d", s.SortOrder, i)
		}
		if !s.StartsAt.Equal(src[i].StartsAt.Add(shift)) || !s.EndsAt.Equal(src[i].EndsAt.Add(shift)) {
			t.Fatalf("session %d times not shifted properly: %+v", i, s)
		}
		if s.Title != src[i].Title || s.Location != src[i].Location || s.Speaker != src[i].Speaker {
			t.Fatalf("session %d metadata mismatch: %+v", i, s)
		}
	}
}
