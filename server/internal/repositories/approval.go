package repositories

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"github.com/google/uuid"

	"eventin/internal/lib/apperr"
	"eventin/internal/models"
)

type ApprovalResult struct {
	Attendee   models.Attendee
	Assigned   models.TicketAssignment
	Event      models.Event
	IssuedNew  bool
	GuestEmail string
	GuestName  string
}

// ApproveRegistration validates event, session, and area quotas atomically before
// marking a pending registration as approved and issuing its QR ticket.
func (r *EventRepository) ApproveRegistration(
	ctx context.Context,
	eventID, registrationID, approverID uuid.UUID,
	note, token, code string,
) (ApprovalResult, error) {
	var out ApprovalResult
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return out, err
	}
	defer tx.Rollback()

	var e models.Event
	err = tx.QueryRowContext(ctx, `
		SELECT id, capacity, gate, enable_area_quota, ikhwan_capacity, akhwat_capacity, ikhwan_gate, akhwat_gate
		FROM events WHERE id=$1 FOR UPDATE`, eventID,
	).Scan(&e.ID, &e.Capacity, &e.Gate, &e.EnableAreaQuota, &e.IkhwanCapacity, &e.AkhwatCapacity, &e.IkhwanGate, &e.AkhwatGate)
	if err != nil {
		return out, translateNotFound("events", err)
	}

	var approvalStatus, area, name, email string
	var sessionID *uuid.UUID
	var cancelledAt sql.NullTime
	err = tx.QueryRowContext(ctx, `
		SELECT name, email, session_id, area, approval_status, cancelled_at
		FROM registrations WHERE event_id=$1 AND id=$2 FOR UPDATE`, eventID, registrationID,
	).Scan(&name, &email, &sessionID, &area, &approvalStatus, &cancelledAt)
	if errors.Is(err, sql.ErrNoRows) {
		return out, apperr.New(apperr.KindNotFound, "Peserta tidak ditemukan.")
	}
	if err != nil {
		return out, err
	}
	if cancelledAt.Valid {
		return out, apperr.New(apperr.KindConflict, "Registrasi yang sudah dibatalkan tidak dapat disetujui.")
	}
	if approvalStatus != models.ApprovalStatusPending {
		return out, apperr.New(apperr.KindConflict, "Hanya registrasi berstatus menunggu persetujuan yang dapat disetujui.")
	}

	// Count in separate statements so a lock wait cannot leave a stale MVCC snapshot.
	if err = tx.QueryRowContext(ctx, `
		SELECT count(*) FROM registrations
		WHERE event_id=$1 AND approval_status='approved' AND cancelled_at IS NULL`, eventID).Scan(&e.Registered); err != nil {
		return out, err
	}
	if err = tx.QueryRowContext(ctx, `
		SELECT count(*) FROM waitlist_entries
		WHERE event_id=$1 AND status='offered' AND offer_expires_at > now()`, eventID).Scan(&e.WaitlistOffered); err != nil {
		return out, err
	}
	if e.Registered+e.WaitlistOffered >= e.Capacity {
		return out, apperr.New(apperr.KindConflict, "Kuota acara sudah penuh.")
	}
	if e.EnableAreaQuota {
		if err = tx.QueryRowContext(ctx, `
			SELECT count(*) FROM registrations
			WHERE event_id=$1 AND area='ikhwan' AND approval_status='approved' AND cancelled_at IS NULL`, eventID).Scan(&e.IkhwanRegistered); err != nil {
			return out, err
		}
		if err = tx.QueryRowContext(ctx, `
			SELECT count(*) FROM registrations
			WHERE event_id=$1 AND area='akhwat' AND approval_status='approved' AND cancelled_at IS NULL`, eventID).Scan(&e.AkhwatRegistered); err != nil {
			return out, err
		}
	}

	assigned, err := resolveRegistrationAssignmentTx(ctx, tx, e, sessionID, area, 1, uuid.Nil)
	if err != nil {
		return out, err
	}

	var approverPtr *uuid.UUID
	if approverID != uuid.Nil {
		idCopy := approverID
		approverPtr = &idCopy
	}
	if _, err = tx.ExecContext(ctx, `
		UPDATE registrations
		SET approval_status=$3, approval_note=$4, approved_at=now(), approved_by=$5, gate=$6
		WHERE event_id=$1 AND id=$2`,
		eventID, registrationID, models.ApprovalStatusApproved, strings.TrimSpace(note), approverPtr, assigned.Gate,
	); err != nil {
		return out, err
	}

	var ticketExists bool
	if err = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM tickets WHERE registration_id=$1)`, registrationID).Scan(&ticketExists); err != nil {
		return out, err
	}
	if !ticketExists {
		encToken, encCode, err := r.encryptTicketCreds(token, code)
		if err != nil {
			return out, err
		}
		if _, err = tx.ExecContext(ctx, `INSERT INTO tickets(registration_id, token_hash, code_hash, token, code) VALUES($1, $2, $3, $4, $5)`,
			registrationID, digest(token), digest(code), encToken, encCode); err != nil {
			return out, err
		}
		out.IssuedNew = true
	}

	attendee, err := attendeeByID(ctx, tx, eventID, registrationID)
	if err != nil {
		return out, err
	}
	if err = tx.Commit(); err != nil {
		return out, err
	}
	out.Attendee = attendee
	out.Assigned = assigned
	out.Event = e
	out.GuestName = name
	out.GuestEmail = email
	return out, nil
}

// RejectRegistration marks a pending registration as rejected without issuing a ticket.
func (r *EventRepository) RejectRegistration(
	ctx context.Context,
	eventID, registrationID, approverID uuid.UUID,
	note string,
) (models.Attendee, error) {
	var a models.Attendee
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return a, err
	}
	defer tx.Rollback()

	var approvalStatus string
	err = tx.QueryRowContext(ctx, `
		SELECT approval_status FROM registrations
		WHERE event_id=$1 AND id=$2 FOR UPDATE`, eventID, registrationID,
	).Scan(&approvalStatus)
	if errors.Is(err, sql.ErrNoRows) {
		return a, apperr.New(apperr.KindNotFound, "Peserta tidak ditemukan.")
	}
	if err != nil {
		return a, err
	}
	if approvalStatus != models.ApprovalStatusPending {
		return a, apperr.New(apperr.KindConflict, "Hanya registrasi berstatus menunggu persetujuan yang dapat ditolak.")
	}

	var approverPtr *uuid.UUID
	if approverID != uuid.Nil {
		idCopy := approverID
		approverPtr = &idCopy
	}
	if _, err = tx.ExecContext(ctx, `
		UPDATE registrations
		SET approval_status=$3, approval_note=$4, rejected_at=now(), approved_by=$5
		WHERE event_id=$1 AND id=$2`,
		eventID, registrationID, models.ApprovalStatusRejected, strings.TrimSpace(note), approverPtr,
	); err != nil {
		return a, err
	}

	a, err = attendeeByID(ctx, tx, eventID, registrationID)
	if err != nil {
		return a, err
	}
	return a, tx.Commit()
}
