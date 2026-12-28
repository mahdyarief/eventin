package repositories

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"

	"eventin/internal/lib/apperr"
	"eventin/internal/models"
)

// Audit actions for ticket holder changes, written to access_audit_logs.
const (
	auditTicketTransfer      = "ticket.transfer"
	auditTicketRestore       = "ticket.restore"
	auditTargetRegistration  = "registration"
	errTicketNotFoundMessage = "Peserta tidak ditemukan."
)

// TicketTransfer moves one registration's ticket to a new holder. OwnerEmail,
// when set, limits the transfer to a ticket the signed-in member owns.
type TicketTransfer struct {
	EventID, RegistrationID uuid.UUID
	OwnerEmail              string
	Holder                  models.Registration
	Token, Code             string
	Meta                    AuditMeta
}

// ticketState is the locked row a transfer or restore decides on.
type ticketState struct {
	ticketID       uuid.UUID
	email          string
	sessionID      *uuid.UUID
	area           string
	approvalStatus string
	eventStatus    string
	startsAt       time.Time
	revoked        bool
	cancelled      bool
	checkedIn      bool
}

// eventChangeBlocker refuses holder changes for an event that is no longer
// upcoming; restore also accepts a closed event (registration closed only).
func eventChangeBlocker(s ticketState, allowClosed bool, now time.Time) error {
	open := s.eventStatus == "published" || (allowClosed && s.eventStatus == "closed")
	if !open {
		return apperr.New(apperr.KindConflict, "Acara sudah ditutup.")
	}
	if !s.startsAt.After(now) {
		return apperr.New(apperr.KindConflict, "Acara sudah berlangsung atau lewat.")
	}
	return nil
}

func transferBlocker(s ticketState, now time.Time) error {
	if s.approvalStatus != models.ApprovalStatusApproved {
		return apperr.New(apperr.KindConflict, "Pendaftaran belum disetujui.")
	}
	if s.checkedIn {
		return apperr.New(apperr.KindConflict, "Tiket yang sudah digunakan tidak dapat dialihkan.")
	}
	if s.revoked || s.cancelled {
		return apperr.New(apperr.KindConflict, "Tiket yang dicabut atau dibatalkan tidak dapat dialihkan.")
	}
	return eventChangeBlocker(s, false, now)
}

func restoreBlocker(s ticketState, now time.Time) error {
	if s.approvalStatus != models.ApprovalStatusApproved {
		return apperr.New(apperr.KindConflict, "Pendaftaran belum disetujui.")
	}
	if !s.revoked && !s.cancelled {
		return apperr.New(apperr.KindConflict, "Tiket masih aktif.")
	}
	return eventChangeBlocker(s, true, now)
}

// lockTicketTx locks the registration and its ticket (registration first, as
// check-in does) and reads the state the caller decides on.
func lockTicketTx(ctx context.Context, tx *sql.Tx, eventID, registrationID uuid.UUID) (ticketState, error) {
	var s ticketState
	err := tx.QueryRowContext(ctx, `
		SELECT t.id, r.email, r.session_id, r.area, r.approval_status, e.status, e.starts_at,
		       t.revoked_at IS NOT NULL, r.cancelled_at IS NOT NULL,
		       EXISTS(SELECT 1 FROM checkins c WHERE c.ticket_id = t.id AND c.status <> 'undone')
		FROM registrations r
		JOIN tickets t ON t.registration_id = r.id
		JOIN events e ON e.id = r.event_id
		WHERE r.event_id = $1 AND r.id = $2
		FOR UPDATE OF r, t`, eventID, registrationID).
		Scan(&s.ticketID, &s.email, &s.sessionID, &s.area, &s.approvalStatus, &s.eventStatus, &s.startsAt,
			&s.revoked, &s.cancelled, &s.checkedIn)
	if errors.Is(err, sql.ErrNoRows) {
		return s, apperr.New(apperr.KindNotFound, errTicketNotFoundMessage)
	}
	return s, err
}

// rotateTicketCredsTx swaps the ticket's token and code, so the old QR stops
// scanning the moment the transaction commits.
func (r *EventRepository) rotateTicketCredsTx(ctx context.Context, tx *sql.Tx, ticketID uuid.UUID, token, code string) error {
	encToken, encCode, err := r.encryptTicketCreds(token, code)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `UPDATE tickets SET token_hash=$2, code_hash=$3, token=$4, code=$5,
		revoked_at=NULL, recovery_hash=NULL, recovery_expires_at=NULL WHERE id=$1`,
		ticketID, digest(token), digest(code), encToken, encCode)
	return err
}

// MemberRegistrationID finds the member's own ticket in the event; without
// registrationID the member must hold exactly one.
func (r *EventRepository) MemberRegistrationID(ctx context.Context, eventID uuid.UUID, email string, registrationID uuid.UUID) (uuid.UUID, error) {
	rows, err := r.queryContext(ctx, `SELECT id FROM registrations
		WHERE event_id = $1 AND lower(trim(email)) = $2 AND ($3::uuid IS NULL OR id = $3)
		ORDER BY id LIMIT 2`, eventID, email, uuid.NullUUID{UUID: registrationID, Valid: registrationID != uuid.Nil})
	if err != nil {
		return uuid.Nil, err
	}
	ids, err := collectRows(rows, func(s rowScanner) (uuid.UUID, error) {
		var id uuid.UUID
		return id, s.Scan(&id)
	})
	if err != nil {
		return uuid.Nil, err
	}
	if len(ids) == 0 {
		return uuid.Nil, apperr.New(apperr.KindNotFound, "Tiket tidak ditemukan.")
	}
	if err = validateMemberReplaceCount(len(ids), registrationID); err != nil {
		return uuid.Nil, err
	}
	return ids[0], nil
}

// TransferTicket hands the ticket to a new holder: it replaces the holder's
// contact, drops the previous holder's form answers and rotates the QR.
func (r *EventRepository) TransferTicket(ctx context.Context, in TicketTransfer) (models.Registration, error) {
	holder := in.Holder
	err := r.inTx(ctx, func(tx *sql.Tx) error {
		s, err := lockTicketTx(ctx, tx, in.EventID, in.RegistrationID)
		if err != nil {
			return err
		}
		if in.OwnerEmail != "" && strings.ToLower(strings.TrimSpace(s.email)) != in.OwnerEmail {
			return apperr.New(apperr.KindNotFound, errTicketNotFoundMessage)
		}
		if err = transferBlocker(s, time.Now()); err != nil {
			return err
		}
		var duplicate bool
		if err = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM registrations
			WHERE event_id=$1 AND id<>$2 AND lower(trim(email))=$3)`, in.EventID, in.RegistrationID, holder.Email).Scan(&duplicate); err != nil {
			return err
		}
		if duplicate {
			return apperr.New(apperr.KindConflict, "Email sudah terdaftar pada acara ini.")
		}
		if _, err = tx.ExecContext(ctx, `UPDATE registrations SET name=$2, email=$3, phone=$4, answers='{}' WHERE id=$1`,
			in.RegistrationID, holder.Name, holder.Email, holder.Phone); err != nil {
			return err
		}
		if err = r.rotateTicketCredsTx(ctx, tx, s.ticketID, in.Token, in.Code); err != nil {
			return err
		}
		// No holder PII in the log: the registration row is the record of who holds it.
		return insertAudit(ctx, tx, in.Meta, auditTicketTransfer, auditTargetRegistration, in.RegistrationID,
			nil, map[string]any{"event_id": in.EventID, "by_owner": in.OwnerEmail != ""})
	})
	return holder, err
}

// RestoreTicket reactivates a revoked or cancelled ticket under a new QR,
// refusing with 409 when the event, area or session has no seat left.
func (r *EventRepository) RestoreTicket(ctx context.Context, meta AuditMeta, eventID, registrationID uuid.UUID, token, code string) (models.Registration, error) {
	var guest models.Registration
	err := r.inTx(ctx, func(tx *sql.Tx) error {
		// Lock the event before the registration, the order AddAttendee uses.
		if _, err := tx.ExecContext(ctx, `SELECT 1 FROM events WHERE id=$1 FOR UPDATE`, eventID); err != nil {
			return err
		}
		s, err := lockTicketTx(ctx, tx, eventID, registrationID)
		if err != nil {
			return err
		}
		if err = restoreBlocker(s, time.Now()); err != nil {
			return err
		}
		// Release the seat inside this transaction, then claim it back through
		// the same quota checks a new attendee passes.
		if _, err = tx.ExecContext(ctx, `UPDATE registrations SET cancelled_at=now() WHERE id=$1`, registrationID); err != nil {
			return err
		}
		assigned, err := reserveSeatTx(ctx, tx, eventID, s.sessionID, s.area)
		if err != nil {
			return err
		}
		if err = tx.QueryRowContext(ctx, `UPDATE registrations
			SET cancelled_at=NULL, rsvp_status=$2, rsvp_updated_at=now(), session_id=$3, area=$4, gate=$5
			WHERE id=$1 RETURNING name, email, phone`,
			registrationID, models.RSVPStatusPending, assigned.SessionID, assigned.Area, assigned.Gate).
			Scan(&guest.Name, &guest.Email, &guest.Phone); err != nil {
			return err
		}
		if err = r.rotateTicketCredsTx(ctx, tx, s.ticketID, token, code); err != nil {
			return err
		}
		return insertAudit(ctx, tx, meta, auditTicketRestore, auditTargetRegistration, registrationID,
			map[string]any{"revoked": s.revoked, "cancelled": s.cancelled}, map[string]any{"event_id": eventID})
	})
	return guest, err
}
