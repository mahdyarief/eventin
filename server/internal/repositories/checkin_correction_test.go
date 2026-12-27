package repositories

import (
	"testing"

	"eventin/internal/models"
)

func TestResolveCheckInTransition(t *testing.T) {
	tests := []struct {
		name            string
		existingStatus  string
		allowReentry    bool
		wantAllowed     bool
		wantReentry     bool
		wantScanStatus  string
		wantIncrementRe bool
	}{
		{
			name:           "first check-in",
			existingStatus: "",
			allowReentry:   false,
			wantAllowed:    true,
			wantScanStatus: models.ScanStatusAccepted,
		},
		{
			name:           "re-check-in after undo",
			existingStatus: models.CheckInStateUndone,
			allowReentry:   false,
			wantAllowed:    true,
			wantScanStatus: models.ScanStatusAccepted,
		},
		{
			name:            "reentry allowed after check-out",
			existingStatus:  models.CheckInStateCheckedOut,
			allowReentry:    true,
			wantAllowed:     true,
			wantReentry:     true,
			wantScanStatus:  models.ScanStatusReentered,
			wantIncrementRe: true,
		},
		{
			name:           "reentry denied after check-out",
			existingStatus: models.CheckInStateCheckedOut,
			allowReentry:   false,
			wantAllowed:    false,
			wantScanStatus: models.ScanStatusReentryDenied,
		},
		{
			name:           "duplicate while checked in",
			existingStatus: models.CheckInStateCheckedIn,
			allowReentry:   true,
			wantAllowed:    false,
			wantScanStatus: models.ScanStatusAlreadyCheckedIn,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := ResolveCheckInTransition(tc.existingStatus, tc.allowReentry)
			if got.Allowed != tc.wantAllowed {
				t.Fatalf("Allowed = %v, want %v", got.Allowed, tc.wantAllowed)
			}
			if got.IsReentry != tc.wantReentry {
				t.Fatalf("IsReentry = %v, want %v", got.IsReentry, tc.wantReentry)
			}
			if got.ScanStatus != tc.wantScanStatus {
				t.Fatalf("ScanStatus = %q, want %q", got.ScanStatus, tc.wantScanStatus)
			}
			if got.IncrementReentr != tc.wantIncrementRe {
				t.Fatalf("IncrementReentr = %v, want %v", got.IncrementReentr, tc.wantIncrementRe)
			}
		})
	}
}

func TestValidateCorrectionState(t *testing.T) {
	tests := []struct {
		name          string
		action        string
		currentStatus string
		reason        string
		wantErr       bool
	}{
		{"undo requires reason", models.CheckInAuditUndo, models.CheckInStateCheckedIn, "   ", true},
		{"undo checked in with reason", models.CheckInAuditUndo, models.CheckInStateCheckedIn, "Salah scan peserta", false},
		{"undo checked out with reason", models.CheckInAuditUndo, models.CheckInStateCheckedOut, "Koreksi admin", false},
		{"undo already undone rejected", models.CheckInAuditUndo, models.CheckInStateUndone, "Alasan valid", true},
		{"correction requires reason", models.CheckInAuditCorrection, models.CheckInStateCheckedIn, "", true},
		{"correction checked in with reason", models.CheckInAuditCorrection, models.CheckInStateCheckedIn, "Pindah gerbang B", false},
		{"correction never checked in rejected", models.CheckInAuditCorrection, "", "Alasan valid", true},
		{"checkout checked in without reason ok", models.CheckInAuditCheckOut, models.CheckInStateCheckedIn, "", false},
		{"checkout already checked out rejected", models.CheckInAuditCheckOut, models.CheckInStateCheckedOut, "", true},
		{"checkout undone rejected", models.CheckInAuditCheckOut, models.CheckInStateUndone, "", true},
		{"invalid action rejected", "delete", models.CheckInStateCheckedIn, "Alasan", true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := validateCorrectionState(tc.action, tc.currentStatus, tc.reason)
			if (err != nil) != tc.wantErr {
				t.Fatalf("validateCorrectionState() err = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}
