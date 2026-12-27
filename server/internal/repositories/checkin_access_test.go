package repositories

import (
	"database/sql"
	"testing"

	"github.com/google/uuid"

	"eventin/internal/models"
)

func TestEvaluateCheckInAccess(t *testing.T) {
	eventID := uuid.New()
	otherEventID := uuid.New()
	sessionA := uuid.New()
	sessionB := uuid.New()

	baseTicket := func() ticketCheckInMeta {
		return ticketCheckInMeta{
			TicketID:       uuid.New(),
			RegistrationID: uuid.New(),
			EventID:        eventID,
			Name:           "Budi",
			SessionID:      &sessionA,
			SessionTitle:   "Sesi Pagi",
			Gate:           "Gerbang A",
			ApprovalStatus: models.ApprovalStatusApproved,
			EventStatus:    models.EventStatusPublished,
			HasTicket:      true,
		}
	}

	cases := []struct {
		name       string
		access     staffAccess
		scanGate   string
		mutate     func(m *ticketCheckInMeta)
		wantGate   string
		wantStatus string
	}{
		{
			name:       "unrestricted manager accepted",
			access:     staffAccess{Role: "manager"},
			scanGate:   "Gerbang A",
			wantGate:   "Gerbang A",
			wantStatus: models.ScanStatusAccepted,
		},
		{
			name:       "assigned gate defaults empty scan gate",
			access:     staffAccess{Role: "staff", AssignedGate: "Gerbang A"},
			scanGate:   "",
			wantGate:   "Gerbang A",
			wantStatus: models.ScanStatusAccepted,
		},
		{
			name:       "assigned gate case-insensitive match",
			access:     staffAccess{Role: "staff", AssignedGate: "gerbang a"},
			scanGate:   "GERBANG A",
			wantGate:   "gerbang a",
			wantStatus: models.ScanStatusAccepted,
		},
		{
			name:       "wrong event rejected",
			access:     staffAccess{Role: "staff", AssignedGate: "Gerbang A"},
			mutate:     func(m *ticketCheckInMeta) { m.EventID = otherEventID },
			wantGate:   "Gerbang A",
			wantStatus: models.ScanStatusWrongEvent,
		},
		{
			name:       "revoked ticket rejected",
			access:     staffAccess{Role: "staff"},
			mutate:     func(m *ticketCheckInMeta) { m.RevokedAt = sql.NullTime{Valid: true} },
			wantStatus: models.ScanStatusRevoked,
		},
		{
			name:       "unapproved registration denied",
			access:     staffAccess{Role: "staff"},
			mutate:     func(m *ticketCheckInMeta) { m.ApprovalStatus = models.ApprovalStatusPending },
			wantStatus: models.ScanStatusDenied,
		},
		{
			name:       "cancelled registration denied",
			access:     staffAccess{Role: "staff"},
			mutate:     func(m *ticketCheckInMeta) { m.CancelledAt = sql.NullTime{Valid: true} },
			wantStatus: models.ScanStatusDenied,
		},
		{
			name:       "wrong session rejected",
			access:     staffAccess{Role: "staff", AssignedSessionID: &sessionB, AssignedSession: "Sesi Siang"},
			wantStatus: models.ScanStatusWrongSession,
		},
		{
			name:       "matching session accepted",
			access:     staffAccess{Role: "staff", AssignedSessionID: &sessionA, AssignedSession: "Sesi Pagi"},
			wantStatus: models.ScanStatusAccepted,
		},
		{
			name:       "ticket gate mismatch denied",
			access:     staffAccess{Role: "staff", AssignedGate: "Gerbang B"},
			scanGate:   "Gerbang B",
			wantGate:   "Gerbang B",
			wantStatus: models.ScanStatusDenied,
		},
		{
			name:       "staff scan gate mismatch denied",
			access:     staffAccess{Role: "staff", AssignedGate: "Gerbang A"},
			scanGate:   "Gerbang B",
			wantGate:   "Gerbang A",
			wantStatus: models.ScanStatusDenied,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ticket := baseTicket()
			if tc.mutate != nil {
				tc.mutate(&ticket)
			}
			gotGate, gotStatus, gotMsg := evaluateCheckInAccess(eventID, tc.access, tc.scanGate, ticket)
			if gotGate != tc.wantGate || gotStatus != tc.wantStatus {
				t.Fatalf("got (%q, %q, %q), want gate=%q status=%q", gotGate, gotStatus, gotMsg, tc.wantGate, tc.wantStatus)
			}
			if tc.wantStatus != models.ScanStatusAccepted && gotMsg == "" {
				t.Fatalf("expected clear error message for status %q", tc.wantStatus)
			}
		})
	}
}

func TestBuildScanLogWhere(t *testing.T) {
	eventID := uuid.New()
	staffID := uuid.New()
	sessionID := uuid.New()
	where, args := buildScanLogWhere(models.ScanLogFilter{
		EventID:   eventID,
		ScannedBy: &staffID,
		Status:    models.ScanStatusWrongSession,
		Gate:      "Gerbang A",
		SessionID: &sessionID,
	})
	if len(args) != 5 {
		t.Fatalf("expected 5 args, got %d (%s)", len(args), where)
	}
	if args[0] != eventID || args[1] != staffID || args[2] != models.ScanStatusWrongSession || args[3] != "Gerbang A" || args[4] != sessionID {
		t.Fatalf("unexpected args order: %+v", args)
	}
}
