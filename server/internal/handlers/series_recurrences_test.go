package handlers

import (
	"testing"
	"time"

	"github.com/google/uuid"

	"eventin/internal/dtos"
	"eventin/internal/models"
)

func TestBuildSeriesRecurrencePlan_HashAndConflicts(t *testing.T) {
	loc, _ := time.LoadLocation("Asia/Jakarta")
	source := validEventForTest()
	source.ID = uuid.New()
	source.StartsAt = time.Date(2027, 1, 1, 19, 30, 0, 0, loc).UTC()
	source.RegistrationOpensAt = source.StartsAt.Add(-7 * 24 * time.Hour)
	source.RegistrationClosesAt = source.StartsAt.Add(-1 * time.Hour)

	series := models.EventSeries{
		Base:   models.Base{ID: uuid.New(), UpdatedAt: time.Date(2026, 12, 28, 10, 0, 0, 0, time.UTC)},
		Events: []models.EventSeriesItem{{EventID: source.ID, Position: 1}},
	}
	req := dtos.SeriesRecurrenceBody{
		SourceEventID: source.ID,
		Frequency:     "weekly",
		Interval:      1,
		Count:         2,
	}

	previewA, clonesA, err := buildSeriesRecurrencePlan(series, source, req, map[string]bool{}, 2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(clonesA) != 2 || previewA.HasConflicts || previewA.Items[0].Position != 2 || previewA.Items[0].SessionsCount != 2 {
		t.Fatalf("unexpected preview: %+v", previewA)
	}

	previewB, _, err := buildSeriesRecurrencePlan(series, source, req, map[string]bool{}, 2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if previewA.PreviewHash == "" || previewA.PreviewHash != previewB.PreviewHash {
		t.Fatalf("expected deterministic hash, got %q vs %q", previewA.PreviewHash, previewB.PreviewHash)
	}

	series.UpdatedAt = series.UpdatedAt.Add(time.Second)
	previewStale, _, err := buildSeriesRecurrencePlan(series, source, req, map[string]bool{}, 2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if previewStale.PreviewHash == previewA.PreviewHash {
		t.Fatalf("expected preview hash to change when series updated_at changes")
	}

	conflictPreview, _, err := buildSeriesRecurrencePlan(series, source, req, map[string]bool{clonesA[0].Slug: true}, 2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !conflictPreview.HasConflicts || !conflictPreview.Items[0].Conflict || conflictPreview.Items[1].Conflict {
		t.Fatalf("expected first item marked conflict, got %+v", conflictPreview.Items)
	}
}
