package repositories

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"eventin/internal/lib/apperr"
	"eventin/internal/models"
)

type staffAccess struct {
	Role              string
	AssignedGate      string
	AssignedSessionID *uuid.UUID
	AssignedSession   string
}

type ticketCheckInMeta struct {
	TicketID       uuid.UUID
	RegistrationID uuid.UUID
	EventID        uuid.UUID
	Name           string
	SessionID      *uuid.UUID
	SessionTitle   string
	Gate           string
	ApprovalStatus string
	CancelledAt    sql.NullTime
	RevokedAt      sql.NullTime
	EventStatus    string
	AllowReentry   bool
	HasTicket      bool
}

func sameGate(a, b string) bool {
	return strings.EqualFold(strings.TrimSpace(a), strings.TrimSpace(b))
}

func scanMethod(s Scan) string {
	if s.Token != "" {
		return models.ScanMethodQR
	}
	if s.Code != "" {
		return models.ScanMethodCode
	}
	return models.ScanMethodSearch
}

func effectiveCheckInGate(access staffAccess, scanGate string) (string, bool) {
	assigned := strings.TrimSpace(access.AssignedGate)
	requested := strings.TrimSpace(scanGate)
	if assigned == "" {
		return requested, true
	}
	if requested == "" || sameGate(assigned, requested) {
		return assigned, true
	}
	return assigned, false
}

// pinGate makes access a gate-only assignment at gate, dropping any session
// limit, when gate is set (a public check-in link); "" keeps access as is.
func pinGate(access staffAccess, gate string) staffAccess {
	if gate == "" {
		return access
	}
	return staffAccess{Role: access.Role, AssignedGate: gate}
}

func evaluateCheckInAccess(expectedEventID uuid.UUID, access staffAccess, scanGate string, t ticketCheckInMeta) (string, string, string) {
	gate, gateAllowed := effectiveCheckInGate(access, scanGate)
	if t.EventID != expectedEventID {
		return gate, models.ScanStatusWrongEvent, "Tiket terdaftar untuk acara lain."
	}
	if t.EventStatus != models.EventStatusPublished && t.EventStatus != models.EventStatusClosed {
		return gate, models.ScanStatusDenied, "Acara tidak aktif untuk check-in."
	}
	if t.ApprovalStatus != models.ApprovalStatusApproved {
		return gate, models.ScanStatusDenied, "Tiket belum disetujui atau ditolak."
	}
	if t.CancelledAt.Valid {
		return gate, models.ScanStatusDenied, "Pendaftaran telah dibatalkan."
	}
	if !t.HasTicket {
		return gate, models.ScanStatusDenied, "Tiket belum diterbitkan."
	}
	if t.RevokedAt.Valid {
		return gate, models.ScanStatusRevoked, "Tiket sudah dicabut."
	}
	if access.AssignedSessionID != nil && *access.AssignedSessionID != uuid.Nil {
		if t.SessionID == nil || *t.SessionID != *access.AssignedSessionID {
			if access.AssignedSession != "" {
				return gate, models.ScanStatusWrongSession, fmt.Sprintf("Tiket bukan untuk sesi petugas (%s).", access.AssignedSession)
			}
			return gate, models.ScanStatusWrongSession, "Tiket tidak sesuai dengan sesi petugas."
		}
	}
	if !gateAllowed {
		return gate, models.ScanStatusDenied, fmt.Sprintf("Petugas ditetapkan di gerbang %s, bukan %s.", access.AssignedGate, strings.TrimSpace(scanGate))
	}
	if strings.TrimSpace(access.AssignedGate) != "" && strings.TrimSpace(t.Gate) != "" && !sameGate(access.AssignedGate, t.Gate) {
		return gate, models.ScanStatusDenied, fmt.Sprintf("Tiket terdaftar untuk gerbang %s, bukan %s.", t.Gate, access.AssignedGate)
	}
	return gate, models.ScanStatusAccepted, ""
}

func checkInAccessError(status, message string) error {
	switch status {
	case models.ScanStatusWrongEvent, models.ScanStatusRevoked:
		return apperr.New(apperr.KindNotFound, "%s", message)
	case models.ScanStatusWrongSession:
		return apperr.New(apperr.KindForbidden, "%s", message)
	default:
		return apperr.New(apperr.KindForbidden, "%s", message)
	}
}

// loadStaffAccessTx returns the user's event_staff access to the event. An
// unassigned user gets globalRole (from global check-in permissions) or, when
// that is empty, is refused.
func loadStaffAccessTx(ctx context.Context, tx *sql.Tx, eventID, userID uuid.UUID, globalRole string) (staffAccess, error) {
	var a staffAccess
	var role sql.NullString
	err := tx.QueryRowContext(ctx, `
		SELECT s.role, coalesce(s.assigned_gate, ''), s.assigned_session_id, coalesce(es.title, '')
		FROM (SELECT 1) one
		LEFT JOIN event_staff s ON s.event_id = $2 AND s.user_id = $1
		LEFT JOIN event_sessions es ON es.id = s.assigned_session_id`, userID, eventID).Scan(&role, &a.AssignedGate, &a.AssignedSessionID, &a.AssignedSession)
	if err != nil {
		return a, err
	}
	if !role.Valid && globalRole == "" {
		return a, apperr.ErrForbidden
	}
	if !role.Valid {
		a.Role = globalRole
		return a, nil
	}
	a.Role = role.String
	return a, nil
}

const ticketMetaSelect = `
	SELECT t.id, r.id, r.event_id, r.name, r.session_id, coalesce(s.title, ''),
	       COALESCE(NULLIF(r.gate, ''), e.gate),
	       r.approval_status, r.cancelled_at, t.revoked_at, e.status, e.allow_reentry, (t.id IS NOT NULL)
	FROM registrations r
	JOIN events e ON e.id = r.event_id
	LEFT JOIN tickets t ON t.registration_id = r.id
	LEFT JOIN event_sessions s ON s.id = r.session_id`

func scanTicketMeta(row rowScanner) (ticketCheckInMeta, error) {
	var m ticketCheckInMeta
	var ticketID sql.NullString
	err := row.Scan(
		&ticketID, &m.RegistrationID, &m.EventID, &m.Name, &m.SessionID, &m.SessionTitle,
		&m.Gate, &m.ApprovalStatus, &m.CancelledAt, &m.RevokedAt, &m.EventStatus, &m.AllowReentry, &m.HasTicket,
	)
	if err != nil {
		return m, err
	}
	if ticketID.Valid {
		m.TicketID, err = uuid.Parse(ticketID.String)
		if err != nil {
			return m, err
		}
	}
	return m, nil
}

func ticketCredentialColumn(s Scan) (col, credential string) {
	if s.Token != "" {
		return "t.token_hash", s.Token
	}
	return "t.code_hash", s.Code
}

func ticketCredentialQuery(s Scan) (byEvent, crossEvent string, hash []byte) {
	col, credential := ticketCredentialColumn(s)
	// Always lock registrations first (FOR UPDATE OF r), matching the registration_id path.
	byEvent = ticketMetaSelect + ` WHERE r.event_id = $1 AND ` + col + ` = $2 FOR UPDATE OF r`
	crossEvent = ticketMetaSelect + ` WHERE ` + col + ` = $1 LIMIT 1`
	return byEvent, crossEvent, digest(credential)
}

func lockTicketRowTx(ctx context.Context, tx *sql.Tx, s Scan, m *ticketCheckInMeta) (bool, error) {
	if !m.HasTicket {
		return true, nil
	}
	var err error
	if s.RegistrationID != uuid.Nil {
		err = tx.QueryRowContext(ctx,
			`SELECT revoked_at FROM tickets WHERE id = $1 FOR UPDATE`,
			m.TicketID,
		).Scan(&m.RevokedAt)
	} else {
		col, credential := ticketCredentialColumn(s)
		err = tx.QueryRowContext(ctx,
			`SELECT t.revoked_at FROM tickets t WHERE t.id = $1 AND `+col+` = $2 FOR UPDATE`,
			m.TicketID, digest(credential),
		).Scan(&m.RevokedAt)
	}
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

func buildDeniedScanLog(s Scan, gate, method, status, msg string, meta ticketCheckInMeta) models.ScanLog {
	log := models.ScanLog{
		EventID:   s.EventID,
		ScannedBy: s.UserID,
		Gate:      gate,
		Method:    method,
		Status:    status,
		Message:   msg,
	}
	if meta.EventID == s.EventID {
		if meta.HasTicket {
			ticketID := meta.TicketID
			log.TicketID = &ticketID
		}
		regID := meta.RegistrationID
		log.RegistrationID = &regID
		log.SessionID = meta.SessionID
		log.AttendeeName = meta.Name
	}
	return log
}

func lookupTicketMetaTx(ctx context.Context, tx *sql.Tx, s Scan) (ticketCheckInMeta, bool, error) {
	if s.RegistrationID != uuid.Nil {
		m, err := scanTicketMeta(tx.QueryRowContext(ctx,
			ticketMetaSelect+` WHERE r.event_id = $1 AND r.id = $2 FOR UPDATE OF r`,
			s.EventID, s.RegistrationID))
		if errors.Is(err, sql.ErrNoRows) {
			return m, false, nil
		}
		if err != nil {
			return m, false, err
		}
		ok, err := lockTicketRowTx(ctx, tx, s, &m)
		return m, ok, err
	}
	byEventQuery, crossEventQuery, hash := ticketCredentialQuery(s)
	m, err := scanTicketMeta(tx.QueryRowContext(ctx, byEventQuery, s.EventID, hash))
	if !errors.Is(err, sql.ErrNoRows) {
		if err != nil {
			return m, false, err
		}
		ok, err := lockTicketRowTx(ctx, tx, s, &m)
		return m, ok, err
	}
	// Check across events to distinguish a wrong-event ticket from an unknown credential.
	other, err := scanTicketMeta(tx.QueryRowContext(ctx, crossEventQuery, hash))
	if errors.Is(err, sql.ErrNoRows) {
		return other, false, nil
	}
	return other, err == nil, err
}

const insertScanLogSQL = `
	INSERT INTO checkin_scan_logs (
		event_id, ticket_id, registration_id, session_id,
		scanned_by, gate, method, status, message, attendee_name
	) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`

func scanLogArgs(l models.ScanLog) []any {
	return []any{
		l.EventID, l.TicketID, l.RegistrationID, l.SessionID,
		l.ScannedBy, l.Gate, l.Method, l.Status, l.Message, l.AttendeeName,
	}
}

func insertScanLogTx(ctx context.Context, tx *sql.Tx, l models.ScanLog) error {
	_, err := tx.ExecContext(ctx, insertScanLogSQL, scanLogArgs(l)...)
	return err
}

func (r *EventRepository) insertScanLog(ctx context.Context, l models.ScanLog) error {
	_, err := r.execContext(ctx, insertScanLogSQL, scanLogArgs(l)...)
	return err
}

func (r *EventRepository) ListStaff(ctx context.Context, eventID uuid.UUID) ([]models.EventStaffAssignment, error) {
	rows, err := r.queryContext(ctx, `
		SELECT s.user_id, a.email, s.role, coalesce(s.assigned_gate, ''), s.assigned_session_id, coalesce(es.title, '')
		FROM event_staff s
		JOIN authula.users a ON a.id = s.user_id
		LEFT JOIN event_sessions es ON es.id = s.assigned_session_id
		WHERE s.event_id = $1
		ORDER BY CASE WHEN s.role = 'manager' THEN 0 ELSE 1 END, lower(a.email)`, eventID)
	if err != nil {
		return nil, err
	}
	return collectRows(rows, func(row rowScanner) (models.EventStaffAssignment, error) {
		var item models.EventStaffAssignment
		err := row.Scan(
			&item.UserID, &item.Email, &item.Role, &item.AssignedGate,
			&item.AssignedSessionID, &item.AssignedSessionTitle,
		)
		return item, err
	})
}

func (r *EventRepository) AssignStaff(ctx context.Context, eventID uuid.UUID, email, role, assignedGate string, assignedSessionID *uuid.UUID) (models.EventStaffAssignment, error) {
	var out models.EventStaffAssignment
	if assignedSessionID != nil && *assignedSessionID != uuid.Nil {
		var valid bool
		err := r.queryRowContext(ctx,
			`SELECT EXISTS (SELECT 1 FROM event_sessions WHERE id = $1 AND event_id = $2)`,
			*assignedSessionID, eventID).Scan(&valid)
		if err != nil {
			return out, err
		}
		if !valid {
			return out, apperr.New(apperr.KindBadRequest, "Sesi petugas tidak ditemukan pada acara ini.")
		}
	}
	err := r.queryRowContext(ctx, `
		INSERT INTO event_staff(event_id, user_id, role, assigned_gate, assigned_session_id)
		SELECT $1, u.id, $3, $4, $5 FROM users u JOIN authula.users a ON a.id = u.id
		WHERE lower(trim(a.email)) = $2 AND a.email_verified
		  AND NOT EXISTS (SELECT 1 FROM authula.users other WHERE other.id <> a.id
		      AND other.email_verified AND lower(trim(other.email)) = $2)
		ON CONFLICT(event_id, user_id) DO UPDATE SET
		  role = excluded.role,
		  assigned_gate = excluded.assigned_gate,
		  assigned_session_id = excluded.assigned_session_id
		RETURNING user_id, role, assigned_gate, assigned_session_id`,
		eventID, email, role, assignedGate, assignedSessionID,
	).Scan(&out.UserID, &out.Role, &out.AssignedGate, &out.AssignedSessionID)
	if errors.Is(err, sql.ErrNoRows) {
		return out, apperr.New(apperr.KindNotFound, "Akun panitia belum terdaftar.")
	}
	if err != nil {
		return out, err
	}
	out.Email = email
	if out.AssignedSessionID != nil {
		_ = r.queryRowContext(ctx, `SELECT title FROM event_sessions WHERE id = $1`, *out.AssignedSessionID).Scan(&out.AssignedSessionTitle)
	}
	return out, nil
}

func buildScanLogWhere(filter models.ScanLogFilter) (string, []any) {
	clauses := []string{"l.event_id = $1"}
	args := []any{filter.EventID}
	add := func(expr string, val any) {
		args = append(args, val)
		clauses = append(clauses, fmt.Sprintf(expr, len(args)))
	}
	if filter.ScannedBy != nil && *filter.ScannedBy != uuid.Nil {
		add("l.scanned_by = $%d", *filter.ScannedBy)
	}
	if filter.Status != "" {
		add("l.status = $%d", filter.Status)
	}
	if filter.Gate != "" {
		add("lower(trim(l.gate)) = lower(trim($%d))", filter.Gate)
	}
	if filter.SessionID != nil && *filter.SessionID != uuid.Nil {
		add("l.session_id = $%d", *filter.SessionID)
	}
	return strings.Join(clauses, " AND "), args
}

func (r *EventRepository) ListScanLogs(ctx context.Context, filter models.ScanLogFilter) (models.ScanLogList, error) {
	if filter.Limit <= 0 || filter.Limit > 100 {
		filter.Limit = 25
	}
	if filter.Offset < 0 {
		filter.Offset = 0
	}
	result := models.ScanLogList{Items: []models.ScanLog{}, Limit: filter.Limit, Offset: filter.Offset}
	where, args := buildScanLogWhere(filter)
	if err := r.queryRowContext(ctx, `SELECT count(*) FROM checkin_scan_logs l WHERE `+where, args...).Scan(&result.Total); err != nil {
		return result, err
	}
	args = append(args, filter.Limit, filter.Offset)
	query := fmt.Sprintf(`
		SELECT l.id, l.event_id, l.ticket_id, l.registration_id, l.session_id,
		       coalesce(s.title, ''), l.scanned_by, coalesce(a.email, ''),
		       l.scanned_at, l.gate, l.method, l.status, l.message, l.attendee_name
		FROM checkin_scan_logs l
		LEFT JOIN event_sessions s ON s.id = l.session_id
		LEFT JOIN authula.users a ON a.id = l.scanned_by
		WHERE %s
		ORDER BY l.scanned_at DESC, l.id DESC
		LIMIT $%d OFFSET $%d`, where, len(args)-1, len(args))
	rows, err := r.queryContext(ctx, query, args...)
	if err != nil {
		return result, err
	}
	items, err := collectRows(rows, func(row rowScanner) (models.ScanLog, error) {
		var l models.ScanLog
		err := row.Scan(
			&l.ID, &l.EventID, &l.TicketID, &l.RegistrationID, &l.SessionID,
			&l.SessionTitle, &l.ScannedBy, &l.ScannedByEmail,
			&l.ScannedAt, &l.Gate, &l.Method, &l.Status, &l.Message, &l.AttendeeName,
		)
		return l, err
	})
	if err != nil {
		return result, err
	}
	result.Items = items
	return result, nil
}
