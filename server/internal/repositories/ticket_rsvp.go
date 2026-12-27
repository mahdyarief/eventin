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

func normalizeRSVPStatus(raw string) (string, error) {
	status := strings.ToLower(strings.TrimSpace(raw))
	switch status {
	case models.RSVPStatusAttending, models.RSVPStatusNotAttending:
		return status, nil
	default:
		return "", apperr.New(apperr.KindBadRequest, "Pilihan RSVP harus hadir atau tidak hadir.")
	}
}

func validateRSVPUpdateState(checkedIn, alreadyRevoked, alreadyCancelled bool) error {
	if checkedIn {
		return apperr.New(apperr.KindConflict, "Tiket yang sudah check-in tidak dapat mengubah RSVP.")
	}
	if alreadyCancelled {
		return apperr.New(apperr.KindConflict, "Tiket sudah dibatalkan.")
	}
	if alreadyRevoked {
		return apperr.New(apperr.KindConflict, "Tiket tidak lagi aktif.")
	}
	return nil
}

func validateSelfCancelState(checkedIn, alreadyRevoked, alreadyCancelled bool) error {
	if checkedIn {
		return apperr.New(apperr.KindConflict, "Tiket yang sudah check-in tidak dapat dibatalkan mandiri.")
	}
	if alreadyCancelled {
		return apperr.New(apperr.KindConflict, "Tiket sudah dibatalkan.")
	}
	if alreadyRevoked {
		return apperr.New(apperr.KindConflict, "Tiket sudah dicabut dan tidak dapat dibatalkan.")
	}
	return nil
}

type lockedTicketState struct {
	ticketID       uuid.UUID
	registrationID uuid.UUID
	name           string
	sessionTitle   string
	area           string
	gate           string
	revokedAt      sql.NullTime
	cancelledAt    sql.NullTime
	checkedIn      bool
}

const lockTicketByTokenQuery = `
		SELECT t.id, r.id, r.name, coalesce(s.title, ''), r.area, COALESCE(NULLIF(r.gate, ''), e.gate),
		       t.revoked_at, r.cancelled_at,
		       EXISTS (SELECT 1 FROM checkins c WHERE c.ticket_id = t.id AND c.status <> 'undone')
		FROM tickets t
		JOIN registrations r ON r.id = t.registration_id
		JOIN events e ON e.id = r.event_id
		LEFT JOIN event_sessions s ON s.id = r.session_id
		WHERE e.slug = $1
		  AND e.status IN ('published', 'closed')
		  AND t.token_hash = $2
		FOR UPDATE OF t, r`

func lockTicketByTokenTx(ctx context.Context, tx *sql.Tx, slug, token string) (lockedTicketState, error) {
	var state lockedTicketState
	err := tx.QueryRowContext(ctx, lockTicketByTokenQuery,
		slug, digest(token),
	).Scan(
		&state.ticketID,
		&state.registrationID,
		&state.name,
		&state.sessionTitle,
		&state.area,
		&state.gate,
		&state.revokedAt,
		&state.cancelledAt,
		&state.checkedIn,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return state, apperr.New(apperr.KindNotFound, "Tiket tidak valid untuk acara ini.")
	}
	return state, err
}

func (r *EventRepository) UpdateTicketRSVP(ctx context.Context, slug, token, rawStatus string) (models.TicketRSVPState, error) {
	var out models.TicketRSVPState
	status, err := normalizeRSVPStatus(rawStatus)
	if err != nil {
		return out, err
	}

	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return out, err
	}
	defer tx.Rollback()

	locked, err := lockTicketByTokenTx(ctx, tx, slug, token)
	if err != nil {
		return out, err
	}
	if err = validateRSVPUpdateState(locked.checkedIn, locked.revokedAt.Valid, locked.cancelledAt.Valid); err != nil {
		return out, err
	}

	out = models.TicketRSVPState{
		Name:         locked.name,
		SessionTitle: locked.sessionTitle,
		Area:         locked.area,
		Gate:         locked.gate,
	}
	err = tx.QueryRowContext(ctx, `
		UPDATE registrations
		SET rsvp_status = $2, rsvp_updated_at = now()
		WHERE id = $1
		RETURNING rsvp_status, rsvp_updated_at, cancelled_at`,
		locked.registrationID, status,
	).Scan(&out.RSVPStatus, &out.RSVPUpdatedAt, &out.CancelledAt)
	if err != nil {
		return out, err
	}
	return out, tx.Commit()
}

// CancelTicketByToken cancels exactly one attendee ticket identified by its token.
// Sibling tickets in a family registration are untouched, active event/session/area
// quota counts automatically release 1 seat once cancelled_at is set, and the next
// eligible FIFO waitlist entry (if any) is offered that seat atomically.
func (r *EventRepository) CancelTicketByToken(ctx context.Context, slug, token string) (models.TicketRSVPState, *models.WaitlistOfferDispatch, error) {
	var out models.TicketRSVPState
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return out, nil, err
	}
	defer tx.Rollback()

	// Lock the event row first to match Register/Claim/Advance lock ordering and prevent deadlocks.
	var eventID uuid.UUID
	err = tx.QueryRowContext(ctx, `SELECT id FROM events WHERE slug=$1 FOR UPDATE`, slug).Scan(&eventID)
	if err != nil {
		return out, nil, translateNotFound("events", err)
	}

	locked, err := lockTicketByTokenTx(ctx, tx, slug, token)
	if err != nil {
		return out, nil, err
	}
	if err = validateSelfCancelState(locked.checkedIn, locked.revokedAt.Valid, locked.cancelledAt.Valid); err != nil {
		return out, nil, err
	}

	if _, err = tx.ExecContext(ctx, `
		UPDATE tickets
		SET revoked_at = now(), recovery_hash = NULL, recovery_expires_at = NULL
		WHERE id = $1`, locked.ticketID,
	); err != nil {
		return out, nil, err
	}

	out = models.TicketRSVPState{
		Name:         locked.name,
		SessionTitle: locked.sessionTitle,
		Area:         locked.area,
		Gate:         locked.gate,
	}
	err = tx.QueryRowContext(ctx, `
		UPDATE registrations
		SET rsvp_status = $2, rsvp_updated_at = now(), cancelled_at = now()
		WHERE id = $1
		RETURNING rsvp_status, rsvp_updated_at, cancelled_at`,
		locked.registrationID, models.RSVPStatusNotAttending,
	).Scan(&out.RSVPStatus, &out.RSVPUpdatedAt, &out.CancelledAt)
	if err != nil {
		return out, nil, err
	}

	if _, err = expireWaitlistOffersTx(ctx, tx, eventID); err != nil {
		return out, nil, err
	}
	offer, err := offerNextWaitlistTx(ctx, tx, eventID)
	if err != nil {
		return out, nil, err
	}
	return out, offer, tx.Commit()
}
