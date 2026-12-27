package handlers

import (
	"testing"

	"github.com/google/uuid"

	"eventin/internal/models"
)

func TestParseStaffAssignmentBody(t *testing.T) {
	sessionID := uuid.New()
	cases := []struct {
		name    string
		body    staffAssignmentBody
		invalid bool
		check   func(t *testing.T, email, role, gate string, sid *uuid.UUID)
	}{
		{
			name: "valid with gate and session",
			body: staffAssignmentBody{
				Email:             "Petugas@Example.com",
				Role:              "staff",
				AssignedGate:      " Gerbang Utara ",
				AssignedSessionID: sessionID.String(),
			},
			check: func(t *testing.T, email, role, gate string, sid *uuid.UUID) {
				if email != "petugas@example.com" || role != "staff" || gate != "Gerbang Utara" || sid == nil || *sid != sessionID {
					t.Fatalf("unexpected result: email=%q role=%q gate=%q sid=%v", email, role, gate, sid)
				}
			},
		},
		{
			name: "default role staff without gate",
			body: staffAssignmentBody{Email: "panitia@example.com"},
			check: func(t *testing.T, email, role, gate string, sid *uuid.UUID) {
				if role != "staff" || gate != "" || sid != nil {
					t.Fatalf("unexpected defaults: role=%q gate=%q sid=%v", role, gate, sid)
				}
			},
		},
		{name: "invalid role", body: staffAssignmentBody{Email: "a@b.com", Role: "owner"}, invalid: true},
		{name: "invalid email", body: staffAssignmentBody{Email: "bukan-email"}, invalid: true},
		{name: "invalid session uuid", body: staffAssignmentBody{Email: "a@b.com", AssignedSessionID: "abc"}, invalid: true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			email, role, gate, sid, err := parseStaffAssignmentBody(tc.body)
			if (err != nil) != tc.invalid {
				t.Fatalf("err=%v, want invalid=%v", err, tc.invalid)
			}
			if err == nil && tc.check != nil {
				tc.check(t, email, role, gate, sid)
			}
		})
	}
}

func TestParseScanLogFilter(t *testing.T) {
	eventID := uuid.New()
	callerID := uuid.New()
	otherStaffID := uuid.New()
	sessionID := uuid.New()

	t.Run("manager filters by staff status gate session", func(t *testing.T) {
		f, err := parseScanLogFilter(eventID, callerID, true, scanLogQueryParams{
			Status:    models.ScanStatusWrongSession,
			Gate:      " Gerbang A ",
			SessionID: sessionID.String(),
			StaffID:   otherStaffID.String(),
			Limit:     "50",
			Offset:    "25",
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if f.Limit != 50 || f.Offset != 25 || f.Gate != "Gerbang A" || f.Status != models.ScanStatusWrongSession {
			t.Fatalf("unexpected filter: %+v", f)
		}
		if f.ScannedBy == nil || *f.ScannedBy != otherStaffID || f.SessionID == nil || *f.SessionID != sessionID {
			t.Fatalf("unexpected uuid filters: %+v", f)
		}
	})

	t.Run("staff forced to own scan logs", func(t *testing.T) {
		f, err := parseScanLogFilter(eventID, callerID, false, scanLogQueryParams{
			StaffID: otherStaffID.String(),
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if f.ScannedBy == nil || *f.ScannedBy != callerID {
			t.Fatalf("expected callerID %v, got %v", callerID, f.ScannedBy)
		}
	})

	t.Run("invalid status rejected", func(t *testing.T) {
		if _, err := parseScanLogFilter(eventID, callerID, true, scanLogQueryParams{Status: "unknown"}); err == nil {
			t.Fatal("expected error for invalid status")
		}
	})

	t.Run("limit out of range rejected", func(t *testing.T) {
		if _, err := parseScanLogFilter(eventID, callerID, true, scanLogQueryParams{Limit: "200"}); err == nil {
			t.Fatal("expected error for limit > 100")
		}
	})
}
