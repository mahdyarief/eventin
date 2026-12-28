package repositories

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"eventin/internal/lib/apperr"
	"eventin/internal/models"
)

func ensureEventIsSeriesTx(ctx context.Context, tx *sql.Tx, eventID uuid.UUID) error {
	var isSeries bool
	if err := tx.QueryRowContext(ctx, `SELECT is_series FROM events WHERE id = $1`, eventID).Scan(&isSeries); err != nil {
		return translateNotFound("acara", err)
	}
	if !isSeries {
		return apperr.New(apperr.KindBadRequest, "Hanya acara kajian berseri yang dapat ditambahkan ke seri.")
	}
	return nil
}

// FindExistingSlugs returns the subset of slugs that already exist in events.
func (r *EventSeriesRepository) FindExistingSlugs(ctx context.Context, slugs []string) (map[string]bool, error) {
	found := make(map[string]bool)
	if len(slugs) == 0 {
		return found, nil
	}
	placeholders := make([]string, len(slugs))
	args := make([]any, len(slugs))
	for i, s := range slugs {
		placeholders[i] = fmt.Sprintf("$%d", i+1)
		args[i] = s
	}
	query := fmt.Sprintf(`SELECT slug FROM events WHERE slug IN (%s)`, strings.Join(placeholders, ", "))
	rows, err := r.queryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			return nil, err
		}
		found[s] = true
	}
	return found, rows.Err()
}

// CreateSeriesRecurrences inserts draft recurring events and appends them to event_series_items
// inside a single locked transaction. Any slug conflict rolls back the entire batch.
func (r *EventSeriesRepository) CreateSeriesRecurrences(
	ctx context.Context,
	seriesID, creator uuid.UUID,
	clones []models.Event,
	expectedUpdatedAt *time.Time,
) ([]uuid.UUID, []models.EventSeriesItem, error) {
	if len(clones) == 0 {
		return nil, nil, apperr.New(apperr.KindBadRequest, "Tidak ada jadwal acara yang dibuat.")
	}
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, nil, err
	}
	defer tx.Rollback()

	if _, err := lockSeriesForUpdate(ctx, tx, seriesID, expectedUpdatedAt); err != nil {
		return nil, nil, err
	}

	var maxPos int
	if err := tx.QueryRowContext(ctx,
		`SELECT COALESCE(MAX(position), 0) FROM event_series_items WHERE series_id = $1`,
		seriesID,
	).Scan(&maxPos); err != nil {
		return nil, nil, err
	}

	ids := make([]uuid.UUID, 0, len(clones))
	for idx, e := range clones {
		e.IsSeries = true
		id, err := insertDraftClone(ctx, tx, e, e.Slug)
		if err != nil {
			return nil, nil, err
		}
		if len(e.Sessions) > 0 {
			if _, err := insertEventSessionsTx(ctx, tx, id, e.Sessions); err != nil {
				return nil, nil, err
			}
		}
		if len(e.FormFields) > 0 {
			if _, err := insertFormFieldsTx(ctx, tx, id, e.FormFields); err != nil {
				return nil, nil, err
			}
		}
		if err := grantCloneManager(ctx, tx, id, creator); err != nil {
			return nil, nil, err
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO event_series_items (series_id, event_id, position)
			VALUES ($1, $2, $3)`,
			seriesID, id, maxPos+idx+1,
		); err != nil {
			return nil, nil, err
		}
		ids = append(ids, id)
	}

	if _, err := tx.ExecContext(ctx, `UPDATE event_series SET updated_at = now() WHERE id = $1`, seriesID); err != nil {
		return nil, nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, nil, err
	}
	items, err := r.ListEvents(ctx, seriesID)
	if err != nil {
		return nil, nil, err
	}
	return ids, items, nil
}
