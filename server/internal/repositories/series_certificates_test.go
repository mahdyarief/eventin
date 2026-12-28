package repositories

import (
	"testing"
	"time"

	"github.com/google/uuid"

	"eventin/internal/models"
)

func TestSelectCertificateCandidates_DefersConflictingIdentity(t *testing.T) {
	series := models.EventSeries{
		Base:                        models.Base{ID: uuid.New()},
		Slug:                        "seri-fiqih",
		Title:                       "Seri Fiqih",
		CertificateThresholdPercent: 75,
		CertificateEnabled:          true,
	}
	ev1, ev2, ev3, ev4 := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	now := time.Now().UTC()

	records := []seriesAttendanceRecord{
		// Ahmad has duplicate active approved registrations in ev1 -> identity conflict, must be deferred.
		{registrationID: uuid.New(), email: "ahmad@example.com", name: "Ahmad Fauzi", eventID: ev1, attended: true, createdAt: now},
		{registrationID: uuid.New(), email: "AHMAD@example.com", name: "ahmad  fauzi", eventID: ev1, attended: false, createdAt: now.Add(time.Minute)},
		{registrationID: uuid.New(), email: "ahmad@example.com", name: "Ahmad Fauzi", eventID: ev2, attended: true, createdAt: now.Add(2 * time.Minute)},
		{registrationID: uuid.New(), email: "ahmad@example.com", name: "Ahmad Fauzi", eventID: ev3, attended: true, createdAt: now.Add(3 * time.Minute)},
		// Siti has clean single registration per event and meets threshold (3/4 = 75%).
		{registrationID: uuid.New(), email: "siti@example.com", name: "Siti Aminah", eventID: ev1, attended: true, createdAt: now},
		{registrationID: uuid.New(), email: "siti@example.com", name: "Siti Aminah", eventID: ev2, attended: true, createdAt: now.Add(time.Minute)},
		{registrationID: uuid.New(), email: "siti@example.com", name: "Siti Aminah", eventID: ev4, attended: true, createdAt: now.Add(2 * time.Minute)},
		// Budi has clean identity but only attended 2/4 (50%) -> ineligible.
		{registrationID: uuid.New(), email: "budi@example.com", name: "Budi Santoso", eventID: ev1, attended: true, createdAt: now},
		{registrationID: uuid.New(), email: "budi@example.com", name: "Budi Santoso", eventID: ev2, attended: true, createdAt: now.Add(time.Minute)},
	}

	candidates, deferred := selectCertificateCandidates(series, 4, records)
	if deferred != 1 {
		t.Fatalf("deferredConflicts = %d, want 1", deferred)
	}
	if len(candidates) != 1 {
		t.Fatalf("len(candidates) = %d, want 1 (%+v)", len(candidates), candidates)
	}
	if candidates[0].email != "siti@example.com" || candidates[0].name != "Siti Aminah" {
		t.Fatalf("unexpected candidate: %+v", candidates[0])
	}
	if candidates[0].attendedCount != 3 || candidates[0].totalSessions != 4 || candidates[0].attendancePercent != 75 {
		t.Fatalf("unexpected candidate stats: %+v", candidates[0])
	}
}

func TestSelectCertificateCandidates_ZeroSessionsReturnsEmpty(t *testing.T) {
	series := models.EventSeries{
		Base:                        models.Base{ID: uuid.New()},
		CertificateThresholdPercent: 75,
		CertificateEnabled:          true,
	}
	candidates, deferred := selectCertificateCandidates(series, 0, nil)
	if len(candidates) != 0 || deferred != 0 {
		t.Fatalf("expected empty result for 0 sessions, got candidates=%+v deferred=%d", candidates, deferred)
	}
}
