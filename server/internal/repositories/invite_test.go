package repositories

import (
	"testing"
	"time"

	"eventin/internal/models"
)

func TestDecorateInvite(t *testing.T) {
	now := time.Now()
	future := now.Add(time.Hour)
	past := now.Add(-time.Hour)
	revoked := now.Add(-time.Minute)

	cases := []struct {
		name      string
		inv       models.EventInvite
		wantRem   int
		wantAvail bool
	}{
		{
			name:      "active with remaining uses",
			inv:       models.EventInvite{MaxUses: 5, UsedCount: 2, ExpiresAt: &future},
			wantRem:   3,
			wantAvail: true,
		},
		{
			name:      "exhausted",
			inv:       models.EventInvite{MaxUses: 2, UsedCount: 2},
			wantRem:   0,
			wantAvail: false,
		},
		{
			name:      "expired",
			inv:       models.EventInvite{MaxUses: 5, UsedCount: 0, ExpiresAt: &past},
			wantRem:   5,
			wantAvail: false,
		},
		{
			name:      "revoked",
			inv:       models.EventInvite{MaxUses: 5, UsedCount: 1, RevokedAt: &revoked},
			wantRem:   4,
			wantAvail: false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			inv := tc.inv
			decorateInvite(&inv, now)
			if inv.RemainingUses != tc.wantRem {
				t.Fatalf("remaining = %d, want %d", inv.RemainingUses, tc.wantRem)
			}
			if inv.Active != tc.wantAvail {
				t.Fatalf("active = %v, want %v", inv.Active, tc.wantAvail)
			}
		})
	}
}

func TestCheckInviteUsable(t *testing.T) {
	now := time.Now()
	past := now.Add(-time.Minute)
	revoked := now

	if err := checkInviteUsable(models.EventInvite{MaxUses: 3, UsedCount: 1}, 2, now); err != nil {
		t.Fatalf("expected usable invite, got %v", err)
	}
	if err := checkInviteUsable(models.EventInvite{MaxUses: 3, UsedCount: 2}, 2, now); err == nil {
		t.Fatal("expected error when requested exceeds remaining")
	}
	if err := checkInviteUsable(models.EventInvite{MaxUses: 3, UsedCount: 0, RevokedAt: &revoked}, 1, now); err == nil {
		t.Fatal("expected error for revoked invite")
	}
	if err := checkInviteUsable(models.EventInvite{MaxUses: 3, UsedCount: 0, ExpiresAt: &past}, 1, now); err == nil {
		t.Fatal("expected error for expired invite")
	}
}

func TestAttendeeStatusApprovalStates(t *testing.T) {
	if got := attendeeStatus(models.Attendee{ApprovalStatus: models.ApprovalStatusPending}); got != AttendeeStatusPending {
		t.Fatalf("got %q, want %q", got, AttendeeStatusPending)
	}
	if got := attendeeStatus(models.Attendee{ApprovalStatus: models.ApprovalStatusRejected}); got != AttendeeStatusRejected {
		t.Fatalf("got %q, want %q", got, AttendeeStatusRejected)
	}
	if got := attendeeStatus(models.Attendee{ApprovalStatus: models.ApprovalStatusApproved}); got != AttendeeStatusNotCheckedIn {
		t.Fatalf("got %q, want %q", got, AttendeeStatusNotCheckedIn)
	}
}
