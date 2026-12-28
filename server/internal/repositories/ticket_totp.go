package repositories

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"eventin/internal/lib/apperr"
	"eventin/internal/lib/ticketcrypto"
	"eventin/internal/lib/totp"
)

// SetEventTOTP turns the rolling QR on or off for an event.
func (r *EventRepository) SetEventTOTP(ctx context.Context, eventID uuid.UUID, enabled bool) error {
	_, err := r.execContext(ctx, `UPDATE events SET totp_enabled = $2 WHERE id = $1`, eventID, enabled)
	return err
}

// MemberTicketTOTP returns the raw token and TOTP secret of the member's
// live ticket for the event, creating the secret on first use. registrationID
// picks one ticket when the email holds several.
func (r *EventRepository) MemberTicketTOTP(ctx context.Context, slug, email string, registrationID uuid.UUID) (string, string, error) {
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return "", "", err
	}
	defer tx.Rollback()
	var regFilter *uuid.UUID
	if registrationID != uuid.Nil {
		regFilter = &registrationID
	}
	rows, err := tx.QueryContext(ctx, `SELECT t.id, t.token, coalesce(t.totp_secret_enc, ''), e.totp_enabled
		FROM tickets t JOIN registrations r ON r.id = t.registration_id JOIN events e ON e.id = r.event_id
		WHERE e.slug = $1 AND e.status IN ('published','closed') AND t.revoked_at IS NULL AND r.cancelled_at IS NULL
		  AND lower(trim(r.email)) = $2 AND ($3::uuid IS NULL OR r.id = $3)
		ORDER BY r.created_at, r.id LIMIT 2 FOR UPDATE OF t`, slug, email, regFilter)
	if err != nil {
		return "", "", err
	}
	type ticketRow struct {
		id               uuid.UUID
		tokenEnc, secEnc string
		enabled          bool
	}
	found, err := collectRows(rows, func(row rowScanner) (ticketRow, error) {
		var t ticketRow
		return t, row.Scan(&t.id, &t.tokenEnc, &t.secEnc, &t.enabled)
	})
	if err != nil {
		return "", "", err
	}
	if len(found) == 0 {
		return "", "", apperr.New(apperr.KindNotFound, "Tiket tidak ditemukan.")
	}
	if err = validateMemberReplaceCount(len(found), registrationID); err != nil {
		return "", "", err
	}
	t := found[0]
	if !t.enabled {
		return "", "", apperr.New(apperr.KindNotFound, "QR bergulir tidak aktif untuk acara ini.")
	}
	token, err := r.decryptTicketField(t.tokenEnc)
	if err != nil || token == "" {
		return "", "", fmt.Errorf("ticket %s has no usable token: %w", t.id, err)
	}
	if t.secEnc != "" {
		secret, err := r.decryptTicketField(t.secEnc)
		return token, secret, err
	}
	secret, err := r.storeTOTPSecretTx(ctx, tx, t.id)
	if err != nil {
		return "", "", err
	}
	return token, secret, tx.Commit()
}

func (r *EventRepository) storeTOTPSecretTx(ctx context.Context, tx *sql.Tx, ticketID uuid.UUID) (string, error) {
	if r.ticketCipher == nil {
		return "", ticketcrypto.ErrMissingKey
	}
	secret, err := totp.NewSecret()
	if err != nil {
		return "", err
	}
	enc, err := r.ticketCipher.Encrypt(secret)
	if err != nil {
		return "", fmt.Errorf("encrypt totp secret: %w", err)
	}
	_, err = tx.ExecContext(ctx, `UPDATE tickets SET totp_secret_enc = $2 WHERE id = $1`, ticketID, enc)
	return secret, err
}

// TicketTOTPSecret looks up the TOTP state of the ticket holding token in
// the event. found is false when the token is not this event's ticket; an
// empty secret means the attendee never opened the rolling QR.
func (r *EventRepository) TicketTOTPSecret(ctx context.Context, eventID uuid.UUID, token string) (enabled bool, secret string, found bool, err error) {
	var enc string
	err = r.queryRowContext(ctx, `SELECT e.totp_enabled, coalesce(t.totp_secret_enc, '')
		FROM tickets t JOIN registrations r ON r.id = t.registration_id JOIN events e ON e.id = r.event_id
		WHERE t.token_hash = $1 AND r.event_id = $2`, digest(token), eventID).Scan(&enabled, &enc)
	if errors.Is(err, sql.ErrNoRows) {
		return false, "", false, nil
	}
	if err != nil {
		return false, "", false, err
	}
	secret, err = r.decryptTicketField(enc)
	return enabled, secret, true, err
}
