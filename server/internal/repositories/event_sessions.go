package repositories

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"eventin/internal/lib/apperr"
	"eventin/internal/models"
)

type sessionRefs struct {
	Registrations int
	Waitlist      int
	Staff         int
	Volunteers    int
	ScanLogs      int
}

func (r sessionRefs) total() int {
	return r.Registrations + r.Waitlist + r.Staff + r.Volunteers + r.ScanLogs
}

func sessionDeleteBlockMessage(title string, refs sessionRefs) string {
	parts := make([]string, 0, 5)
	if refs.Registrations > 0 {
		parts = append(parts, fmt.Sprintf("%d registrasi", refs.Registrations))
	}
	if refs.Waitlist > 0 {
		parts = append(parts, fmt.Sprintf("%d daftar tunggu", refs.Waitlist))
	}
	if refs.Staff > 0 {
		parts = append(parts, fmt.Sprintf("%d petugas", refs.Staff))
	}
	if refs.Volunteers > 0 {
		parts = append(parts, fmt.Sprintf("%d jadwal relawan", refs.Volunteers))
	}
	if refs.ScanLogs > 0 {
		parts = append(parts, fmt.Sprintf("%d log scan", refs.ScanLogs))
	}
	name := strings.TrimSpace(title)
	if name == "" {
		name = "ini"
	} else {
		name = fmt.Sprintf("%q", name)
	}
	return fmt.Sprintf("Sesi %s tidak dapat dihapus karena masih digunakan oleh %s.", name, strings.Join(parts, ", "))
}

func countSessionReferencesTx(ctx context.Context, tx *sql.Tx, eventID, sessionID uuid.UUID) (sessionRefs, error) {
	var refs sessionRefs
	err := tx.QueryRowContext(ctx, `
		SELECT
		  (SELECT count(*) FROM registrations WHERE event_id = $1 AND session_id = $2),
		  (SELECT count(*) FROM waitlist_entries WHERE event_id = $1 AND session_id = $2),
		  (SELECT count(*) FROM event_staff WHERE event_id = $1 AND assigned_session_id = $2),
		  (SELECT count(*) FROM event_volunteer_shifts WHERE event_id = $1 AND session_id = $2),
		  (SELECT count(*) FROM checkin_scan_logs WHERE event_id = $1 AND session_id = $2)`,
		eventID, sessionID,
	).Scan(&refs.Registrations, &refs.Waitlist, &refs.Staff, &refs.Volunteers, &refs.ScanLogs)
	return refs, err
}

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

	rows, err := tx.QueryContext(ctx, "SELECT id, title FROM event_sessions WHERE event_id=$1 ORDER BY sort_order, starts_at, id FOR UPDATE", eventID)
	if err != nil {
		return nil, err
	}
	type existingSession struct {
		ID    uuid.UUID
		Title string
	}
	existingList, err := collectRows(rows, func(row rowScanner) (existingSession, error) {
		var es existingSession
		err := row.Scan(&es.ID, &es.Title)
		return es, err
	})
	if err != nil {
		return nil, err
	}
	existingByID := make(map[uuid.UUID]existingSession, len(existingList))
	for _, es := range existingList {
		existingByID[es.ID] = es
	}

	keepIDs := make(map[uuid.UUID]struct{}, len(sessions))
	for _, s := range sessions {
		if s.ID == uuid.Nil {
			continue
		}
		if _, ok := existingByID[s.ID]; !ok {
			return nil, apperr.New(apperr.KindBadRequest, "ID sesi tidak ditemukan pada acara ini.")
		}
		if _, dup := keepIDs[s.ID]; dup {
			return nil, apperr.New(apperr.KindBadRequest, "ID sesi tidak boleh duplikat.")
		}
		keepIDs[s.ID] = struct{}{}
	}

	for _, es := range existingList {
		if _, kept := keepIDs[es.ID]; kept {
			continue
		}
		refs, err := countSessionReferencesTx(ctx, tx, eventID, es.ID)
		if err != nil {
			return nil, err
		}
		if refs.total() > 0 {
			return nil, apperr.New(apperr.KindConflict, "%s", sessionDeleteBlockMessage(es.Title, refs))
		}
		if _, err = tx.ExecContext(ctx, "DELETE FROM event_sessions WHERE event_id=$1 AND id=$2", eventID, es.ID); err != nil {
			return nil, err
		}
	}

	saved := make([]models.EventSession, 0, len(sessions))
	for i, s := range sessions {
		order := s.SortOrder
		if order < 0 {
			order = i
		}
		if s.ID != uuid.Nil {
			out, err := scanEventSession(tx.QueryRowContext(ctx, `
				UPDATE event_sessions s
				SET title = $3, starts_at = $4, ends_at = $5, location = $6, speaker = $7, gate = $8, capacity = $9, sort_order = $10
				WHERE s.event_id = $1 AND s.id = $2
				RETURNING s.id, s.event_id, s.title, s.starts_at, s.ends_at, s.location, s.speaker, s.gate, s.capacity,
				          (SELECT count(*) FROM registrations r WHERE r.event_id = s.event_id AND r.session_id = s.id AND r.cancelled_at IS NULL),
				          s.sort_order`,
				eventID, s.ID, s.Title, s.StartsAt, s.EndsAt, s.Location, s.Speaker, s.Gate, s.Capacity, order))
			if err != nil {
				return nil, err
			}
			saved = append(saved, out)
			continue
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
		saved = append(saved, out)
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return saved, nil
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
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var title string
	err = tx.QueryRowContext(ctx, "SELECT title FROM event_sessions WHERE event_id = $1 AND id = $2 FOR UPDATE", eventID, sessionID).Scan(&title)
	if errors.Is(err, sql.ErrNoRows) {
		return apperr.New(apperr.KindNotFound, "Sesi acara tidak ditemukan.")
	}
	if err != nil {
		return err
	}
	refs, err := countSessionReferencesTx(ctx, tx, eventID, sessionID)
	if err != nil {
		return err
	}
	if refs.total() > 0 {
		return apperr.New(apperr.KindConflict, "%s", sessionDeleteBlockMessage(title, refs))
	}
	if _, err = tx.ExecContext(ctx, "DELETE FROM event_sessions WHERE event_id = $1 AND id = $2", eventID, sessionID); err != nil {
		return err
	}
	return tx.Commit()
}
