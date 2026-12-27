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
	if got[0].Gate != "Pintu Utama" || got[0].NotCheckedIn != 2 || got[0].AttendanceRate != 75 {
		t.Fatalf("unexpected session 0: %+v", got[0])
	}
	if got[0].RemainingQuota == nil || *got[0].RemainingQuota != 8 {
		t.Fatalf("expected remaining_quota=8, got %+v", got[0].RemainingQuota)
	}
	if got[1].NotCheckedIn != 0 || got[1].RemainingQuota != nil {
		t.Fatalf("unexpected session 1: %+v", got[1])
	}
}

func TestBuildEventMonitor(t *testing.T) {
	eventID := uuid.New()
	now := time.Date(2026, 12, 27, 14, 0, 0, 0, time.UTC)

	got := buildEventMonitor(
		eventID,
		"Asia/Jakarta",
		100,
		monitorTotals{Registered: 40, CheckedIn: 25, CheckedOut: 5},
		nil,
		nil,
		nil,
		nil,
		now,
	)

	if got.Sessions == nil || got.Gates == nil || got.Staff == nil {
		t.Fatal("expected non-nil empty slices")
	}
	if got.RemainingQuota != 60 || got.NotCheckedIn != 10 || got.AttendanceRate != 62.5 {
		t.Fatalf("unexpected monitor totals: %+v", got)
	}
	if got.Timezone != "Asia/Jakarta" || !got.GeneratedAt.Equal(now) {
		t.Fatalf("unexpected metadata: %+v", got)
	}
}
