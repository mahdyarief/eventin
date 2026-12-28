package repositories

import (
	"testing"

	"eventin/internal/lib/apperr"
	"eventin/internal/models"
)

func TestValidateEventUpdate(t *testing.T) {
	for _, tc := range []struct {
		name       string
		current    string
		next       string
		slug       string
		nextSlug   string
		registered int
		capacity   int
		wantErr    bool
	}{
		{"draft to published", models.EventStatusDraft, models.EventStatusPublished, "a", "a", 0, 50, false},
		{"published to closed", models.EventStatusPublished, models.EventStatusClosed, "a", "a", 10, 50, false},
		{"reject revert to draft with attendees", models.EventStatusPublished, models.EventStatusDraft, "a", "a", 1, 50, true},
		{"reject slug change with attendees", models.EventStatusPublished, models.EventStatusPublished, "a", "b", 1, 50, true},
		{"reject capacity below registered", models.EventStatusPublished, models.EventStatusPublished, "a", "a", 20, 19, true},
		{"reject direct cancel via update", models.EventStatusPublished, models.EventStatusCancelled, "a", "a", 0, 50, true},
		{"reject direct archive via update", models.EventStatusClosed, models.EventStatusArchived, "a", "a", 0, 50, true},
		{"allow keeping cancelled status", models.EventStatusCancelled, models.EventStatusCancelled, "a", "a", 5, 50, false},
		{"reject unarchive via update", models.EventStatusArchived, models.EventStatusPublished, "a", "a", 0, 50, true},
		{"allow keeping archived status", models.EventStatusArchived, models.EventStatusArchived, "a", "a", 5, 50, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := validateEventUpdate(tc.current, tc.next, tc.slug, tc.nextSlug, tc.registered, tc.capacity)
			if (err != nil) != tc.wantErr {
				t.Fatalf("validateEventUpdate() err = %v, wantErr = %v", err, tc.wantErr)
			}
		})
	}
}

func TestCanCancelEvent(t *testing.T) {
	for _, tc := range []struct {
		status  string
		wantErr bool
	}{
		{models.EventStatusDraft, true},
		{models.EventStatusPublished, false},
		{models.EventStatusClosed, false},
		{models.EventStatusCancelled, true},
		{models.EventStatusArchived, true},
	} {
		t.Run(tc.status, func(t *testing.T) {
			if err := canCancelEvent(tc.status); (err != nil) != tc.wantErr {
				t.Fatalf("canCancelEvent(%q) err = %v, wantErr = %v", tc.status, err, tc.wantErr)
			}
		})
	}
}

func TestCanArchiveEvent(t *testing.T) {
	for _, tc := range []struct {
		status  string
		wantErr bool
	}{
		{models.EventStatusDraft, true},
		{models.EventStatusPublished, false},
		{models.EventStatusClosed, false},
		{models.EventStatusCancelled, false},
		{models.EventStatusArchived, true},
	} {
		t.Run(tc.status, func(t *testing.T) {
			if err := canArchiveEvent(tc.status); (err != nil) != tc.wantErr {
				t.Fatalf("canArchiveEvent(%q) err = %v, wantErr = %v", tc.status, err, tc.wantErr)
			}
		})
	}
}

func TestCanDeleteDraftEvent(t *testing.T) {
	for _, tc := range []struct {
		name       string
		status     string
		registered int
		wantErr    bool
	}{
		{"empty draft allowed", models.EventStatusDraft, 0, false},
		{"draft with attendees blocked", models.EventStatusDraft, 1, true},
		{"published empty blocked", models.EventStatusPublished, 0, true},
		{"closed empty blocked", models.EventStatusClosed, 0, true},
		{"cancelled empty blocked", models.EventStatusCancelled, 0, true},
		{"archived empty blocked", models.EventStatusArchived, 0, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := canDeleteDraftEvent(tc.status, tc.registered); (err != nil) != tc.wantErr {
				t.Fatalf("canDeleteDraftEvent(%q, %d) err = %v, wantErr = %v", tc.status, tc.registered, err, tc.wantErr)
			}
		})
	}
}

func TestValidateEventSeriesFlag(t *testing.T) {
	for _, tc := range []struct {
		name       string
		current    bool
		next       bool
		linked     bool
		wantStatus int
	}{
		{"reject disabling when linked", true, false, true, 409},
		{"allow disabling when unlinked", true, false, false, 0},
		{"allow keeping enabled when linked", true, true, true, 0},
		{"allow enabling when unlinked", false, true, false, 0},
		{"allow keeping disabled when unlinked", false, false, false, 0},
		{"allow legacy disabled edit when linked", false, false, true, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := validateEventSeriesFlag(tc.current, tc.next, tc.linked)
			if tc.wantStatus == 0 {
				if err != nil {
					t.Fatalf("validateEventSeriesFlag() unexpected err = %v", err)
				}
				return
			}
			if err == nil {
				t.Fatalf("validateEventSeriesFlag() expected HTTP %d error, got nil", tc.wantStatus)
			}
			if status, _ := apperr.From(err); status != tc.wantStatus {
				t.Fatalf("validateEventSeriesFlag() HTTP status = %d, want %d (err=%v)", status, tc.wantStatus, err)
			}
		})
	}
}
