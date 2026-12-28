package repositories

import "eventin/internal/models"

// publicEventSeriesJoin attaches the public series an event belongs to. The ON
// guards mirror GetPublicBySlug: deleted, non-public, and auto-hidden series
// (any non-draft meeting is private) never leak into public event payloads.
const publicEventSeriesJoin = `
 LEFT JOIN event_series_items i ON i.event_id=e.id
 LEFT JOIN event_series s ON s.id=i.series_id AND s.is_public=true AND s.deleted_at IS NULL
  AND NOT EXISTS (SELECT 1 FROM event_series_items hi JOIN events he ON he.id=hi.event_id
   WHERE hi.series_id=s.id AND he.status<>'draft' AND he.is_private=true)`

// publicEventSeriesColumns numbers meetings like the public series page: 1-based
// among non-draft meetings ordered by (position, event id).
const publicEventSeriesColumns = `, s.slug, s.title,
 CASE WHEN s.id IS NULL THEN NULL ELSE (SELECT count(*) FROM event_series_items pi JOIN events pe ON pe.id=pi.event_id
  WHERE pi.series_id=s.id AND pe.status<>'draft' AND (pi.position, pe.id) <= (i.position, e.id)) END`

const publicAgendaEventsWithSeries = `SELECT ` + eventColumns + `, ''` + publicEventSeriesColumns +
	` FROM events e` + publicEventSeriesJoin + ` WHERE e.status IN ('published','closed') AND e.is_private=false`

const publicEventsWithSeries = `SELECT ` + eventColumns + `, ''` + publicEventSeriesColumns +
	` FROM events e` + publicEventSeriesJoin + ` WHERE e.status IN ('published','closed','cancelled')`

func scanPublicEvent(row rowScanner) (models.Event, error) {
	var e models.Event
	var slug, title *string
	var position *int
	if err := row.Scan(append(eventFields(&e), &slug, &title, &position)...); err != nil {
		return e, eventScanError(err)
	}
	e.Series = publicEventSeries(slug, title, position)
	return e, nil
}

func publicEventSeries(slug, title *string, position *int) *models.PublicEventSeries {
	if slug == nil || title == nil || position == nil {
		return nil
	}
	return &models.PublicEventSeries{Slug: *slug, Title: *title, Position: *position}
}
