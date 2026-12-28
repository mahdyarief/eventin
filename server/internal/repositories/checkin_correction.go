package repositories

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"eventin/internal/lib/apperr"
	"eventin/internal/models"
)

// CheckInTransition describes what a scan should do for an existing checkins row.
type CheckInTransition struct {
	Allowed         bool
	IsReentry       bool
	ScanStatus      string
	Message         string
	NextStatus      string
	IncrementReentr bool
}

// ResolveCheckInTransition decides whether a ticket with an existing checkins row
// can be checked in again, re-entered, or rejected.
func ResolveCheckInTransition(existingStatus string, allowReentry bool) CheckInTransition {
	switch existingStatus {
	case "":
		return CheckInTransition{
			Allowed:    true,
			ScanStatus: models.ScanStatusAccepted,
			Message:    "Kehadiran tercatat.",
			NextStatus: models.CheckInStateCheckedIn,
		}
	case models.CheckInStateUndone:
		return CheckInTransition{
			Allowed:    true,
			ScanStatus: models.ScanStatusAccepted,
			Message:    "Kehadiran tercatat kembali.",
			NextStatus: models.CheckInStateCheckedIn,
		}
	case models.CheckInStateCheckedOut:
		if allowReentry {
			return CheckInTransition{
				Allowed:         true,
				IsReentry:       true,
				ScanStatus:      models.ScanStatusReentered,
				Message:         "Peserta masuk kembali.",
				NextStatus:      models.CheckInStateCheckedIn,
				IncrementReentr: true,
			}
		}
		return CheckInTransition{
			Allowed:    false,
			ScanStatus: models.ScanStatusReentryDenied,
			Message:    "Peserta sudah check-out dan acara tidak mengizinkan masuk kembali.",
		}
	default:
		return CheckInTransition{
			Allowed:    false,
			ScanStatus: models.ScanStatusAlreadyCheckedIn,
			Message:    "Tiket sudah digunakan.",
		}
	}
}

// CheckInCorrectionInput carries a staff correction or check-out request.
type CheckInCorrectionInput struct {
	EventID        uuid.UUID
	RegistrationID uuid.UUID
	ActorID        uuid.UUID
	Action         string
	Gate           string
	Reason         string
	GlobalRole     string // see Scan.GlobalRole
}

func validateCorrectionState(action, currentStatus, reason string) error {
	trimmedReason := strings.TrimSpace(reason)
	if (action == models.CheckInAuditUndo || action == models.CheckInAuditCorrection) && trimmedReason == "" {
		return apperr.New(apperr.KindBadRequest, "Alasan wajib diisi untuk undo atau koreksi kehadiran.")
	}
	if len(trimmedReason) > 500 {
		return apperr.New(apperr.KindBadRequest, "Alasan maksimal 500 karakter.")
	}
	switch action {
	case models.CheckInAuditUndo:
		if currentStatus != models.CheckInStateCheckedIn && currentStatus != models.CheckInStateCheckedOut {
			return apperr.New(apperr.KindConflict, "Peserta belum memiliki kehadiran aktif untuk dibatalkan.")
		}
		return nil
	case models.CheckInAuditCheckOut:
		if currentStatus != models.CheckInStateCheckedIn {
			return apperr.New(apperr.KindConflict, "Hanya peserta yang sedang hadir yang dapat melakukan check-out.")
		}
		return nil
	case models.CheckInAuditCorrection:
		if currentStatus == "" {
			return apperr.New(apperr.KindConflict, "Peserta belum pernah check-in.")
		}
		return nil
	default:
		return apperr.New(apperr.KindBadRequest, "Tindakan koreksi check-in tidak valid.")
	}
}

const insertCheckInAuditSQL = `
	INSERT INTO checkin_audit_logs (
		event_id, ticket_id, registration_id, action, actor_id,
		gate, reason, previous_checked_at, previous_gate, previous_status
	) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
	RETURNING id, acted_at`

func insertCheckInAuditTx(ctx context.Context, tx *sql.Tx, entry *models.CheckInAuditLog) error {
	return tx.QueryRowContext(
		ctx,
		insertCheckInAuditSQL,
		entry.EventID, entry.TicketID, entry.RegistrationID, entry.Action, entry.ActorID,
		entry.Gate, entry.Reason, entry.PreviousCheckedAt, entry.PreviousGate, entry.PreviousStatus,
	).Scan(&entry.ID, &entry.ActedAt)
}

func (r *EventRepository) CheckOut(ctx context.Context, s Scan, reason string) (models.CheckIn, error) {
	var result models.CheckIn
	method := scanMethod(s)
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return result, err
	}
	defer tx.Rollback()

	access, err := loadStaffAccessTx(ctx, tx, s.EventID, s.UserID, s.GlobalRole)
	if err != nil {
		return result, err
	}
	meta, found, err := lookupTicketMetaTx(ctx, tx, s)
	if err != nil {
		return result, err
	}
	if !found || meta.EventID != s.EventID || !meta.HasTicket {
		return result, apperr.New(apperr.KindNotFound, "Tiket tidak ditemukan untuk acara ini.")
	}
	gate, gateAllowed := effectiveCheckInGate(access, s.Gate)
	if !gateAllowed {
		return result, apperr.New(apperr.KindForbidden, "Petugas ditetapkan di gerbang %s.", access.AssignedGate)
	}

	var currentStatus, prevGate string
	var prevCheckedAt time.Time
	err = tx.QueryRowContext(ctx,
		`SELECT status, checked_at, gate FROM checkins WHERE ticket_id=$1 FOR UPDATE`,
		meta.TicketID,
	).Scan(&currentStatus, &prevCheckedAt, &prevGate)
	if errors.Is(err, sql.ErrNoRows) {
		return result, apperr.New(apperr.KindConflict, "Peserta belum melakukan check-in.")
	}
	if err != nil {
		return result, err
	}
	if err = validateCorrectionState(models.CheckInAuditCheckOut, currentStatus, reason); err != nil {
		return result, err
	}
	if gate == "" {
		gate = prevGate
	}

	var checkedOutAt time.Time
	if err = tx.QueryRowContext(ctx, `
		UPDATE checkins
		SET status = $2,
		    checked_out_at = clock_timestamp(),
		    checked_out_by = $3,
		    checked_out_gate = $4
		WHERE ticket_id = $1
		RETURNING checked_out_at`,
		meta.TicketID, models.CheckInStateCheckedOut, s.UserID, gate,
	).Scan(&checkedOutAt); err != nil {
		return result, err
	}

	audit := models.CheckInAuditLog{
		EventID:           s.EventID,
		TicketID:          &meta.TicketID,
		RegistrationID:    meta.RegistrationID,
		Action:            models.CheckInAuditCheckOut,
		ActorID:           s.UserID,
		Gate:              gate,
		Reason:            strings.TrimSpace(reason),
		PreviousCheckedAt: &prevCheckedAt,
		PreviousGate:      prevGate,
		PreviousStatus:    currentStatus,
	}
	if err = insertCheckInAuditTx(ctx, tx, &audit); err != nil {
		return result, err
	}
	if err = insertScanLogTx(ctx, tx, models.ScanLog{
		EventID:        s.EventID,
		TicketID:       &meta.TicketID,
		RegistrationID: &meta.RegistrationID,
		SessionID:      meta.SessionID,
		ScannedBy:      s.UserID,
		Gate:           gate,
		Method:         method,
		Status:         models.ScanStatusCheckedOut,
		Message:        "Peserta check-out.",
		AttendeeName:   meta.Name,
	}); err != nil {
		return result, err
	}

	result = models.CheckIn{
		Name:         meta.Name,
		CheckedAt:    prevCheckedAt,
		CheckedOutAt: &checkedOutAt,
		Result:       models.ScanStatusCheckedOut,
		Gate:         gate,
		SessionTitle: meta.SessionTitle,
		Message:      "Check-out berhasil dicatat.",
	}
	return result, tx.Commit()
}

func (r *EventRepository) CorrectCheckIn(ctx context.Context, input CheckInCorrectionInput) (models.CheckInCorrectionResult, error) {
	var out models.CheckInCorrectionResult
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return out, err
	}
	defer tx.Rollback()

	if _, err = loadStaffAccessTx(ctx, tx, input.EventID, input.ActorID, input.GlobalRole); err != nil {
		return out, err
	}

	var ticketID uuid.UUID
	var attendeeName string
	err = tx.QueryRowContext(ctx, `
		SELECT t.id, r.name
		FROM registrations r
		JOIN tickets t ON t.registration_id = r.id
		WHERE r.event_id = $1 AND r.id = $2
		FOR UPDATE OF t`,
		input.EventID, input.RegistrationID,
	).Scan(&ticketID, &attendeeName)
	if errors.Is(err, sql.ErrNoRows) {
		return out, apperr.New(apperr.KindNotFound, "Peserta atau tiket tidak ditemukan.")
	}
	if err != nil {
		return out, err
	}

	var currentStatus, prevGate string
	var prevCheckedAt time.Time
	err = tx.QueryRowContext(ctx,
		`SELECT status, checked_at, gate FROM checkins WHERE ticket_id=$1 FOR UPDATE`,
		ticketID,
	).Scan(&currentStatus, &prevCheckedAt, &prevGate)
	if errors.Is(err, sql.ErrNoRows) {
		return out, apperr.New(apperr.KindConflict, "Peserta belum memiliki catatan check-in.")
	}
	if err != nil {
		return out, err
	}
	reason := strings.TrimSpace(input.Reason)
	if err = validateCorrectionState(input.Action, currentStatus, reason); err != nil {
		return out, err
	}
	nextGate := strings.TrimSpace(input.Gate)
	if nextGate == "" {
		nextGate = prevGate
	}

	switch input.Action {
	case models.CheckInAuditUndo:
		_, err = tx.ExecContext(ctx,
			`UPDATE checkins SET status=$2, checked_out_at=NULL, checked_out_by=NULL, checked_out_gate='' WHERE ticket_id=$1`,
			ticketID, models.CheckInStateUndone,
		)
	case models.CheckInAuditCheckOut:
		_, err = tx.ExecContext(ctx,
			`UPDATE checkins SET status=$2, checked_out_at=clock_timestamp(), checked_out_by=$3, checked_out_gate=$4 WHERE ticket_id=$1`,
			ticketID, models.CheckInStateCheckedOut, input.ActorID, nextGate,
		)
	case models.CheckInAuditCorrection:
		_, err = tx.ExecContext(ctx,
			`UPDATE checkins SET status=$2, gate=$3, checked_out_at=NULL, checked_out_by=NULL, checked_out_gate='' WHERE ticket_id=$1`,
			ticketID, models.CheckInStateCheckedIn, nextGate,
		)
	}
	if err != nil {
		return out, err
	}

	audit := models.CheckInAuditLog{
		EventID:           input.EventID,
		TicketID:          &ticketID,
		RegistrationID:    input.RegistrationID,
		AttendeeName:      attendeeName,
		Action:            input.Action,
		ActorID:           input.ActorID,
		Gate:              nextGate,
		Reason:            reason,
		PreviousCheckedAt: &prevCheckedAt,
		PreviousGate:      prevGate,
		PreviousStatus:    currentStatus,
	}
	if err = insertCheckInAuditTx(ctx, tx, &audit); err != nil {
		return out, err
	}
	_ = tx.QueryRowContext(ctx, `SELECT coalesce(email, '') FROM authula.users WHERE id=$1`, input.ActorID).Scan(&audit.ActorEmail)

	attendee, err := attendeeByID(ctx, tx, input.EventID, input.RegistrationID)
	if err != nil {
		return out, err
	}
	out = models.CheckInCorrectionResult{Attendee: attendee, Audit: audit}
	return out, tx.Commit()
}

func buildCheckInAuditWhere(filter models.CheckInAuditFilter) (string, []any) {
	clauses := []string{"l.event_id = $1"}
	args := []any{filter.EventID}
	add := func(expr string, val any) {
		args = append(args, val)
		clauses = append(clauses, fmt.Sprintf(expr, len(args)))
	}
	if filter.RegistrationID != nil && *filter.RegistrationID != uuid.Nil {
		add("l.registration_id = $%d", *filter.RegistrationID)
	}
	if filter.Action != "" {
		add("l.action = $%d", filter.Action)
	}
	return strings.Join(clauses, " AND "), args
}

func (r *EventRepository) ListCheckInAuditLogs(ctx context.Context, filter models.CheckInAuditFilter) (models.CheckInAuditList, error) {
	if filter.Limit <= 0 || filter.Limit > 100 {
		filter.Limit = 25
	}
	if filter.Offset < 0 {
		filter.Offset = 0
	}
	result := models.CheckInAuditList{Items: []models.CheckInAuditLog{}, Limit: filter.Limit, Offset: filter.Offset}
	where, args := buildCheckInAuditWhere(filter)
	if err := r.queryRowContext(ctx, `SELECT count(*) FROM checkin_audit_logs l WHERE `+where, args...).Scan(&result.Total); err != nil {
		return result, err
	}
	args = append(args, filter.Limit, filter.Offset)
	query := fmt.Sprintf(`
		SELECT l.id, l.event_id, l.ticket_id, l.registration_id, coalesce(r.name, ''),
		       l.action, l.actor_id, coalesce(a.email, ''), l.acted_at, l.gate,
		       l.reason, l.previous_checked_at, l.previous_gate, l.previous_status
		FROM checkin_audit_logs l
		LEFT JOIN registrations r ON r.id = l.registration_id
		LEFT JOIN authula.users a ON a.id = l.actor_id
		WHERE %s
		ORDER BY l.acted_at DESC, l.id DESC
		LIMIT $%d OFFSET $%d`, where, len(args)-1, len(args))
	rows, err := r.queryContext(ctx, query, args...)
	if err != nil {
		return result, err
	}
	items, err := collectRows(rows, func(row rowScanner) (models.CheckInAuditLog, error) {
		var l models.CheckInAuditLog
		err := row.Scan(
			&l.ID, &l.EventID, &l.TicketID, &l.RegistrationID, &l.AttendeeName,
			&l.Action, &l.ActorID, &l.ActorEmail, &l.ActedAt, &l.Gate,
			&l.Reason, &l.PreviousCheckedAt, &l.PreviousGate, &l.PreviousStatus,
		)
		return l, err
	})
	if err != nil {
		return result, err
	}
	result.Items = items
	return result, nil
}
