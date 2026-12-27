package repositories

import (
	"context"

	"github.com/google/uuid"

	"eventin/internal/models"
)

func (r *EventRepository) ListWaitlist(ctx context.Context, eventID uuid.UUID) ([]models.WaitlistEntry, error) {
	rows, err := r.queryContext(ctx, `
		SELECT w.id, w.event_id, w.session_id, coalesce(s.title, ''), w.area, w.name, w.email, w.phone,
		       w.status, w.offered_at, w.offer_expires_at, w.claimed_at, w.registration_id,
		       CASE WHEN w.status = 'waiting'
		            THEN row_number() OVER (PARTITION BY (w.status = 'waiting') ORDER BY w.created_at ASC, w.id ASC)
		            ELSE 0 END,
		       w.created_at, w.updated_at
		FROM waitlist_entries w
		LEFT JOIN event_sessions s ON s.id = w.session_id
		WHERE w.event_id = $1
		ORDER BY
		  CASE w.status
		    WHEN 'offered' THEN 1
		    WHEN 'waiting' THEN 2
		    WHEN 'claimed' THEN 3
		    WHEN 'expired' THEN 4
		    ELSE 5
		  END,
		  w.created_at ASC, w.id ASC`, eventID)
	if err != nil {
		return nil, err
	}
	return collectRows(rows, func(row rowScanner) (models.WaitlistEntry, error) {
		var item models.WaitlistEntry
		err := row.Scan(
			&item.ID, &item.EventID, &item.SessionID, &item.SessionTitle, &item.Area,
			&item.Name, &item.Email, &item.Phone, &item.Status,
			&item.OfferedAt, &item.OfferExpiresAt, &item.ClaimedAt, &item.RegistrationID,
			&item.Position, &item.CreatedAt, &item.UpdatedAt,
		)
		return item, err
	})
}

func (r *EventRepository) AdvanceWaitlist(ctx context.Context, eventID uuid.UUID) (int, []models.WaitlistOfferDispatch, error) {
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return 0, nil, err
	}
	defer tx.Rollback()

	var exists uuid.UUID
	if err = tx.QueryRowContext(ctx, `SELECT id FROM events WHERE id=$1 FOR UPDATE`, eventID).Scan(&exists); err != nil {
		return 0, nil, translateNotFound("events", err)
	}

	expiredCount, err := expireWaitlistOffersTx(ctx, tx, eventID)
	if err != nil {
		return 0, nil, err
	}

	var offered []models.WaitlistOfferDispatch
	for i := 0; i < 100; i++ {
		next, err := offerNextWaitlistTx(ctx, tx, eventID)
		if err != nil {
			return 0, nil, err
		}
		if next == nil {
			break
		}
		offered = append(offered, *next)
	}

	if err = tx.Commit(); err != nil {
		return 0, nil, err
	}
	return expiredCount, offered, nil
}
