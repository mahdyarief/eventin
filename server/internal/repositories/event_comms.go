package repositories

import (
	"context"
	"database/sql"
	"encoding/json"
	"strings"
	"time"

	"github.com/google/uuid"

	"eventin/internal/lib/emailqueue"
	"eventin/internal/lib/eventcomms"
	"eventin/internal/models"
)

// ReminderJobDraft describes the rendered content and target schedule for a reminder job.
type ReminderJobDraft struct {
	EventID        uuid.UUID
	RegistrationID uuid.UUID
	Kind           string
	Recipient      string
	Subject        string
	Payload        json.RawMessage
	ScheduledAt    time.Time
	IdempotencyKey string
}

// AnnouncementJobDraft describes one announcement email job to enqueue idempotently.
type AnnouncementJobDraft struct {
	EventID        uuid.UUID
	RegistrationID uuid.UUID
	Recipient      string
	Subject        string
	Payload        json.RawMessage
	IdempotencyKey string
}

// ReminderSyncCounts tracks mutations performed during reminder synchronization.
type ReminderSyncCounts struct {
	Inserted int
	Updated  int
	Deleted  int
}

// ListActiveAttendeesForComms returns approved, non-cancelled registrations for an event.
func (r *EmailJobRepository) ListActiveAttendeesForComms(ctx context.Context, eventID uuid.UUID) ([]eventcomms.AttendeeSummary, error) {
	rows, err := r.queryContext(ctx, `
		SELECT r.id, r.name, r.email, coalesce(s.title, ''), r.area, r.gate
		FROM registrations r
		LEFT JOIN event_sessions s ON s.id = r.session_id
		WHERE r.event_id = $1
		  AND r.approval_status = 'approved'
		  AND r.cancelled_at IS NULL
		ORDER BY r.created_at ASC, r.id ASC`, eventID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var attendees []eventcomms.AttendeeSummary
	for rows.Next() {
		var a eventcomms.AttendeeSummary
		if err := rows.Scan(&a.RegistrationID, &a.Name, &a.Email, &a.SessionTitle, &a.Area, &a.Gate); err != nil {
			return nil, err
		}
		attendees = append(attendees, a)
	}
	return attendees, rows.Err()
}

// CountActiveAttendees counts approved, non-cancelled registrations for an event.
func (r *EmailJobRepository) CountActiveAttendees(ctx context.Context, eventID uuid.UUID) (int, error) {
	var count int
	err := r.queryRowContext(ctx, `
		SELECT count(*)
		FROM registrations
		WHERE event_id = $1
		  AND approval_status = 'approved'
		  AND cancelled_at IS NULL`, eventID).Scan(&count)
	return count, err
}

// SyncEventReminders transactionally reconciles reminder_h1 and reminder_soon jobs
// for an event:
//   - deletes pending reminders whose registration is no longer active
//   - updates or deletes existing pending reminders according to PlanPendingAction
//   - inserts missing reminders idempotently using idempotency_key
func (r *EmailJobRepository) SyncEventReminders(
	ctx context.Context,
	eventID uuid.UUID,
	drafts []ReminderJobDraft,
	now time.Time,
	forceContent bool,
) (ReminderSyncCounts, error) {
	var counts ReminderSyncCounts
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return counts, err
	}
	defer tx.Rollback()

	res, err := tx.ExecContext(ctx, `
		DELETE FROM email_jobs j
		WHERE j.event_id = $1
		  AND j.status = 'pending'
		  AND j.kind IN ($2, $3)
		  AND NOT EXISTS (
		    SELECT 1 FROM registrations r
		    WHERE r.id = j.registration_id
		      AND r.approval_status = 'approved'
		      AND r.cancelled_at IS NULL
		  )`, eventID, emailqueue.KindReminderH1, emailqueue.KindReminderSoon)
	if err != nil {
		return counts, err
	}
	if n, err := res.RowsAffected(); err == nil {
		counts.Deleted += int(n)
	}

	existing, err := listPendingReminderTimes(ctx, tx, eventID)
	if err != nil {
		return counts, err
	}

	activeKeys := make(map[string]bool, len(drafts))
	for _, d := range drafts {
		activeKeys[d.IdempotencyKey] = true
		cur, hasPending := existing[d.IdempotencyKey]
		if hasPending {
			action := eventcomms.PlanPendingAction(cur.nextAttemptAt, d.ScheduledAt, now, forceContent)
			switch action {
			case eventcomms.ActionDelete:
				if _, err := tx.ExecContext(ctx, `DELETE FROM email_jobs WHERE id = $1 AND status = 'pending'`, cur.id); err != nil {
					return counts, err
				}
				counts.Deleted++
			case eventcomms.ActionUpdate:
				payload := d.Payload
				if len(payload) == 0 {
					payload = json.RawMessage(`{}`)
				}
				if _, err := tx.ExecContext(ctx, `
					UPDATE email_jobs
					SET recipient = $2,
					    subject = $3,
					    payload = $4,
					    next_attempt_at = $5,
					    updated_at = $6
					WHERE id = $1 AND status = 'pending'`,
					cur.id, strings.TrimSpace(d.Recipient), strings.TrimSpace(d.Subject),
					[]byte(payload), d.ScheduledAt.UTC(), now.UTC(),
				); err != nil {
					return counts, err
				}
				counts.Updated++
			}
			continue
		}

		if !d.ScheduledAt.After(now) {
			continue
		}
		payload := d.Payload
		if len(payload) == 0 {
			payload = json.RawMessage(`{}`)
		}
		ins, err := tx.ExecContext(ctx, `
			INSERT INTO email_jobs (
				event_id, registration_id, kind, recipient, subject, payload,
				status, attempts, max_attempts, next_attempt_at, idempotency_key
			)
			VALUES ($1, $2, $3, $4, $5, $6, 'pending', 0, $7, $8, $9)
			ON CONFLICT (idempotency_key) WHERE idempotency_key IS NOT NULL AND idempotency_key <> '' DO NOTHING`,
			d.EventID, d.RegistrationID, d.Kind,
			strings.TrimSpace(d.Recipient), strings.TrimSpace(d.Subject),
			[]byte(payload), emailqueue.DefaultMaxAttempts, d.ScheduledAt.UTC(), d.IdempotencyKey,
		)
		if err != nil {
			return counts, err
		}
		if n, err := ins.RowsAffected(); err == nil && n > 0 {
			counts.Inserted++
		}
	}

	// Remove any pending reminder whose kind is no longer scheduled (e.g. moved into past).
	for key, cur := range existing {
		if activeKeys[key] {
			continue
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM email_jobs WHERE id = $1 AND status = 'pending'`, cur.id); err != nil {
			return counts, err
		}
		counts.Deleted++
	}

	return counts, tx.Commit()
}

type pendingReminderRow struct {
	id            uuid.UUID
	nextAttemptAt time.Time
}

func listPendingReminderTimes(ctx context.Context, tx *sql.Tx, eventID uuid.UUID) (map[string]pendingReminderRow, error) {
	rows, err := tx.QueryContext(ctx, `
		SELECT id, idempotency_key, next_attempt_at
		FROM email_jobs
		WHERE event_id = $1
		  AND status = 'pending'
		  AND kind IN ($2, $3)
		  AND idempotency_key IS NOT NULL
		  AND idempotency_key <> ''
		FOR UPDATE`, eventID, emailqueue.KindReminderH1, emailqueue.KindReminderSoon)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make(map[string]pendingReminderRow)
	for rows.Next() {
		var id uuid.UUID
		var key string
		var nextAt time.Time
		if err := rows.Scan(&id, &key, &nextAt); err != nil {
			return nil, err
		}
		out[key] = pendingReminderRow{id: id, nextAttemptAt: nextAt}
	}
	return out, rows.Err()
}

// DeletePendingReminders removes unsent reminder_h1 and reminder_soon jobs for an event.
func (r *EmailJobRepository) DeletePendingReminders(ctx context.Context, eventID uuid.UUID) (int, error) {
	res, err := r.execContext(ctx, `
		DELETE FROM email_jobs
		WHERE event_id = $1
		  AND status = 'pending'
		  AND kind IN ($2, $3)`, eventID, emailqueue.KindReminderH1, emailqueue.KindReminderSoon)
	if err != nil {
		return 0, err
	}
	n, err := res.RowsAffected()
	return int(n), err
}

// EnqueueAnnouncementJobs inserts announcement jobs idempotently in a single transaction.
// Duplicate idempotency_key values are skipped without error.
func (r *EmailJobRepository) EnqueueAnnouncementJobs(ctx context.Context, drafts []AnnouncementJobDraft) (queued, skipped int, err error) {
	if len(drafts) == 0 {
		return 0, 0, nil
	}
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return 0, 0, err
	}
	defer tx.Rollback()

	for _, d := range drafts {
		payload := d.Payload
		if len(payload) == 0 {
			payload = json.RawMessage(`{}`)
		}
		res, err := tx.ExecContext(ctx, `
			INSERT INTO email_jobs (
				event_id, registration_id, kind, recipient, subject, payload,
				status, attempts, max_attempts, next_attempt_at, idempotency_key
			)
			VALUES ($1, $2, $3, $4, $5, $6, 'pending', 0, $7, now(), $8)
			ON CONFLICT (idempotency_key) WHERE idempotency_key IS NOT NULL AND idempotency_key <> '' DO NOTHING`,
			d.EventID, d.RegistrationID, emailqueue.KindAnnouncement,
			strings.TrimSpace(d.Recipient), strings.TrimSpace(d.Subject),
			[]byte(payload), emailqueue.DefaultMaxAttempts, d.IdempotencyKey,
		)
		if err != nil {
			return 0, 0, err
		}
		n, err := res.RowsAffected()
		if err != nil {
			return 0, 0, err
		}
		if n > 0 {
			queued++
		} else {
			skipped++
		}
	}
	if err := tx.Commit(); err != nil {
		return 0, 0, err
	}
	return queued, skipped, nil
}

// ReminderStatus summarizes reminder queue counts for an event by kind.
func (r *EmailJobRepository) ReminderStatus(
	ctx context.Context,
	eventID uuid.UUID,
	startsAt time.Time,
	timezone string,
	now time.Time,
) (models.EventReminderStatus, error) {
	active, err := r.CountActiveAttendees(ctx, eventID)
	if err != nil {
		return models.EventReminderStatus{}, err
	}
	rows, err := r.queryContext(ctx, `
		SELECT kind,
		       count(*) FILTER (WHERE status = 'pending'),
		       count(*) FILTER (WHERE status = 'processing'),
		       count(*) FILTER (WHERE status = 'sent'),
		       count(*) FILTER (WHERE status = 'failed')
		FROM email_jobs
		WHERE event_id = $1
		  AND kind IN ($2, $3)
		GROUP BY kind`, eventID, emailqueue.KindReminderH1, emailqueue.KindReminderSoon)
	if err != nil {
		return models.EventReminderStatus{}, err
	}
	defer rows.Close()

	byKind := make(map[string]*models.ReminderStatusItem, len(eventcomms.ReminderKinds))
	items := make([]models.ReminderStatusItem, 0, len(eventcomms.ReminderKinds))
	for _, kind := range eventcomms.ReminderKinds {
		item := models.ReminderStatusItem{
			Kind:  kind,
			Label: eventcomms.ReminderLabel(kind),
		}
		if scheduled, err := eventcomms.ReminderTimeForKind(startsAt, timezone, kind); err == nil {
			t := scheduled
			item.ScheduledAt = &t
		}
		items = append(items, item)
	}
	for i := range items {
		byKind[items[i].Kind] = &items[i]
	}

	for rows.Next() {
		var kind string
		var pending, processing, sent, failed int
		if err := rows.Scan(&kind, &pending, &processing, &sent, &failed); err != nil {
			return models.EventReminderStatus{}, err
		}
		item, ok := byKind[kind]
		if !ok {
			continue
		}
		item.Pending = pending
		item.Processing = processing
		item.Sent = sent
		item.Failed = failed
	}
	if err := rows.Err(); err != nil {
		return models.EventReminderStatus{}, err
	}

	return models.EventReminderStatus{
		EventID:         eventID,
		StartsAt:        startsAt,
		Timezone:        timezone,
		ActiveAttendees: active,
		Reminders:       items,
	}, nil
}
