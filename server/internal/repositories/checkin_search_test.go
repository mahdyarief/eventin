package repositories

import (
	"testing"
	"time"

	"eventin/internal/models"
)

func TestNormalizePhoneSearch(t *testing.T) {
	for _, tc := range []struct {
		name       string
		raw        string
		wantNorm   string
		wantDigits string
	}{
		{"empty", "", "", ""},
		{"name only", "Ahmad Fauzi", "", ""},
		{"local 08 with separators", "0812-3456-7890", "6281234567890", "081234567890"},
		{"international +62", "+62 812 3456 7890", "6281234567890", "6281234567890"},
		{"prefix 0062", "006281234567890", "6281234567890", "006281234567890"},
		{"prefix 620", "62081234567890", "6281234567890", "62081234567890"},
		{"prefix 8 full", "8123456789", "628123456789", "8123456789"},
		{"partial 0812", "0812", "62812", "0812"},
		{"partial suffix", "4567", "4567", "4567"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			gotNorm, gotDigits := NormalizePhoneSearch(tc.raw)
			if gotNorm != tc.wantNorm || gotDigits != tc.wantDigits {
				t.Fatalf("NormalizePhoneSearch(%q) = (%q, %q), want (%q, %q)", tc.raw, gotNorm, gotDigits, tc.wantNorm, tc.wantDigits)
			}
		})
	}
}

func TestCheckInCandidateStatus(t *testing.T) {
	now := time.Now()
	for _, tc := range []struct {
		name string
		in   models.CheckInCandidate
		want string
	}{
		{
			name: "pending approval",
			in:   models.CheckInCandidate{ApprovalStatus: models.ApprovalStatusPending},
			want: AttendeeStatusPending,
		},
		{
			name: "rejected approval",
			in:   models.CheckInCandidate{ApprovalStatus: models.ApprovalStatusRejected},
			want: AttendeeStatusRejected,
		},
		{
			name: "cancelled",
			in:   models.CheckInCandidate{ApprovalStatus: models.ApprovalStatusApproved, CancelledAt: &now},
			want: CheckInStatusCancelled,
		},
		{
			name: "revoked",
			in:   models.CheckInCandidate{ApprovalStatus: models.ApprovalStatusApproved, Revoked: true},
			want: AttendeeStatusRevoked,
		},
		{
			name: "checked in",
			in:   models.CheckInCandidate{ApprovalStatus: models.ApprovalStatusApproved, CheckedAt: &now},
			want: AttendeeStatusCheckedIn,
		},
		{
			name: "not checked in",
			in:   models.CheckInCandidate{ApprovalStatus: models.ApprovalStatusApproved},
			want: AttendeeStatusNotCheckedIn,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := checkInCandidateStatus(tc.in); got != tc.want {
				t.Fatalf("checkInCandidateStatus(%+v) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}
