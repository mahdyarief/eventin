package repositories

import (
	"testing"
	"time"

	"github.com/google/uuid"

	"eventin/internal/models"
)

func TestMergeGateStats(t *testing.T) {
	checkIns := []gateCheckInCount{
		{Gate: " Gerbang B ", CheckedIn: 3},
		{Gate: "", CheckedIn: 1},
		{Gate: "Gerbang A", CheckedIn: 5},
	}
	scans := []gateScanCounts{
		{Gate: "Gerbang B", AcceptedScans: 3, DuplicateScans: 2, RejectedScans: 1, CheckedOutScans: 0, TotalScans: 6},
		{Gate: "Gerbang C", AcceptedScans: 0, DuplicateScans: 1, RejectedScans: 2, CheckedOutScans: 1, TotalScans: 4},
	}

	got := mergeGateStats(checkIns, scans)
	if len(got) != 4 {
		t.Fatalf("len(got) = %d, want 4 (%+v)", len(got), got)
	}
	if got[0].Gate != "Gerbang A" || got[0].CheckedIn != 5 || got[0].TotalScans != 0 {
		t.Fatalf("unexpected gate A: %+v", got[0])
	}
	if got[1].Gate != "Gerbang B" || got[1].CheckedIn != 3 || got[1].DuplicateScans != 2 || got[1].TotalScans != 6 {
		t.Fatalf("unexpected gate B: %+v", got[1])
	}
	if got[2].Gate != "Gerbang C" || got[2].RejectedScans != 2 || got[2].CheckedOutScans != 1 {
		t.Fatalf("unexpected gate C: %+v", got[2])
	}
	if got[3].Gate != "" || got[3].CheckedIn != 1 {
		t.Fatalf("expected empty gate last, got: %+v", got[3])
	}
}

func TestFinalizeSessionStats(t *testing.T) {
	sessionID := uuid.New()
	got := finalizeSessionStats([]models.SessionMonitorStat{
		{
			SessionID:  &sessionID,
			Title:      "Sesi Pagi",
			Gate:       " Pintu Utama ",
			Capacity:   intPtr(20),
			Registered: 12,
			CheckedIn:  9,
			CheckedOut: 1,
		},
		{
			SessionID:  nil,
			Title:      "",
			Capacity:   nil,
			Registered: 4,
			CheckedIn:  5,
			CheckedOut: 0,
		},
	})

	if len(got) != 2 {
		t.Fatalf("len(got) = %d, want 2", len(got))
	}
	if got[0].Gate != "Pintu Utama" || got[0].NotCheckedIn != 2 || got[0].EverCheckedIn != 10 || got[0].AttendanceRate != 83.3 {
		t.Fatalf("unexpected session 0: %+v", got[0])
	}
	if got[0].RemainingQuota == nil || *got[0].RemainingQuota != 8 {
		t.Fatalf("expected remaining_quota=8, got %+v", got[0].RemainingQuota)
	}
	if got[1].NotCheckedIn != 0 || got[1].RemainingQuota != nil {
		t.Fatalf("unexpected session 1: %+v", got[1])
	}
}

func TestFinalizeSessionStatsReservesWaitlistOffers(t *testing.T) {
	sessionID := uuid.New()
	got := finalizeSessionStats([]models.SessionMonitorStat{
		{
			SessionID:       &sessionID,
			Title:           "Sesi Sore",
			Capacity:        intPtr(10),
			Registered:      6,
			WaitlistOffered: 3,
			CheckedIn:       4,
			CheckedOut:      1,
		},
	})
	if len(got) != 1 {
		t.Fatalf("len(got) = %d, want 1", len(got))
	}
	if got[0].RemainingQuota == nil || *got[0].RemainingQuota != 1 {
		t.Fatalf("expected remaining_quota=1 after reserving active waitlist offers, got %+v", got[0].RemainingQuota)
	}
	if got[0].EverCheckedIn != 5 || got[0].NotCheckedIn != 1 {
		t.Fatalf("unexpected attendance breakdown: %+v", got[0])
	}
}

func TestBuildEventMonitor(t *testing.T) {
	eventID := uuid.New()
	now := time.Date(2026, 12, 27, 14, 0, 0, 0, time.UTC)

	got := buildEventMonitor(
		eventID,
		"Asia/Jakarta",
		100,
		monitorTotals{Registered: 40, WaitlistOffered: 5, CheckedIn: 25, CheckedOut: 5},
		nil,
		nil,
		nil,
		nil,
		now,
	)

	if got.Sessions == nil || got.Gates == nil || got.Staff == nil {
		t.Fatal("expected non-nil empty slices")
	}
	if got.WaitlistOffered != 5 || got.RemainingQuota != 55 || got.Bookable != 55 {
		t.Fatalf("unexpected seat availability: %+v", got)
	}
	if got.CheckedIn != 25 || got.CheckedOut != 5 || got.EverCheckedIn != 30 {
		t.Fatalf("unexpected check-in split: %+v", got)
	}
	if got.NotCheckedIn != 10 || got.AttendanceRate != 75 {
		t.Fatalf("unexpected monitor totals: %+v", got)
	}
	if got.Timezone != "Asia/Jakarta" || !got.GeneratedAt.Equal(now) {
		t.Fatalf("unexpected metadata: %+v", got)
	}
}

func TestBuildEventMonitorCheckOutAndReentry(t *testing.T) {
	eventID := uuid.New()
	now := time.Date(2026, 12, 28, 10, 0, 0, 0, time.UTC)

	// After check-out: on-site (checked_in) drops, ever_checked_in and attendance rate stay steady.
	afterCheckOut := buildEventMonitor(
		eventID,
		"Asia/Jakarta",
		10,
		monitorTotals{Registered: 4, CheckedIn: 1, CheckedOut: 2},
		nil, nil, nil, nil, now,
	)
	if afterCheckOut.CheckedIn != 1 || afterCheckOut.EverCheckedIn != 3 || afterCheckOut.NotCheckedIn != 1 || afterCheckOut.AttendanceRate != 75 {
		t.Fatalf("after check-out unexpected: %+v", afterCheckOut)
	}

	// After re-entry: attendee moves from checked_out back to checked_in; ever_checked_in stays unchanged.
	afterReentry := buildEventMonitor(
		eventID,
		"Asia/Jakarta",
		10,
		monitorTotals{Registered: 4, CheckedIn: 2, CheckedOut: 1},
		nil, nil, nil, nil, now,
	)
	if afterReentry.CheckedIn != 2 || afterReentry.CheckedOut != 1 || afterReentry.EverCheckedIn != 3 || afterReentry.NotCheckedIn != 1 || afterReentry.AttendanceRate != 75 {
		t.Fatalf("after re-entry unexpected: %+v", afterReentry)
	}
}

func TestActiveWaitlistOfferConditionRequiresUnexpiredOffer(t *testing.T) {
	if activeWaitlistOfferCondition != "w.status = 'offered' AND w.offer_expires_at > now()" {
		t.Fatalf("unexpected active waitlist offer predicate: %q", activeWaitlistOfferCondition)
	}
}
