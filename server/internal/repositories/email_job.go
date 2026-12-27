package repositories

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"eventin/internal/lib/apperr"
	"eventin/internal/models"
)

type EmailJobEnqueueInput struct {
	EventID        uuid.UUID
	RegistrationID uuid.UUID
	Kind           string
	Recipient      string
	Subject        string
	Payload        json.RawMessage
	MaxAttempts    int
}

type EmailJobRepository struct{ BaseRepository }

// Enqueue inserts a new pending email job into email_jobs.
func (r *EmailJobRepository) Enqueue(ctx context.Context, input EmailJobEnqueueInput) (models.EmailJob, error) {
	maxAttempts := input.MaxAttempts
	if maxAttempts <= 0 {
		maxAttempts = 5
	}
	payload := input.Payload
	if len(payload) == 0 {
		payload = json.RawMessage(`{}`)
	}
	row := r.queryRowContext(ctx, `
		INSERT INTO email_jobs (event_id, registration_id, kind, recipient, subject, payload, status, attempts, max_attempts, next_attempt_at)
		VALUES ($1, $2, $3, $4, $5, $6, 'pending', 0, $7, now())
		RETURNING id, event_id, registration_id, kind, recipient, subject, payload,
		          status, attempts, max_attempts, next_attempt_at, locked_at, sent_at,
		          last_error, created_at, updated_at`,
		nullableUUID(input.EventID),
		nullableUUID(input.RegistrationID),
		input.Kind,
		strings.TrimSpace(input.Recipient),
		strings.TrimSpace(input.Subject),
		[]byte(payload),
		maxAttempts,
	)
	return scanEmailJob(row)
}

// Claim atomically leases up to limit ready or stale-processing jobs using
// FOR UPDATE SKIP LOCKED so concurrent workers never double-send the same job.
func (r *EmailJobRepository) Claim(ctx context.Context, now, staleBefore time.Time, limit int) ([]models.EmailJob, error) {
	if limit <= 0 {
		limit = 10
	}
	rows, err := r.queryContext(ctx, `
		WITH claimed AS (
			SELECT id
			FROM email_jobs
			WHERE (status = 'pending' AND next_attempt_at <= $1)
			   OR (status = 'processing' AND locked_at < $2)
			ORDER BY next_attempt_at ASC, created_at ASC
			LIMIT $3
			FOR UPDATE SKIP LOCKED
		)
		UPDATE email_jobs j
		SET status = 'processing',
		    attempts = j.attempts + 1,
		    locked_at = $1,
		    updated_at = $1
		FROM claimed
		WHERE j.id = claimed.id
		RETURNING j.id, j.event_id, j.registration_id, j.kind, j.recipient, j.subject, j.payload,
		          j.status, j.attempts, j.max_attempts, j.next_attempt_at, j.locked_at, j.sent_at,
		          j.last_error, j.created_at, j.updated_at`,
		now, staleBefore, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var jobs []models.EmailJob
	for rows.Next() {
		job, err := scanEmailJob(rows)
		if err != nil {
			return nil, err
		}
		jobs = append(jobs, job)
	}
	return jobs, rows.Err()
}

// MarkSent marks a claimed job as successfully delivered and scrubs sensitive
// payload fields (text, html, attachment tokens) while preserving non-sensitive
// metadata such as ticket_codes for delivery history compatibility.
func (r *EmailJobRepository) MarkSent(ctx context.Context, id uuid.UUID, sentAt time.Time) error {
	_, err := r.execContext(ctx, `
		UPDATE email_jobs
		SET status = 'sent',
		    sent_at = $2,
		    locked_at = NULL,
		    last_error = '',
		    payload = jsonb_strip_nulls(jsonb_build_object(
		        'scrubbed', true,
		        'ticket_codes', CASE
		            WHEN jsonb_typeof(payload) = 'object' THEN payload->'ticket_codes'
		            ELSE NULL
		        END
		    )),
		    updated_at = $2
		WHERE id = $1`, id, sentAt)
	return err
}

// MarkRetry returns a failed-attempt job to pending with exponential backoff.
func (r *EmailJobRepository) MarkRetry(ctx context.Context, id uuid.UUID, nextAttemptAt time.Time, lastError string, now time.Time) error {
	_, err := r.execContext(ctx, `
		UPDATE email_jobs
		SET status = 'pending',
		    next_attempt_at = $2,
		    locked_at = NULL,
		    last_error = $3,
		    updated_at = $4
		WHERE id = $1`, id, nextAttemptAt, lastError, now)
	return err
}

// MarkFailed marks a job permanently failed after exhausting max_attempts.
func (r *EmailJobRepository) MarkFailed(ctx context.Context, id uuid.UUID, lastError string, now time.Time) error {
	_, err := r.execContext(ctx, `
		UPDATE email_jobs
		SET status = 'failed',
		    locked_at = NULL,
		    last_error = $2,
		    updated_at = $3
		WHERE id = $1`, id, lastError, now)
	return err
}

// List returns recent email jobs ordered newest first, optionally filtered by event or status.
func (r *EmailJobRepository) List(ctx context.Context, filter models.EmailJobListFilter) ([]models.EmailJob, error) {
	limit := filter.Limit
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	var conds []string
	var args []any
	if filter.EventID != nil && *filter.EventID != uuid.Nil {
		args = append(args, *filter.EventID)
		conds = append(conds, fmt.Sprintf("event_id = $%d", len(args)))
	}
	if status := strings.TrimSpace(filter.Status); status != "" {
		args = append(args, status)
		conds = append(conds, fmt.Sprintf("status = $%d", len(args)))
	}
	where := ""
	if len(conds) > 0 {
		where = "WHERE " + strings.Join(conds, " AND ")
	}
	args = append(args, limit)
	query := fmt.Sprintf(`
		SELECT id, event_id, registration_id, kind, recipient, subject, payload,
		       status, attempts, max_attempts, next_attempt_at, locked_at, sent_at,
		       last_error, created_at, updated_at
		FROM email_jobs
		%s
		ORDER BY created_at DESC
		LIMIT $%d`, where, len(args))

	rows, err := r.queryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	jobs := make([]models.EmailJob, 0)
	for rows.Next() {
		job, err := scanEmailJob(rows)
		if err != nil {
			return nil, err
		}
		jobs = append(jobs, job)
	}
	return jobs, rows.Err()
}

// Retry resets a failed or pending job back to pending immediately without
// modifying its payload (so retrying never creates a duplicate ticket).
func (r *EmailJobRepository) Retry(ctx context.Context, id uuid.UUID, eventScope *uuid.UUID) (models.EmailJob, error) {
	query := `
		UPDATE email_jobs
		SET status = 'pending',
		    attempts = 0,
		    next_attempt_at = now(),
		    locked_at = NULL,
		    last_error = '',
		    updated_at = now()
		WHERE id = $1
		  AND status IN ('failed', 'pending')`
	args := []any{id}
	if eventScope != nil && *eventScope != uuid.Nil {
		query += ` AND event_id = $2`
		args = append(args, *eventScope)
	}
	query += `
		RETURNING id, event_id, registration_id, kind, recipient, subject, payload,
		          status, attempts, max_attempts, next_attempt_at, locked_at, sent_at,
		          last_error, created_at, updated_at`

	job, err := scanEmailJob(r.queryRowContext(ctx, query, args...))
	if errors.Is(err, sql.ErrNoRows) {
		return models.EmailJob{}, apperr.New(apperr.KindNotFound, "Antrean email tidak ditemukan atau sedang diproses / sudah terkirim.")
	}
	return job, err
}

// ListHistory returns paginated email delivery history scoped to events the
// actor manages. Super users also see global jobs where event_id is NULL.
func (r *EmailJobRepository) ListHistory(ctx context.Context, actorID uuid.UUID, filter models.EmailJobHistoryFilter) ([]models.EmailJob, int, error) {
	limit := filter.Limit
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	offset := filter.Offset
	if offset < 0 {
		offset = 0
	}

	conds := []string{
		"(u.role = 'super_user' OR (j.event_id IS NOT NULL AND s.role = 'manager'))",
	}
	args := []any{actorID}

	if filter.EventID != nil && *filter.EventID != uuid.Nil {
		args = append(args, *filter.EventID)
		conds = append(conds, fmt.Sprintf("j.event_id = $%d", len(args)))
	}
	if status := strings.TrimSpace(filter.Status); status != "" {
		args = append(args, status)
		conds = append(conds, fmt.Sprintf("j.status = $%d", len(args)))
	}
	if kind := strings.TrimSpace(filter.Kind); kind != "" {
		args = append(args, kind)
		conds = append(conds, fmt.Sprintf("j.kind = $%d", len(args)))
	}
	if search := strings.ToLower(strings.TrimSpace(filter.Search)); search != "" {
		args = append(args, search)
		conds = append(conds, fmt.Sprintf("strpos(lower(j.recipient), $%d) > 0", len(args)))
	}

	where := strings.Join(conds, " AND ")
	fromClause := `
		FROM email_jobs j
		JOIN users u ON u.id = $1
		LEFT JOIN events e ON e.id = j.event_id
		LEFT JOIN event_staff s ON s.event_id = j.event_id AND s.user_id = u.id
		WHERE ` + where

	var total int
	if err := r.queryRowContext(ctx, "SELECT count(*)::int "+fromClause, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	if total == 0 || offset >= total {
		return make([]models.EmailJob, 0), total, nil
	}

	listArgs := append(append([]any(nil), args...), limit, offset)
	query := fmt.Sprintf(`
		SELECT j.id, j.event_id, coalesce(e.title, ''), j.registration_id, j.kind, j.recipient, j.subject, j.payload,
		       j.status, j.attempts, j.max_attempts, j.next_attempt_at, j.locked_at, j.sent_at,
		       j.last_error, j.created_at, j.updated_at
		%s
		ORDER BY j.created_at DESC, j.id DESC
		LIMIT $%d OFFSET $%d`, fromClause, len(args)+1, len(args)+2)

	rows, err := r.queryContext(ctx, query, listArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	jobs := make([]models.EmailJob, 0)
	for rows.Next() {
		job, err := scanEmailJobWithEvent(rows)
		if err != nil {
			return nil, 0, err
		}
		jobs = append(jobs, job)
	}
	return jobs, total, rows.Err()
}

type emailJobScanner interface {
	Scan(dest ...any) error
}

func scanEmailJobWithEvent(s emailJobScanner) (models.EmailJob, error) {
	var j models.EmailJob
	var eventID, regID uuid.NullUUID
	var payload []byte
	var lockedAt, sentAt sql.NullTime
	err := s.Scan(
		&j.ID, &eventID, &j.EventTitle, &regID, &j.Kind, &j.Recipient, &j.Subject, &payload,
		&j.Status, &j.Attempts, &j.MaxAttempts, &j.NextAttemptAt, &lockedAt, &sentAt,
		&j.LastError, &j.CreatedAt, &j.UpdatedAt,
	)
	if err != nil {
		return models.EmailJob{}, err
	}
	if eventID.Valid {
		v := eventID.UUID
		j.EventID = &v
	}
	if regID.Valid {
		v := regID.UUID
		j.RegistrationID = &v
	}
	if len(payload) > 0 {
		j.Payload = json.RawMessage(payload)
	}
	if lockedAt.Valid {
		v := lockedAt.Time
		j.LockedAt = &v
	}
	if sentAt.Valid {
		v := sentAt.Time
		j.SentAt = &v
	}
	return j, nil
}

func scanEmailJob(s emailJobScanner) (models.EmailJob, error) {
	var j models.EmailJob
	var eventID, regID uuid.NullUUID
	var payload []byte
	var lockedAt, sentAt sql.NullTime
	err := s.Scan(
		&j.ID, &eventID, &regID, &j.Kind, &j.Recipient, &j.Subject, &payload,
		&j.Status, &j.Attempts, &j.MaxAttempts, &j.NextAttemptAt, &lockedAt, &sentAt,
		&j.LastError, &j.CreatedAt, &j.UpdatedAt,
	)
	if err != nil {
		return models.EmailJob{}, err
	}
	if eventID.Valid {
		v := eventID.UUID
		j.EventID = &v
	}
	if regID.Valid {
		v := regID.UUID
		j.RegistrationID = &v
	}
	if len(payload) > 0 {
		j.Payload = json.RawMessage(payload)
	}
	if lockedAt.Valid {
		v := lockedAt.Time
		j.LockedAt = &v
	}
	if sentAt.Valid {
		v := sentAt.Time
		j.SentAt = &v
	}
	return j, nil
}
