package repositories

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"

	"eventin/internal/lib/whatsapp"
)

type WhatsAppTemplateRecord struct {
	Body      string
	UpdatedAt time.Time
}

type WhatsAppTemplateRepository struct{ BaseRepository }

// GetDefault returns the global custom default template, or nil if none is saved.
func (r *WhatsAppTemplateRepository) GetDefault(ctx context.Context) (*WhatsAppTemplateRecord, error) {
	var rec WhatsAppTemplateRecord
	err := r.queryRowContext(ctx, `
		SELECT body, updated_at
		FROM whatsapp_templates
		WHERE event_id IS NULL
		LIMIT 1`).Scan(&rec.Body, &rec.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &rec, nil
}

// SaveDefault upserts the global default WhatsApp template.
func (r *WhatsAppTemplateRepository) SaveDefault(ctx context.Context, body string, updatedBy uuid.UUID) (WhatsAppTemplateRecord, error) {
	var rec WhatsAppTemplateRecord
	err := r.queryRowContext(ctx, `
		INSERT INTO whatsapp_templates (event_id, body, updated_by, updated_at)
		VALUES (NULL, $1, $2, now())
		ON CONFLICT ((true)) WHERE event_id IS NULL
		DO UPDATE SET
			body = EXCLUDED.body,
			updated_by = EXCLUDED.updated_by,
			updated_at = now()
		RETURNING body, updated_at`,
		body, nullableUUID(updatedBy)).Scan(&rec.Body, &rec.UpdatedAt)
	return rec, err
}

// GetEvent returns the custom template for an event, or nil if it uses the default.
func (r *WhatsAppTemplateRepository) GetEvent(ctx context.Context, eventID uuid.UUID) (*WhatsAppTemplateRecord, error) {
	var rec WhatsAppTemplateRecord
	err := r.queryRowContext(ctx, `
		SELECT body, updated_at
		FROM whatsapp_templates
		WHERE event_id = $1
		LIMIT 1`, eventID).Scan(&rec.Body, &rec.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &rec, nil
}

// SaveEvent upserts the custom template for a specific event.
func (r *WhatsAppTemplateRepository) SaveEvent(ctx context.Context, eventID uuid.UUID, body string, updatedBy uuid.UUID) (WhatsAppTemplateRecord, error) {
	var rec WhatsAppTemplateRecord
	err := r.queryRowContext(ctx, `
		INSERT INTO whatsapp_templates (event_id, body, updated_by, updated_at)
		VALUES ($1, $2, $3, now())
		ON CONFLICT (event_id) WHERE event_id IS NOT NULL
		DO UPDATE SET
			body = EXCLUDED.body,
			updated_by = EXCLUDED.updated_by,
			updated_at = now()
		RETURNING body, updated_at`,
		eventID, body, nullableUUID(updatedBy)).Scan(&rec.Body, &rec.UpdatedAt)
	return rec, err
}

// DeleteEvent removes an event-level override so it falls back to the default template.
func (r *WhatsAppTemplateRepository) DeleteEvent(ctx context.Context, eventID uuid.UUID) error {
	_, err := r.execContext(ctx, `DELETE FROM whatsapp_templates WHERE event_id = $1`, eventID)
	return err
}

// DeleteDefault removes the global default override so the built-in template is used.
func (r *WhatsAppTemplateRepository) DeleteDefault(ctx context.Context) error {
	_, err := r.execContext(ctx, `DELETE FROM whatsapp_templates WHERE event_id IS NULL`)
	return err
}

// EffectiveBody resolves the template body in order: event override -> global default -> built-in default.
func (r *WhatsAppTemplateRepository) EffectiveBody(ctx context.Context, eventID uuid.UUID) (string, error) {
	if eventID != uuid.Nil {
		ev, err := r.GetEvent(ctx, eventID)
		if err != nil {
			return "", err
		}
		if ev != nil {
			return ev.Body, nil
		}
	}
	def, err := r.GetDefault(ctx)
	if err != nil {
		return "", err
	}
	if def != nil {
		return def.Body, nil
	}
	return whatsapp.DefaultTemplate, nil
}

func nullableUUID(id uuid.UUID) any {
	if id == uuid.Nil {
		return nil
	}
	return id
}
