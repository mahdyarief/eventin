package repositories

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"

	"eventin/internal/lib/apperr"
	"eventin/internal/models"
)

const (
	AttendeeStatusCheckedIn    = "checked_in"
	AttendeeStatusCheckedOut   = "checked_out"
	AttendeeStatusNotCheckedIn = "not_checked_in"
	AttendeeStatusRevoked      = "revoked"
	AttendeeStatusPending      = "pending"
	AttendeeStatusRejected     = "rejected"
)

type AttendeeFilter struct {
	Search string
	Status string
}

const attendeeSelect = `
 SELECT r.id, r.name, r.email, r.phone, r.registration_group_id, r.session_id,
        coalesce(s.title, ''), r.area, r.gate, r.rsvp_status, r.rsvp_updated_at,
        r.approval_status, r.approval_note, r.approved_at, r.rejected_at, r.invite_id,
        r.cancelled_at, r.created_at,
        CASE WHEN c.status = 'undone' THEN NULL ELSE c.checked_at END,
        c.checked_out_at,
        coalesce(c.status, ''),
        coalesce(c.reentry_count, 0),
        CASE WHEN c.status = 'undone' THEN '' ELSE coalesce(c.gate, '') END,
        t.revoked_at
 FROM registrations r
 LEFT JOIN tickets t ON t.registration_id = r.id
 LEFT JOIN event_sessions s ON s.id = r.session_id
 LEFT JOIN checkins c ON c.ticket_id = t.id`

func attendeeStatus(a models.Attendee) string {
	if a.ApprovalStatus == models.ApprovalStatusPending {
		return AttendeeStatusPending
	}
	if a.ApprovalStatus == models.ApprovalStatusRejected {
		return AttendeeStatusRejected
	}
	if a.RevokedAt != nil {
		return AttendeeStatusRevoked
	}
	if a.CheckInStatus == models.CheckInStateCheckedOut {
		return AttendeeStatusCheckedOut
	}
	if a.CheckedAt != nil && a.CheckInStatus != models.CheckInStateUndone {
		return AttendeeStatusCheckedIn
	}
	return AttendeeStatusNotCheckedIn
}

func scanAttendee(row rowScanner) (models.Attendee, error) {
	var a models.Attendee
	err := row.Scan(
		&a.ID, &a.Name, &a.Email, &a.Phone, &a.RegistrationGroupID, &a.SessionID,
		&a.SessionTitle, &a.Area, &a.AssignedGate, &a.RSVPStatus, &a.RSVPUpdatedAt,
		&a.ApprovalStatus, &a.ApprovalNote, &a.ApprovedAt, &a.RejectedAt, &a.InviteID,
		&a.CancelledAt, &a.CreatedAt, &a.CheckedAt, &a.CheckedOutAt, &a.CheckInStatus,
		&a.ReentryCount, &a.Gate, &a.RevokedAt,
	)
	if err != nil {
		return a, err
	}
	a.Revoked = a.RevokedAt != nil
	a.Status = attendeeStatus(a)
	return a, nil
}

func attendeeByID(ctx context.Context, q interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}, eventID, registrationID uuid.UUID) (models.Attendee, error) {
	a, err := scanAttendee(q.QueryRowContext(ctx, attendeeSelect+` WHERE r.event_id=$1 AND r.id=$2`, eventID, registrationID))
	if errors.Is(err, sql.ErrNoRows) {
		return a, apperr.New(apperr.KindNotFound, "Peserta tidak ditemukan.")
	}
	return a, err
}

func (r *EventRepository) Attendees(ctx context.Context, eventID uuid.UUID, filter AttendeeFilter) ([]models.Attendee, error) {
	query := attendeeSelect + ` WHERE r.event_id=$1`
	args := []any{eventID}

	search := strings.ToLower(strings.TrimSpace(filter.Search))
	if search != "" {
		args = append(args, search)
		query += ` AND (strpos(lower(r.name), $2) > 0 OR strpos(lower(r.email), $2) > 0 OR strpos(lower(r.phone), $2) > 0)`
	}

	switch filter.Status {
	case AttendeeStatusCheckedIn:
		query += ` AND r.approval_status = 'approved' AND c.status = 'checked_in'`
	case AttendeeStatusCheckedOut:
		query += ` AND r.approval_status = 'approved' AND c.status = 'checked_out'`
	case AttendeeStatusNotCheckedIn:
		query += ` AND r.approval_status = 'approved' AND (c.ticket_id IS NULL OR c.status = 'undone') AND t.revoked_at IS NULL`
	case AttendeeStatusRevoked:
		query += ` AND t.revoked_at IS NOT NULL`
	case AttendeeStatusPending:
		query += ` AND r.approval_status = 'pending'`
	case AttendeeStatusRejected:
		query += ` AND r.approval_status = 'rejected'`
	}

	query += ` ORDER BY r.created_at DESC, r.id DESC`
	rows, err := r.queryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	return collectRows(rows, scanAttendee)
}

func (r *EventRepository) AddAttendee(ctx context.Context, eventID uuid.UUID, guest models.Registration, token, code string) (models.Attendee, error) {
	var a models.Attendee
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return a, err
	}
	defer tx.Rollback()

	assigned, err := reserveSeatTx(ctx, tx, eventID, guest.SessionID, guest.Area)
	if err != nil {
		return a, err
	}

	var registration uuid.UUID
	err = tx.QueryRowContext(ctx, `INSERT INTO registrations(event_id,name,email,phone,session_id,area,gate)
        SELECT $1,$2,$3,$4,$5,$6,$7 WHERE NOT EXISTS (
            SELECT 1 FROM registrations WHERE event_id=$1 AND lower(trim(email))=$3
        )
        RETURNING id`, eventID, guest.Name, guest.Email, guest.Phone, assigned.SessionID, assigned.Area, assigned.Gate).Scan(&registration)
	if errors.Is(err, sql.ErrNoRows) {
		return a, apperr.New(apperr.KindConflict, "Email sudah terdaftar pada acara ini.")
	}
	if err != nil {
		return a, err
	}
	encToken, encCode, err := r.encryptTicketCreds(token, code)
	if err != nil {
		return a, err
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO tickets(registration_id,token_hash,code_hash,token,code) VALUES($1,$2,$3,$4,$5)`, registration, digest(token), digest(code), encToken, encCode); err != nil {
		return a, err
	}
	a, err = attendeeByID(ctx, tx, eventID, registration)
	if err != nil {
		return a, err
	}
	return a, tx.Commit()
}

// reserveSeatTx locks the event and checks every quota (event capacity with
// live waitlist offers, area, session) for one more approved seat.
func reserveSeatTx(ctx context.Context, tx *sql.Tx, eventID uuid.UUID, sessionID *uuid.UUID, area string) (models.TicketAssignment, error) {
	var e models.Event
	err := tx.QueryRowContext(ctx, `SELECT id, capacity, gate, enable_area_quota, ikhwan_capacity, akhwat_capacity, ikhwan_gate, akhwat_gate
		FROM events WHERE id=$1 FOR UPDATE`, eventID).Scan(&e.ID, &e.Capacity, &e.Gate, &e.EnableAreaQuota, &e.IkhwanCapacity, &e.AkhwatCapacity, &e.IkhwanGate, &e.AkhwatGate)
	if err != nil {
		return models.TicketAssignment{}, translateNotFound("events", err)
	}

	// Count in a separate statement so a lock wait cannot leave a stale MVCC snapshot.
	var registered int
	if err = tx.QueryRowContext(ctx, `SELECT count(*) FROM registrations WHERE event_id=$1 AND approval_status='approved' AND cancelled_at IS NULL`, eventID).Scan(&registered); err != nil {
		return models.TicketAssignment{}, err
	}
	if err = tx.QueryRowContext(ctx, `
		SELECT count(*) FROM waitlist_entries
		WHERE event_id=$1 AND status='offered' AND offer_expires_at > now()`, eventID).Scan(&e.WaitlistOffered); err != nil {
		return models.TicketAssignment{}, err
	}
	if registered+e.WaitlistOffered >= e.Capacity {
		return models.TicketAssignment{}, apperr.New(apperr.KindConflict, "Kuota acara sudah penuh.")
	}
	if e.EnableAreaQuota {
		if err = tx.QueryRowContext(ctx, `SELECT count(*) FROM registrations WHERE event_id=$1 AND area='ikhwan' AND approval_status='approved' AND cancelled_at IS NULL`, eventID).Scan(&e.IkhwanRegistered); err != nil {
			return models.TicketAssignment{}, err
		}
		if err = tx.QueryRowContext(ctx, `SELECT count(*) FROM registrations WHERE event_id=$1 AND area='akhwat' AND approval_status='approved' AND cancelled_at IS NULL`, eventID).Scan(&e.AkhwatRegistered); err != nil {
			return models.TicketAssignment{}, err
		}
	}
	return resolveRegistrationAssignmentTx(ctx, tx, e, sessionID, area, 1, uuid.Nil)
}

func (r *EventRepository) UpdateAttendee(ctx context.Context, eventID, registrationID uuid.UUID, guest models.Registration) (models.Attendee, error) {
	var a models.Attendee
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return a, err
	}
	defer tx.Rollback()

	var id uuid.UUID
	err = tx.QueryRowContext(ctx, `SELECT id FROM registrations WHERE event_id=$1 AND id=$2 FOR UPDATE`, eventID, registrationID).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return a, apperr.New(apperr.KindNotFound, "Peserta tidak ditemukan.")
	}
	if err != nil {
		return a, err
	}

	var duplicate bool
	err = tx.QueryRowContext(ctx, `SELECT EXISTS(
        SELECT 1 FROM registrations WHERE event_id=$1 AND id<>$2 AND lower(trim(email))=$3
    )`, eventID, registrationID, guest.Email).Scan(&duplicate)
	if err != nil {
		return a, err
	}
	if duplicate {
		return a, apperr.New(apperr.KindConflict, "Email sudah terdaftar pada acara ini.")
	}

	_, err = tx.ExecContext(ctx, `UPDATE registrations SET name=$1, email=$2, phone=$3 WHERE event_id=$4 AND id=$5`,
		guest.Name, guest.Email, guest.Phone, eventID, registrationID)
	if err != nil {
		var pg *pgconn.PgError
		if errors.As(err, &pg) && pg.Code == "23505" {
			return a, apperr.New(apperr.KindConflict, "Email sudah terdaftar pada acara ini.")
		}
		return a, err
	}

	a, err = attendeeByID(ctx, tx, eventID, registrationID)
	if err != nil {
		return a, err
	}
	return a, tx.Commit()
}

func (r *EventRepository) RevokeAttendee(ctx context.Context, eventID, registrationID uuid.UUID) (models.Attendee, error) {
	var a models.Attendee
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return a, err
	}
	defer tx.Rollback()

	var ticketID uuid.UUID
	var revokedAt sql.NullTime
	err = tx.QueryRowContext(ctx, `SELECT t.id, t.revoked_at FROM tickets t
        JOIN registrations r ON r.id=t.registration_id
        WHERE r.event_id=$1 AND r.id=$2 FOR UPDATE OF t`, eventID, registrationID).Scan(&ticketID, &revokedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return a, apperr.New(apperr.KindNotFound, "Peserta tidak ditemukan.")
	}
	if err != nil {
		return a, err
	}

	var checkedIn bool
	if err = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM checkins WHERE ticket_id=$1 AND status <> 'undone')`, ticketID).Scan(&checkedIn); err != nil {
		return a, err
	}
	if checkedIn {
		return a, apperr.New(apperr.KindConflict, "Tiket yang sudah digunakan tidak dapat dicabut.")
	}
	if revokedAt.Valid {
		return a, apperr.New(apperr.KindConflict, "Tiket sudah dicabut.")
	}

	if _, err = tx.ExecContext(ctx, `UPDATE tickets SET revoked_at=now(), recovery_hash=NULL, recovery_expires_at=NULL WHERE id=$1`, ticketID); err != nil {
		return a, err
	}

	a, err = attendeeByID(ctx, tx, eventID, registrationID)
	if err != nil {
		return a, err
	}
	return a, tx.Commit()
}

func (r *EventRepository) RotateAttendeeTicket(ctx context.Context, eventID, registrationID uuid.UUID, token, code string) (models.Registration, error) {
	var guest models.Registration
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return guest, err
	}
	defer tx.Rollback()

	var ticketID uuid.UUID
	var revokedAt sql.NullTime
	err = tx.QueryRowContext(ctx, `SELECT t.id, r.name, r.email, r.phone, t.revoked_at
        FROM tickets t JOIN registrations r ON r.id=t.registration_id
        WHERE r.event_id=$1 AND r.id=$2 FOR UPDATE OF t`, eventID, registrationID).Scan(&ticketID, &guest.Name, &guest.Email, &guest.Phone, &revokedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return guest, apperr.New(apperr.KindNotFound, "Peserta tidak ditemukan.")
	}
	if err != nil {
		return guest, err
	}
	if revokedAt.Valid {
		return guest, apperr.New(apperr.KindConflict, "Tiket yang dicabut tidak dapat dikirim ulang.")
	}

	encToken, encCode, err := r.encryptTicketCreds(token, code)
	if err != nil {
		return guest, err
	}
	res, err := tx.ExecContext(ctx, `UPDATE tickets SET token_hash=$2, code_hash=$3, token=$4, code=$5, recovery_hash=NULL, recovery_expires_at=NULL
        WHERE id=$1 AND NOT EXISTS (SELECT 1 FROM checkins WHERE ticket_id=$1 AND status <> 'undone')`, ticketID, digest(token), digest(code), encToken, encCode)
	if err != nil {
		return guest, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return guest, err
	}
	if n == 0 {
		return guest, apperr.New(apperr.KindConflict, "Tiket sudah digunakan.")
	}
	return guest, tx.Commit()
}
