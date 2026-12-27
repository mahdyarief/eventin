package repositories

import (
	"context"
	"database/sql"
	"errors"

	"github.com/google/uuid"

	"eventin/internal/lib/apperr"
	"eventin/internal/models"
)

func scanEventSession(row rowScanner) (models.EventSession, error) {
	var s models.EventSession
	err := row.Scan(&s.ID, &s.EventID, &s.Title, &s.StartsAt, &s.EndsAt, &s.Location, &s.Speaker, &s.Gate, &s.Capacity, &s.Registered, &s.SortOrder)
	if errors.Is(err, sql.ErrNoRows) {
		return s, apperr.New(apperr.KindNotFound, "Sesi acara tidak ditemukan.")
	}
	return s, err
}

const eventSessionSelect = `
	SELECT s.id, s.event_id, s.title, s.starts_at, s.ends_at, s.location, s.speaker, s.gate, s.capacity,
	       (SELECT count(*) FROM registrations r WHERE r.event_id = s.event_id AND r.session_id = s.id AND r.cancelled_at IS NULL),
	       s.sort_order
	FROM event_sessions s`

func (r *EventRepository) ListSessions(ctx context.Context, eventID uuid.UUID) ([]models.EventSession, error) {
	rows, err := r.queryContext(ctx, eventSessionSelect+`
		WHERE s.event_id = $1
		ORDER BY s.sort_order, s.starts_at, s.id`, eventID)
	if err != nil {
		return nil, err
	}
	return collectRows(rows, scanEventSession)
}

func insertEventSessionsTx(ctx context.Context, tx *sql.Tx, eventID uuid.UUID, sessions []models.EventSession) ([]models.EventSession, error) {
	inserted := make([]models.EventSession, 0, len(sessions))
	for i, s := range sessions {
		order := s.SortOrder
		if order < 0 {
			order = i
		}
		var out models.EventSession
		err := tx.QueryRowContext(ctx, `
			INSERT INTO event_sessions (event_id, title, starts_at, ends_at, location, speaker, gate, capacity, sort_order)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
			RETURNING id, event_id, title, starts_at, ends_at, location, speaker, gate, capacity, 0, sort_order`,
			eventID, s.Title, s.StartsAt, s.EndsAt, s.Location, s.Speaker, s.Gate, s.Capacity, order,
		).Scan(&out.ID, &out.EventID, &out.Title, &out.StartsAt, &out.EndsAt, &out.Location, &out.Speaker, &out.Gate, &out.Capacity, &out.Registered, &out.SortOrder)
		if err != nil {
			return nil, err
		}
		inserted = append(inserted, out)
	}
	return inserted, nil
}

func (r *EventRepository) ReplaceSessions(ctx context.Context, eventID uuid.UUID, sessions []models.EventSession) ([]models.EventSession, error) {
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var exists uuid.UUID
	if err = tx.QueryRowContext(ctx, "SELECT id FROM events WHERE id=$1 FOR UPDATE", eventID).Scan(&exists); err != nil {
		return nil, translateNotFound("events", err)
	}
	if _, err = tx.ExecContext(ctx, "DELETE FROM event_sessions WHERE event_id=$1", eventID); err != nil {
		return nil, err
	}
	inserted, err := insertEventSessionsTx(ctx, tx, eventID, sessions)
	if err != nil {
		return nil, err
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return inserted, nil
}

func (r *EventRepository) CreateSession(ctx context.Context, eventID uuid.UUID, s models.EventSession) (models.EventSession, error) {
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return models.EventSession{}, err
	}
	defer tx.Rollback()

	var exists uuid.UUID
	if err = tx.QueryRowContext(ctx, "SELECT id FROM events WHERE id=$1 FOR UPDATE", eventID).Scan(&exists); err != nil {
		return models.EventSession{}, translateNotFound("events", err)
	}
	inserted, err := insertEventSessionsTx(ctx, tx, eventID, []models.EventSession{s})
	if err != nil {
		return models.EventSession{}, err
	}
	if err = tx.Commit(); err != nil {
		return models.EventSession{}, err
	}
	return inserted[0], nil
}

func (r *EventRepository) UpdateSession(ctx context.Context, eventID, sessionID uuid.UUID, s models.EventSession) (models.EventSession, error) {
	row := r.queryRowContext(ctx, `
		UPDATE event_sessions s
		SET title = $3, starts_at = $4, ends_at = $5, location = $6, speaker = $7, gate = $8, capacity = $9, sort_order = $10
		WHERE s.event_id = $1 AND s.id = $2
		RETURNING s.id, s.event_id, s.title, s.starts_at, s.ends_at, s.location, s.speaker, s.gate, s.capacity,
		          (SELECT count(*) FROM registrations r WHERE r.event_id = s.event_id AND r.session_id = s.id AND r.cancelled_at IS NULL),
		          s.sort_order`,
		eventID, sessionID, s.Title, s.StartsAt, s.EndsAt, s.Location, s.Speaker, s.Gate, s.Capacity, s.SortOrder)
	return scanEventSession(row)
}

func (r *EventRepository) DeleteSession(ctx context.Context, eventID, sessionID uuid.UUID) error {
	res, err := r.execContext(ctx, "DELETE FROM event_sessions WHERE event_id = $1 AND id = $2", eventID, sessionID)
	if err != nil {
		return err
	}
	return requireAffected(res, "Sesi acara tidak ditemukan.")
}
