package repositories

import "context"

func scanSlug(row rowScanner) (string, error) {
	var slug string
	return slug, row.Scan(&slug)
}

// PublicSlugs lists the events the public agenda shows (same predicate as
// publicAgendaEventsWithSeries): published or closed, never private or draft.
func (r *EventRepository) PublicSlugs(ctx context.Context) ([]string, error) {
	rows, err := r.queryContext(ctx, `SELECT e.slug FROM events e
	 WHERE e.status IN ('published','closed') AND e.is_private=false ORDER BY e.starts_at, e.id`)
	if err != nil {
		return nil, err
	}
	return collectRows(rows, scanSlug)
}

// PublicSlugs lists the series GetPublicBySlug would serve: public, not deleted,
// and not auto-hidden by a private non-draft meeting.
func (r *PublicSeriesRepository) PublicSlugs(ctx context.Context) ([]string, error) {
	rows, err := r.queryContext(ctx, `SELECT s.slug FROM event_series s
	 WHERE s.is_public=true AND s.deleted_at IS NULL
	  AND NOT EXISTS (SELECT 1 FROM event_series_items i JOIN events e ON e.id=i.event_id
	   WHERE i.series_id=s.id AND e.status<>'draft' AND e.is_private=true)
	 ORDER BY s.slug`)
	if err != nil {
		return nil, err
	}
	return collectRows(rows, scanSlug)
}
