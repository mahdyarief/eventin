package repositories

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"

	"eventin/internal/lib/apperr"
	"eventin/internal/models"
)

func normalizeInviteCode(raw string) string {
	return strings.ToUpper(strings.TrimSpace(raw))
}

func decorateInvite(inv *models.EventInvite, now time.Time) {
	rem := inv.MaxUses - inv.UsedCount
	if rem < 0 {
		rem = 0
	}
	inv.RemainingUses = rem
	expired := inv.ExpiresAt != nil && !inv.ExpiresAt.After(now)
	inv.Active = inv.RevokedAt == nil && !expired && rem > 0
}

func checkInviteUsable(inv models.EventInvite, requested int, now time.Time) error {
	if inv.RevokedAt != nil {
		return apperr.New(apperr.KindForbidden, "Undangan ini sudah dicabut.")
	}
	if inv.ExpiresAt != nil && !inv.ExpiresAt.After(now) {
		return apperr.New(apperr.KindForbidden, "Undangan ini sudah kedaluwarsa.")
	}
	remaining := inv.MaxUses - inv.UsedCount
	if remaining <= 0 {
		return apperr.New(apperr.KindConflict, "Kuota penggunaan undangan sudah habis.")
	}
	if requested > remaining {
		return apperr.New(apperr.KindConflict, "Sisa kuota undangan hanya %d peserta.", remaining)
	}
	return nil
}

func scanInvite(row rowScanner, now time.Time) (models.EventInvite, error) {
	var inv models.EventInvite
	err := row.Scan(
		&inv.ID, &inv.EventID, &inv.Label, &inv.Code,
		&inv.MaxUses, &inv.UsedCount, &inv.ExpiresAt, &inv.RevokedAt, &inv.CreatedAt,
	)
	if err != nil {
		return inv, err
	}
	decorateInvite(&inv, now)
	return inv, nil
}

const inviteSelect = `
	SELECT id, event_id, label, code, max_uses, used_count, expires_at, revoked_at, created_at
	FROM event_invites`

func (r *EventRepository) CreateInvite(
	ctx context.Context,
	eventID, createdBy uuid.UUID,
	req models.InviteCreateRequest,
	tokenHash []byte,
) (models.EventInvite, error) {
	code := normalizeInviteCode(req.Code)
	var createdByPtr *uuid.UUID
	if createdBy != uuid.Nil {
		idCopy := createdBy
		createdByPtr = &idCopy
	}
	var inv models.EventInvite
	err := r.queryRowContext(ctx, `
		INSERT INTO event_invites(event_id, label, code, token_hash, max_uses, expires_at, created_by)
		VALUES($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, event_id, label, code, max_uses, used_count, expires_at, revoked_at, created_at`,
		eventID, strings.TrimSpace(req.Label), code, tokenHash, req.MaxUses, req.ExpiresAt, createdByPtr,
	).Scan(&inv.ID, &inv.EventID, &inv.Label, &inv.Code, &inv.MaxUses, &inv.UsedCount, &inv.ExpiresAt, &inv.RevokedAt, &inv.CreatedAt)
	if err != nil {
		var pg *pgconn.PgError
		if errors.As(err, &pg) && pg.Code == "23505" {
			return inv, apperr.New(apperr.KindConflict, "Kode undangan sudah digunakan pada acara ini.")
		}
		return inv, err
	}
	decorateInvite(&inv, time.Now())
	return inv, nil
}

func (r *EventRepository) ListInvites(ctx context.Context, eventID uuid.UUID) ([]models.EventInvite, error) {
	rows, err := r.queryContext(ctx, inviteSelect+` WHERE event_id=$1 ORDER BY created_at DESC, id DESC`, eventID)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	return collectRows(rows, func(row rowScanner) (models.EventInvite, error) {
		return scanInvite(row, now)
	})
}

func (r *EventRepository) RevokeInvite(ctx context.Context, eventID, inviteID uuid.UUID) (models.EventInvite, error) {
	var inv models.EventInvite
	err := r.queryRowContext(ctx, `
		UPDATE event_invites
		SET revoked_at = COALESCE(revoked_at, now())
		WHERE event_id=$1 AND id=$2
		RETURNING id, event_id, label, code, max_uses, used_count, expires_at, revoked_at, created_at`,
		eventID, inviteID,
	).Scan(&inv.ID, &inv.EventID, &inv.Label, &inv.Code, &inv.MaxUses, &inv.UsedCount, &inv.ExpiresAt, &inv.RevokedAt, &inv.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return inv, apperr.New(apperr.KindNotFound, "Undangan tidak ditemukan.")
	}
	if err != nil {
		return inv, err
	}
	decorateInvite(&inv, time.Now())
	return inv, nil
}

func (r *EventRepository) PreviewInvite(ctx context.Context, slug, rawCode, rawToken string) (models.InvitePreview, error) {
	var out models.InvitePreview
	var eventID uuid.UUID
	err := r.queryRowContext(ctx, `SELECT id FROM events WHERE slug=$1 AND status IN ('published','closed','cancelled')`, slug).Scan(&eventID)
	if err != nil {
		return out, translateNotFound("events", err)
	}
	token := strings.TrimSpace(rawToken)
	code := normalizeInviteCode(rawCode)
	if token == "" && code == "" {
		return out, apperr.New(apperr.KindBadRequest, "Masukkan kode atau tautan undangan.")
	}

	var inv models.EventInvite
	if token != "" {
		inv, err = scanInvite(r.queryRowContext(ctx, inviteSelect+` WHERE event_id=$1 AND token_hash=$2`, eventID, digest(token)), time.Now())
	} else {
		inv, err = scanInvite(r.queryRowContext(ctx, inviteSelect+` WHERE event_id=$1 AND upper(trim(code))=$2`, eventID, code), time.Now())
	}
	if errors.Is(err, sql.ErrNoRows) {
		return out, apperr.New(apperr.KindNotFound, "Kode atau tautan undangan tidak valid.")
	}
	if err != nil {
		return out, err
	}
	if err = checkInviteUsable(inv, 1, time.Now()); err != nil {
		return out, err
	}
	return models.InvitePreview{
		Valid:         true,
		Label:         inv.Label,
		Code:          inv.Code,
		RemainingUses: inv.RemainingUses,
		ExpiresAt:     inv.ExpiresAt,
	}, nil
}

// consumeInviteTx locks and validates the invite row inside the caller's transaction,
// incrementing used_count atomically when a private event requires an invite or when
// the registrant supplies a code/token.
func consumeInviteTx(
	ctx context.Context,
	tx *sql.Tx,
	eventID uuid.UUID,
	isPrivate bool,
	rawCode, rawToken string,
	requested int,
) (*uuid.UUID, error) {
	token := strings.TrimSpace(rawToken)
	code := normalizeInviteCode(rawCode)
	if token == "" && code == "" {
		if isPrivate {
			return nil, apperr.New(apperr.KindForbidden, "Acara ini bersifat privat. Masukkan kode atau tautan undangan yang valid.")
		}
		return nil, nil
	}

	var inv models.EventInvite
	var err error
	if token != "" {
		inv, err = scanInvite(tx.QueryRowContext(ctx, inviteSelect+` WHERE event_id=$1 AND token_hash=$2 FOR UPDATE`, eventID, digest(token)), time.Now())
	} else {
		inv, err = scanInvite(tx.QueryRowContext(ctx, inviteSelect+` WHERE event_id=$1 AND upper(trim(code))=$2 FOR UPDATE`, eventID, code), time.Now())
	}
	if errors.Is(err, sql.ErrNoRows) {
		return nil, apperr.New(apperr.KindForbidden, "Kode atau tautan undangan tidak valid.")
	}
	if err != nil {
		return nil, err
	}
	if err = checkInviteUsable(inv, requested, time.Now()); err != nil {
		return nil, err
	}
	if _, err = tx.ExecContext(ctx, `UPDATE event_invites SET used_count = used_count + $2 WHERE id=$1`, inv.ID, requested); err != nil {
		return nil, err
	}
	idCopy := inv.ID
	return &idCopy, nil
}
