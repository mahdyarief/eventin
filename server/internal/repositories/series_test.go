package repositories

import (
	"testing"
	"time"

	"github.com/google/uuid"

	"eventin/internal/models"
)

func TestSummarizeSeriesAttendance_FamilySharedEmailIneligible(t *testing.T) {
	series := models.EventSeries{
		Base:                        models.Base{ID: uuid.New()},
		Title:                       "Kajian Fiqih",
		CertificateThresholdPercent: 75,
		CertificateEnabled:          true,
	}
	ev1, ev2, ev3, ev4 := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	now := time.Now().UTC()

	records := []seriesAttendanceRecord{
		{email: "keluarga@example.com", name: "Ahmad Fauzi", eventID: ev1, attended: true, createdAt: now},
		{email: "keluarga@example.com", name: "Ahmad Fauzi", eventID: ev2, attended: true, createdAt: now.Add(time.Minute)},
		{email: "  KELUARGA@example.com ", name: "Siti Aminah", eventID: ev3, attended: true, createdAt: now.Add(2 * time.Minute)},
		{email: "keluarga@example.com", name: "Siti Aminah", eventID: ev4, attended: true, createdAt: now.Add(3 * time.Minute)},
	}

	summary := summarizeSeriesAttendance(series, 4, records, nil)
	if len(summary.Rows) != 2 {
		t.Fatalf("expected 2 separate attendee rows, got %d", len(summary.Rows))
	}
	if summary.EligibleCount != 0 {
		t.Fatalf("expected 0 eligible attendees, got %d", summary.EligibleCount)
	}

	byName := map[string]models.SeriesAttendanceRow{}
	for _, row := range summary.Rows {
		byName[row.Name] = row
	}
	for _, name := range []string{"Ahmad Fauzi", "Siti Aminah"} {
		row, ok := byName[name]
		if !ok {
			t.Fatalf("missing row for %q; got %+v", name, summary.Rows)
		}
		if row.Email != "keluarga@example.com" {
			t.Fatalf("%q email = %q, want keluarga@example.com", name, row.Email)
		}
		if row.AttendedCount != 2 {
			t.Fatalf("%q attended_count = %d, want 2", name, row.AttendedCount)
		}
		if row.AttendancePercent != 50 {
			t.Fatalf("%q attendance_percent = %d, want 50", name, row.AttendancePercent)
		}
		if row.Eligible {
			t.Fatalf("%q should not be eligible at 2/4 (75%% threshold)", name)
		}
	}
}

func TestSummarizeSeriesAttendance_FamilyOneEligibleAndCertIsolation(t *testing.T) {
	series := models.EventSeries{
		Base:                        models.Base{ID: uuid.New()},
		Title:                       "Kajian Tafsir",
		CertificateThresholdPercent: 75,
		CertificateEnabled:          true,
	}
	ev1, ev2, ev3, ev4 := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	now := time.Now().UTC()

	records := []seriesAttendanceRecord{
		{email: "keluarga@example.com", name: "Ahmad Fauzi", eventID: ev1, attended: true, createdAt: now},
		{email: "keluarga@example.com", name: "Ahmad Fauzi", eventID: ev2, attended: true, createdAt: now.Add(time.Minute)},
		{email: "keluarga@example.com", name: "Ahmad Fauzi", eventID: ev3, attended: true, createdAt: now.Add(2 * time.Minute)},
		{email: "keluarga@example.com", name: "Siti Aminah", eventID: ev1, attended: true, createdAt: now.Add(3 * time.Minute)},
		{email: "keluarga@example.com", name: "Siti Aminah", eventID: ev4, attended: true, createdAt: now.Add(4 * time.Minute)},
	}

	certID := uuid.New()
	certs := []models.SeriesCertificate{
		{
			ID:                certID,
			SeriesID:          series.ID,
			Email:             "keluarga@example.com",
			AttendeeName:      "Ahmad  Fauzi",
			AttendedCount:     3,
			TotalSessions:     4,
			AttendancePercent: 75,
			CertificateNumber: "SRT-TAFSIR-2026-0001",
			IssuedAt:          now,
		},
	}

	summary := summarizeSeriesAttendance(series, 4, records, certs)
	if len(summary.Rows) != 2 {
		t.Fatalf("expected 2 rows, got %d", len(summary.Rows))
	}
	if summary.EligibleCount != 1 {
		t.Fatalf("expected 1 eligible attendee, got %d", summary.EligibleCount)
	}
	if summary.IssuedCount != 1 {
		t.Fatalf("expected 1 issued certificate match, got %d", summary.IssuedCount)
	}

	ahmad := summary.Rows[0]
	if ahmad.Name != "Ahmad Fauzi" || !ahmad.Eligible || ahmad.AttendedCount != 3 || ahmad.AttendancePercent != 75 {
		t.Fatalf("unexpected eligible row: %+v", ahmad)
	}
	if ahmad.CertificateID == nil || *ahmad.CertificateID != certID {
		t.Fatalf("expected Ahmad's row to receive certificate %s, got %+v", certID, ahmad.CertificateID)
	}

	siti := summary.Rows[1]
	if siti.Name != "Siti Aminah" || siti.Eligible || siti.AttendedCount != 2 || siti.AttendancePercent != 50 {
		t.Fatalf("unexpected ineligible row: %+v", siti)
	}
	if siti.CertificateID != nil {
		t.Fatalf("expected Siti's row to have no certificate, got %+v", siti.CertificateID)
	}
}

func TestSummarizeSeriesAttendance_NormalizesSameIdentity(t *testing.T) {
	series := models.EventSeries{
		Base:                        models.Base{ID: uuid.New()},
		Title:                       "Kajian Akhlak",
		CertificateThresholdPercent: 75,
		CertificateEnabled:          true,
	}
	ev1, ev2, ev3 := uuid.New(), uuid.New(), uuid.New()
	now := time.Now().UTC()

	records := []seriesAttendanceRecord{
		{email: "", name: "Tanpa Email", eventID: ev1, attended: true, createdAt: now},
		{email: "Budi@Example.com", name: "Budi Santoso", eventID: ev1, attended: true, createdAt: now},
		{email: "  budi@example.com ", name: "budi   santoso", eventID: ev2, attended: true, createdAt: now.Add(time.Minute)},
		{email: "budi@example.com", name: "BUDI SANTOSO", eventID: ev3, attended: true, createdAt: now.Add(2 * time.Minute)},
		{email: "budi@example.com", name: "Budi Santoso", eventID: ev1, attended: true, createdAt: now.Add(3 * time.Minute)},
	}

	summary := summarizeSeriesAttendance(series, 4, records, nil)
	if len(summary.Rows) != 1 {
		t.Fatalf("expected 1 merged row, got %d (%+v)", len(summary.Rows), summary.Rows)
	}
	row := summary.Rows[0]
	if row.Name != "Budi Santoso" {
		t.Fatalf("expected original display name to be preserved, got %q", row.Name)
	}
	if row.Email != "budi@example.com" {
		t.Fatalf("expected normalized email, got %q", row.Email)
	}
	if row.AttendedCount != 3 || !row.Eligible {
		t.Fatalf("expected 3/4 eligible, got %+v", row)
	}
	if summary.RequiredSessions != 3 {
		t.Fatalf("expected required_sessions = 3, got %d", summary.RequiredSessions)
	}
}

func TestSummarizeSeriesAttendance_RequiredSessionsRoundingGuard(t *testing.T) {
	series := models.EventSeries{
		Base:                        models.Base{ID: uuid.New()},
		Title:                       "Kajian Sirah",
		CertificateThresholdPercent: 67,
		CertificateEnabled:          true,
	}
	ev1, ev2 := uuid.New(), uuid.New()
	now := time.Now().UTC()
	records := []seriesAttendanceRecord{
		{email: "a@example.com", name: "Ali", eventID: ev1, attended: true, createdAt: now},
		{email: "a@example.com", name: "Ali", eventID: ev2, attended: true, createdAt: now.Add(time.Minute)},
	}
	summary := summarizeSeriesAttendance(series, 3, records, nil)
	if summary.RequiredSessions != 3 {
		t.Fatalf("expected required_sessions = 3 for 67%% of 3, got %d", summary.RequiredSessions)
	}
	if len(summary.Rows) != 1 || summary.Rows[0].AttendancePercent != 67 || summary.Rows[0].Eligible {
		t.Fatalf("expected 2/3 to display 67%% and be ineligible at 67%% threshold, got %+v", summary.Rows)
	}
}
