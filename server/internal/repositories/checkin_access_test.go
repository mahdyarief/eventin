package repositories

import (
	"database/sql"
	"strings"
	"testing"

	"github.com/google/uuid"

	"eventin/internal/lib/apperr"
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

func TestTicketCredentialQuery(t *testing.T) {
	for _, tc := range []struct {
		name    string
		scan    Scan
		wantCol string
	}{
		{name: "qr token", scan: Scan{Token: "tok-123"}, wantCol: "t.token_hash"},
		{name: "manual code", scan: Scan{Code: "CODE123"}, wantCol: "t.code_hash"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			byEvent, crossEvent, hash := ticketCredentialQuery(tc.scan)
			if len(hash) == 0 {
				t.Fatal("expected non-empty digest hash")
			}
			if !strings.Contains(byEvent, "r.event_id = $1 AND "+tc.wantCol+" = $2") {
				t.Fatalf("unexpected byEvent query: %s", byEvent)
			}
			if !strings.Contains(byEvent, "FOR UPDATE OF r") {
				t.Fatalf("byEvent query must lock registrations first (FOR UPDATE OF r): %s", byEvent)
			}
			if !strings.Contains(crossEvent, "WHERE "+tc.wantCol+" = $1 LIMIT 1") {
				t.Fatalf("unexpected crossEvent query: %s", crossEvent)
			}
			if strings.Contains(crossEvent, "$2") {
				t.Fatalf("crossEvent query must not reference $2: %s", crossEvent)
			}
		})
	}
}

func TestApplyCheckInReplay(t *testing.T) {
	res := models.CheckIn{
		Name:   "Budi",
		Result: models.ScanStatusAlreadyCheckedIn,
	}
	snap := checkInSnapshot{
		Found:        true,
		ReentryCount: 1,
	}
	applyCheckInReplay(&res, true, snap)
	if res.Result != models.ScanStatusAccepted {
		t.Fatalf("accepted replay got status %q, want %q", res.Result, models.ScanStatusAccepted)
	}
	if res.ReentryCount != 1 {
		t.Fatalf("accepted replay expected snapshot reentry_count=1, got %d", res.ReentryCount)
	}

	applyCheckInReplay(&res, false, snap)
	if res.Result != models.ScanStatusAlreadyCheckedIn {
		t.Fatalf("rejected replay got status %q, want %q", res.Result, models.ScanStatusAlreadyCheckedIn)
	}
}

func TestBuildDeniedScanLogCrossEvent(t *testing.T) {
	eventID := uuid.New()
	otherEventID := uuid.New()
	staffID := uuid.New()
	ticketID := uuid.New()
	regID := uuid.New()
	sessionID := uuid.New()
	scan := Scan{EventID: eventID, UserID: staffID, Token: "tok"}

	cross := ticketCheckInMeta{
		TicketID:       ticketID,
		RegistrationID: regID,
		EventID:        otherEventID,
		Name:           "Peserta Acara Lain",
		SessionID:      &sessionID,
		HasTicket:      true,
	}
	logCross := buildDeniedScanLog(scan, "Gerbang A", models.ScanMethodQR, models.ScanStatusWrongEvent, "Tiket terdaftar untuk acara lain.", cross)
	if logCross.TicketID != nil || logCross.RegistrationID != nil || logCross.SessionID != nil || logCross.AttendeeName != "" {
		t.Fatalf("cross-event scan log leaked foreign event metadata: %+v", logCross)
	}
	if logCross.EventID != eventID || logCross.Status != models.ScanStatusWrongEvent {
		t.Fatalf("unexpected cross-event log envelope: %+v", logCross)
	}

	same := cross
	same.EventID = eventID
	logSame := buildDeniedScanLog(scan, "Gerbang A", models.ScanMethodQR, models.ScanStatusRevoked, "Tiket sudah dicabut.", same)
	if logSame.TicketID == nil || *logSame.TicketID != ticketID ||
		logSame.RegistrationID == nil || *logSame.RegistrationID != regID ||
		logSame.SessionID == nil || *logSame.SessionID != sessionID ||
		logSame.AttendeeName != "Peserta Acara Lain" {
		t.Fatalf("same-event scan log missing metadata: %+v", logSame)
	}

	if status, _ := apperr.From(checkInAccessError(models.ScanStatusWrongEvent, "Tiket terdaftar untuk acara lain.")); status != 404 {
		t.Fatalf("wrong event status = %d, want 404", status)
	}
	if status, _ := apperr.From(checkInAccessError(models.ScanStatusRevoked, "Tiket sudah dicabut.")); status != 404 {
		t.Fatalf("revoked status = %d, want 404", status)
	}
}
