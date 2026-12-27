package repositories

import (
	"context"
	"time"
)

func normalizeViewDate(at time.Time) string {
	return at.UTC().Format("2006-01-02")
}

// RecordPageView increments the daily aggregate view counter for a publicly visible event.
// No raw visitor PII is stored; only event_id, UTC view_date, and view_count are kept.
func (r *EventRepository) RecordPageView(ctx context.Context, slug string, at time.Time) (bool, error) {
	viewDate := normalizeViewDate(at)
	res, err := r.execContext(ctx, `
		INSERT INTO event_page_views (event_id, view_date, view_count)
		SELECT e.id, $2::date, 1
		FROM events e
		WHERE e.slug = $1 AND e.status IN ('published', 'closed', 'cancelled')
		ON CONFLICT (event_id, view_date)
		DO UPDATE SET view_count = event_page_views.view_count + 1
	`, slug, viewDate)
	if err != nil {
		return false, err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return false, err
	}
	return affected > 0, nil
}
