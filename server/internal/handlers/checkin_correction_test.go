package handlers

import (
	"testing"

	"github.com/google/uuid"

	"eventin/internal/models"
)

func TestParseCheckInCorrectionBody(t *testing.T) {
	tests := []struct {
		name    string
		body    checkInCorrectionBody
		wantErr bool
	}{
		{
			name:    "undo with reason ok",
			body:    checkInCorrectionBody{Action: "undo", Reason: "Salah pindai"},
			wantErr: false,
		},
		{
			name:    "undo without reason rejected",
			body:    checkInCorrectionBody{Action: "undo", Reason: "   "},
			wantErr: true,
		},
		{
			name:    "correction with reason ok",
			body:    checkInCorrectionBody{Action: "correction", Gate: "Gerbang B", Reason: "Koreksi gerbang"},
			wantErr: false,
		},
		{
			name:    "correction without reason rejected",
			body:    checkInCorrectionBody{Action: "correction", Gate: "Gerbang B"},
			wantErr: true,
		},
		{
			name:    "check_out without reason ok",
			body:    checkInCorrectionBody{Action: "check_out", Gate: "Gerbang Keluar"},
			wantErr: false,
		},
		{
			name:    "invalid action rejected",
			body:    checkInCorrectionBody{Action: "reset", Reason: "test"},
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, _, _, err := parseCheckInCorrectionBody(tc.body)
			if (err != nil) != tc.wantErr {
				t.Fatalf("parseCheckInCorrectionBody() err = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}

func TestParseCheckInAuditFilter(t *testing.T) {
	eventID := uuid.New()
	regID := uuid.New()

	filter, err := parseCheckInAuditFilter(eventID, regID.String(), models.CheckInAuditUndo, "10", "5")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if filter.RegistrationID == nil || *filter.RegistrationID != regID {
		t.Fatalf("unexpected RegistrationID: %v", filter.RegistrationID)
	}
	if filter.Action != models.CheckInAuditUndo || filter.Limit != 10 || filter.Offset != 5 {
		t.Fatalf("unexpected filter: %+v", filter)
	}

	if _, err = parseCheckInAuditFilter(eventID, "not-a-uuid", "", "", ""); err == nil {
		t.Fatal("expected error for invalid registration_id")
	}
	if _, err = parseCheckInAuditFilter(eventID, "", "invalid_action", "", ""); err == nil {
		t.Fatal("expected error for invalid action")
	}
	if _, err = parseCheckInAuditFilter(eventID, "", "", "200", ""); err == nil {
		t.Fatal("expected error for limit > 100")
	}
}

func TestIsValidScanStatusIncludesNewStatuses(t *testing.T) {
	for _, s := range []string{
		models.ScanStatusCheckedOut,
		models.ScanStatusReentered,
		models.ScanStatusReentryDenied,
	} {
		if !isValidScanStatus(s) {
			t.Fatalf("expected scan status %q to be valid", s)
		}
	}
}
