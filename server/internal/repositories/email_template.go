package repositories

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"

	"eventin/internal/lib/emailtpl"
)

type EmailTemplateRecord struct {
	Subject   string
	BodyHTML  string
	UpdatedAt time.Time
}

type EmailTemplateRepository struct{ BaseRepository }

// GetDefault returns the global custom email template, or nil if none is saved.
func (r *EmailTemplateRepository) GetDefault(ctx context.Context) (*EmailTemplateRecord, error) {
	var rec EmailTemplateRecord
	err := r.queryRowContext(ctx, `
		SELECT subject, body_html, updated_at
		FROM email_templates
		WHERE event_id IS NULL
		LIMIT 1`).Scan(&rec.Subject, &rec.BodyHTML, &rec.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &rec, nil
}

// SaveDefault upserts the global default HTML email template.
func (r *EmailTemplateRepository) SaveDefault(ctx context.Context, subject, bodyHTML string, updatedBy uuid.UUID) (EmailTemplateRecord, error) {
	var rec EmailTemplateRecord
	err := r.queryRowContext(ctx, `
		INSERT INTO email_templates (event_id, subject, body_html, updated_by, updated_at)
		VALUES (NULL, $1, $2, $3, now())
		ON CONFLICT ((true)) WHERE event_id IS NULL
		DO UPDATE SET
			subject = EXCLUDED.subject,
			body_html = EXCLUDED.body_html,
			updated_by = EXCLUDED.updated_by,
			updated_at = now()
		RETURNING subject, body_html, updated_at`,
		subject, bodyHTML, nullableUUID(updatedBy)).Scan(&rec.Subject, &rec.BodyHTML, &rec.UpdatedAt)
	return rec, err
}

// GetEvent returns the custom email template for an event, or nil if it inherits the default.
func (r *EmailTemplateRepository) GetEvent(ctx context.Context, eventID uuid.UUID) (*EmailTemplateRecord, error) {
	var rec EmailTemplateRecord
	err := r.queryRowContext(ctx, `
		SELECT subject, body_html, updated_at
		FROM email_templates
		WHERE event_id = $1
		LIMIT 1`, eventID).Scan(&rec.Subject, &rec.BodyHTML, &rec.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &rec, nil
}

// SaveEvent upserts the custom HTML email template for a specific event.
func (r *EmailTemplateRepository) SaveEvent(ctx context.Context, eventID uuid.UUID, subject, bodyHTML string, updatedBy uuid.UUID) (EmailTemplateRecord, error) {
	var rec EmailTemplateRecord
	err := r.queryRowContext(ctx, `
		INSERT INTO email_templates (event_id, subject, body_html, updated_by, updated_at)
		VALUES ($1, $2, $3, $4, now())
		ON CONFLICT (event_id) WHERE event_id IS NOT NULL
		DO UPDATE SET
			subject = EXCLUDED.subject,
			body_html = EXCLUDED.body_html,
			updated_by = EXCLUDED.updated_by,
			updated_at = now()
		RETURNING subject, body_html, updated_at`,
		eventID, subject, bodyHTML, nullableUUID(updatedBy)).Scan(&rec.Subject, &rec.BodyHTML, &rec.UpdatedAt)
	return rec, err
}

// DeleteEvent removes an event-level override so it falls back to the default template.
func (r *EmailTemplateRepository) DeleteEvent(ctx context.Context, eventID uuid.UUID) error {
	_, err := r.execContext(ctx, `DELETE FROM email_templates WHERE event_id = $1`, eventID)
	return err
}

// DeleteDefault removes the global default override so the built-in template is used.
func (r *EmailTemplateRepository) DeleteDefault(ctx context.Context) error {
	_, err := r.execContext(ctx, `DELETE FROM email_templates WHERE event_id IS NULL`)
	return err
}

// Effective resolves the template in order: event override -> global default -> built-in default.
func (r *EmailTemplateRepository) Effective(ctx context.Context, eventID uuid.UUID) (subject, bodyHTML string, err error) {
	if eventID != uuid.Nil {
		ev, err := r.GetEvent(ctx, eventID)
		if err != nil {
			return "", "", err
		}
		if ev != nil {
			return ev.Subject, ev.BodyHTML, nil
		}
	}
	def, err := r.GetDefault(ctx)
	if err != nil {
		return "", "", err
	}
	if def != nil {
		return def.Subject, def.BodyHTML, nil
	}
	return emailtpl.DefaultSubject, emailtpl.DefaultBodyHTML, nil
}
