package repositories

import (
	"context"
	"database/sql"
	"errors"

	"github.com/google/uuid"

	"eventin/internal/lib/apperr"
	"eventin/internal/models"
)

const checkinLinkColumns = `id, event_id, label, gate, expires_at, revoked_at, created_by, created_at`

func scanCheckinLink(row rowScanner) (models.PublicCheckinLink, error) {
	var l models.PublicCheckinLink
	err := row.Scan(&l.ID, &l.EventID, &l.Label, &l.Gate, &l.ExpiresAt, &l.RevokedAt, &l.CreatedBy, &l.CreatedAt)
	return l, err
}

// ListCheckinLinks returns the event's links, newest first, without tokens.
func (r *EventRepository) ListCheckinLinks(ctx context.Context, eventID uuid.UUID) ([]models.PublicCheckinLink, error) {
	rows, err := r.queryContext(ctx, `SELECT `+checkinLinkColumns+` FROM public_checkin_links
		WHERE event_id = $1 ORDER BY created_at DESC, id DESC`, eventID)
	if err != nil {
		return nil, err
	}
	return collectRows(rows, scanCheckinLink)
}

// CreateCheckinLink stores link with only the SHA-256 of token.
func (r *EventRepository) CreateCheckinLink(ctx context.Context, link models.PublicCheckinLink, token string) (models.PublicCheckinLink, error) {
	return scanCheckinLink(r.queryRowContext(ctx, `INSERT INTO public_checkin_links
		(event_id, label, token_hash, gate, expires_at, created_by) VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING `+checkinLinkColumns,
		link.EventID, link.Label, digest(token), link.Gate, link.ExpiresAt, link.CreatedBy))
}

// RevokeCheckinLink ends a link of the event at once; a link that is
// missing, of another event or already revoked is not found.
func (r *EventRepository) RevokeCheckinLink(ctx context.Context, eventID, linkID uuid.UUID) error {
	res, err := r.execContext(ctx, `UPDATE public_checkin_links SET revoked_at = now()
		WHERE id = $1 AND event_id = $2 AND revoked_at IS NULL`, linkID, eventID)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return apperr.New(apperr.KindNotFound, "Tautan check-in tidak ditemukan.")
	}
	return nil
}

// ActiveCheckinLink resolves a raw token to a link that is neither expired
// nor revoked; every other case is the same not-found answer.
func (r *EventRepository) ActiveCheckinLink(ctx context.Context, token string) (models.ActiveCheckinLink, error) {
	var l models.ActiveCheckinLink
	err := r.queryRowContext(ctx, `SELECT event_id, gate, created_by FROM public_checkin_links
		WHERE token_hash = $1 AND revoked_at IS NULL AND expires_at > now()`, digest(token)).
		Scan(&l.EventID, &l.Gate, &l.CreatedBy)
	if errors.Is(err, sql.ErrNoRows) {
		return l, apperr.New(apperr.KindNotFound, "Tautan check-in tidak valid atau sudah kedaluwarsa.")
	}
	return l, err
}
