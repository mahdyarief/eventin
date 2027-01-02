package repositories

import (
	"context"
	"database/sql"

	"eventin/internal/lib/storefront"
	"eventin/internal/models"
)

// ListRevisions returns storefront revision history newest first, using
// revision number as the keyset cursor. nextBefore is nil on the last page.
func (r *StorefrontRepository) ListRevisions(ctx context.Context, limit int, before *int) ([]models.StorefrontRevision, *int, error) {
	query := `
		SELECT r.number, r.schema_version, r.config, r.note, r.restored_from,
		       u.name, ak.name, r.created_at, r.published_at,
		       s.live_number, s.draft_number
		FROM storefront_revisions r
		CROSS JOIN storefront_state s
		LEFT JOIN users u ON u.id = r.created_by
		LEFT JOIN api_keys ak ON ak.id = r.api_key_id
		WHERE s.singleton = true`

	args := []any{}
	if before != nil {
		query += ` AND r.number < $1`
		args = append(args, *before)
		query += ` ORDER BY r.number DESC LIMIT $2`
	} else {
		query += ` ORDER BY r.number DESC LIMIT $1`
	}
	args = append(args, limit+1)

	rows, err := r.queryContext(ctx, query, args...)
	if err != nil {
		return nil, nil, err
	}
	items, err := collectRows(rows, scanStorefrontRevision)
	if err != nil {
		return nil, nil, err
	}

	if len(items) <= limit {
		return items, nil, nil
	}
	items = items[:limit]
	nextBefore := items[len(items)-1].Number
	return items, &nextBefore, nil
}

func scanStorefrontRevision(s rowScanner) (models.StorefrontRevision, error) {
	var item models.StorefrontRevision
	var rawConfig []byte
	var restoredFrom, liveNum, draftNum sql.NullInt64
	var publishedAt sql.NullTime

	err := s.Scan(
		&item.Number, &item.SchemaVersion, &rawConfig, &item.Note, &restoredFrom,
		&item.CreatedByName, &item.APIKeyName, &item.CreatedAt, &publishedAt,
		&liveNum, &draftNum,
	)
	if err != nil {
		return item, err
	}

	item.RestoredFrom = nullIntPtr(restoredFrom)
	if publishedAt.Valid {
		t := publishedAt.Time
		item.PublishedAt = &t
	}
	state := models.StorefrontState{
		LiveNumber:  nullIntPtr(liveNum),
		DraftNumber: nullIntPtr(draftNum),
	}
	item.State = models.StorefrontRevisionState(item.Number, state)

	cfg, loadErr := storefront.Load(rawConfig)
	if loadErr != nil {
		cfg = storefront.Default()
	}
	item.Swatches = models.NewStorefrontSwatches(storefront.Resolve(cfg))
	return item, nil
}
