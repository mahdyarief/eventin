package repositories

import (
	"testing"
	"time"

	"github.com/google/uuid"

	"eventin/internal/models"
)

func TestBuildSeriesMatrix_AllStatusesAndExampleFourSessions(t *testing.T) {
	now := time.Date(2026, 12, 28, 12, 0, 0, 0, time.UTC)
	completed1 := now.Add(-14 * 24 * time.Hour)
	completed2 := now.Add(-7 * 24 * time.Hour)
	completed3 := now.Add(-1 * 24 * time.Hour)

	ev1, ev2, ev3, ev4, evDraft, evCancel := uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()
	series := models.EventSeries{
		Base:                        models.Base{ID: uuid.New()},
		Title:                       "Fiqih Dasar",
		CertificateThresholdPercent: 75,
		CertificateEnabled:          true,
	}
	items := []models.EventSeriesItem{
		{EventID: ev1, Position: 1, Title: "P1", StartsAt: completed1, Status: models.EventStatusPublished, CompletedAt: &completed1},
		{EventID: ev2, Position: 2, Title: "P2", StartsAt: completed2, Status: models.EventStatusPublished, CompletedAt: &completed2},
		{EventID: ev3, Position: 3, Title: "P3", StartsAt: completed3, Status: models.EventStatusClosed, CompletedAt: &completed3},
		{EventID: ev4, Position: 4, Title: "P4", StartsAt: now.Add(7 * 24 * time.Hour), Status: models.EventStatusPublished},
		{EventID: evDraft, Position: 5, Title: "Draft", StartsAt: now.Add(14 * 24 * time.Hour), Status: models.EventStatusDraft},
		{EventID: evCancel, Position: 6, Title: "Batal", StartsAt: now.Add(-2 * 24 * time.Hour), Status: models.EventStatusCancelled},
	}

	reg1, reg3, regB := uuid.New(), uuid.New(), uuid.New()
	evidence := []seriesEvidenceRecord{
		{registrationID: reg1, eventID: ev1, email: "aisyah@example.com", name: "Aisyah", approvalStatus: "approved", attended: true, createdAt: completed1},
		{registrationID: reg3, eventID: ev3, email: "AISYAH@example.com", name: " aisyah ", approvalStatus: "approved", attended: true, createdAt: completed3},
		{registrationID: regB, eventID: ev1, email: "budi@example.com", name: "Budi", approvalStatus: "approved", cancelled: true, createdAt: completed1},
		{registrationID: uuid.New(), eventID: ev2, email: "budi@example.com", name: "Budi", approvalStatus: "pending", createdAt: completed2},
	}

	matrix := buildSeriesMatrix(series, items, evidence, nil, now, MatrixFilter{Limit: 25})
	if matrix.TotalSessions != 4 || matrix.CompletedCount != 3 || matrix.RequiredSessions != 3 {
		t.Fatalf("unexpected totals: total=%d completed=%d required=%d",
			matrix.TotalSessions, matrix.CompletedCount, matrix.RequiredSessions)
	}
	if len(matrix.Columns) != 6 || matrix.Columns[0].Label != "P1" || matrix.Columns[5].Label != "P6" {
		t.Fatalf("unexpected columns: %+v", matrix.Columns)
	}
	if matrix.Total != 2 || len(matrix.Rows) != 2 {
		t.Fatalf("expected 2 rows, got total=%d rows=%d", matrix.Total, len(matrix.Rows))
	}

	aisyah := matrix.Rows[0]
	if aisyah.PersonRef != reg1 {
		t.Fatalf("expected earliest reg ID as person_ref, got %s want %s", aisyah.PersonRef, reg1)
	}
	if aisyah.Progress.AttendedCount != 2 || aisyah.Progress.TotalSessions != 4 || aisyah.Progress.Remaining != 1 {
		t.Fatalf("unexpected Aisyah progress: %+v", aisyah.Progress)
	}
	if aisyah.Cells[ev1.String()].Status != models.SeriesCellAttended {
		t.Fatalf("P1 = %s, want attended", aisyah.Cells[ev1.String()].Status)
	}
	if aisyah.Cells[ev2.String()].Status != models.SeriesCellMissed || aisyah.Cells[ev2.String()].Reason != "not_registered" {
		t.Fatalf("P2 = %+v, want missed/not_registered", aisyah.Cells[ev2.String()])
	}
	if aisyah.Cells[ev4.String()].Status != models.SeriesCellUpcoming {
		t.Fatalf("P4 = %s, want upcoming", aisyah.Cells[ev4.String()].Status)
	}
	if aisyah.Cells[evDraft.String()].Status != models.SeriesCellDraft {
		t.Fatalf("draft = %s, want draft", aisyah.Cells[evDraft.String()].Status)
	}
	if aisyah.Cells[evCancel.String()].Status != models.SeriesCellCancelledEvent {
		t.Fatalf("cancelled = %s, want cancelled_event", aisyah.Cells[evCancel.String()].Status)
	}

	budi := matrix.Rows[1]
	if budi.Cells[ev1.String()].Status != models.SeriesCellCancelledRegistration {
		t.Fatalf("Budi P1 = %+v, want cancelled_registration", budi.Cells[ev1.String()])
	}
	if budi.Cells[ev2.String()].Status != models.SeriesCellMissed || budi.Cells[ev2.String()].Reason != "pending_approval" {
		t.Fatalf("Budi P2 = %+v, want missed/pending_approval", budi.Cells[ev2.String()])
	}

	filtered := buildSeriesMatrix(series, items, evidence, nil, now, MatrixFilter{
		EventID: &ev2,
		Status:  models.SeriesCellMissed,
		Limit:   25,
	})
	if filtered.Total != 2 || filtered.Rows[0].Progress.AttendedCount != 2 {
		t.Fatalf("filter should keep full-series progress: %+v", filtered)
	}
}

func TestBuildSeriesMatrix_IdentityConflictAndOngoing(t *testing.T) {
	now := time.Date(2026, 12, 28, 12, 0, 0, 0, time.UTC)
	ev1 := uuid.New()
	series := models.EventSeries{
		Base:                        models.Base{ID: uuid.New()},
		Title:                       "Seri",
		CertificateThresholdPercent: 75,
		CertificateEnabled:          true,
	}
	items := []models.EventSeriesItem{
		{EventID: ev1, Position: 1, Title: "P1", StartsAt: now.Add(-30 * time.Minute), Status: models.EventStatusPublished},
	}
	evidence := []seriesEvidenceRecord{
		{registrationID: uuid.New(), eventID: ev1, email: "dup@example.com", name: "Ali", approvalStatus: "approved", createdAt: now.Add(-2 * time.Hour)},
		{registrationID: uuid.New(), eventID: ev1, email: "dup@example.com", name: "Ali", approvalStatus: "approved", createdAt: now.Add(-1 * time.Hour)},
	}
	matrix := buildSeriesMatrix(series, items, evidence, nil, now, MatrixFilter{Limit: 25})
	if len(matrix.Rows) != 1 || !matrix.Rows[0].IdentityConflict {
		t.Fatalf("expected identity_conflict=true, got %+v", matrix.Rows)
	}
	if matrix.Rows[0].Cells[ev1.String()].Status != models.SeriesCellOngoing {
		t.Fatalf("expected ongoing cell, got %+v", matrix.Rows[0].Cells[ev1.String()])
	}
}
