package repositories

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/lib/pq"

	"eventin/internal/lib/ticketcrypto"
	"eventin/internal/lib/webhooks"
	"eventin/internal/models"
)

// WebhookRepository stores outgoing webhooks with their secret encrypted by
// ticketcrypto. It is also the webhooks.Store the dispatcher reads.
type WebhookRepository struct {
	BaseRepository
	cipher *ticketcrypto.Cipher
}

var _ webhooks.Store = (*WebhookRepository)(nil)

const webhookColumns = `id, name, url, events, active, last_status, last_error, last_sent_at, created_by, created_at`

func scanWebhook(row rowScanner) (models.Webhook, error) {
	var w models.Webhook
	err := row.Scan(&w.ID, &w.Name, &w.URL, pq.Array(&w.Events), &w.Active,
		&w.LastStatus, &w.LastError, &w.LastSentAt, &w.CreatedBy, &w.CreatedAt)
	return w, translateNotFound("webhooks", err)
}

// Insert encrypts secret and stores a new webhook.
func (r *WebhookRepository) Insert(ctx context.Context, w models.Webhook, secret string) (models.Webhook, error) {
	if r.cipher == nil {
		return models.Webhook{}, ticketcrypto.ErrMissingKey
	}
	secretEnc, err := r.cipher.Encrypt(secret)
	if err != nil {
		return models.Webhook{}, fmt.Errorf("encrypt webhook secret: %w", err)
	}
	return scanWebhook(r.queryRowContext(ctx, `
		INSERT INTO webhooks (name, url, secret_enc, events, active, created_by)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING `+webhookColumns,
		w.Name, w.URL, secretEnc, pq.Array(w.Events), w.Active, w.CreatedBy))
}

// List returns every webhook, newest first.
func (r *WebhookRepository) List(ctx context.Context) ([]models.Webhook, error) {
	rows, err := r.queryContext(ctx, `SELECT `+webhookColumns+` FROM webhooks ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	return collectRows(rows, scanWebhook)
}

// Get returns one webhook.
func (r *WebhookRepository) Get(ctx context.Context, id uuid.UUID) (models.Webhook, error) {
	return scanWebhook(r.queryRowContext(ctx, `SELECT `+webhookColumns+` FROM webhooks WHERE id = $1`, id))
}

// Update rewrites the editable fields; the secret is never changed here.
func (r *WebhookRepository) Update(ctx context.Context, w models.Webhook) (models.Webhook, error) {
	return scanWebhook(r.queryRowContext(ctx, `
		UPDATE webhooks SET name = $2, url = $3, events = $4, active = $5
		WHERE id = $1
		RETURNING `+webhookColumns,
		w.ID, w.Name, w.URL, pq.Array(w.Events), w.Active))
}

// Delete removes a webhook.
func (r *WebhookRepository) Delete(ctx context.Context, id uuid.UUID) error {
	res, err := r.execContext(ctx, `DELETE FROM webhooks WHERE id = $1`, id)
	if err != nil {
		return err
	}
	return requireAffected(res, "webhook")
}

// ActiveTargets returns the active webhooks subscribed to eventType with
// their secrets decrypted, for webhooks.Dispatcher.
func (r *WebhookRepository) ActiveTargets(ctx context.Context, eventType string) ([]webhooks.Target, error) {
	rows, err := r.queryContext(ctx, `
		SELECT id, url, secret_enc FROM webhooks
		WHERE active AND events @> ARRAY[$1::text]`, eventType)
	if err != nil {
		return nil, err
	}
	targets, err := collectRows(rows, func(row rowScanner) (webhooks.Target, error) {
		var t webhooks.Target
		err := row.Scan(&t.ID, &t.URL, &t.Secret)
		return t, err
	})
	if err != nil {
		return nil, err
	}
	for i := range targets {
		if targets[i].Secret, err = r.cipher.Decrypt(targets[i].Secret); err != nil {
			return nil, fmt.Errorf("decrypt secret of webhook %s: %w", targets[i].ID, err)
		}
	}
	return targets, nil
}

// RecordDelivery stores the outcome of the latest delivery.
func (r *WebhookRepository) RecordDelivery(ctx context.Context, id uuid.UUID, res webhooks.Result) error {
	_, err := r.execContext(ctx, `
		UPDATE webhooks SET last_status = NULLIF($2, 0), last_error = NULLIF($3, ''), last_sent_at = now()
		WHERE id = $1`, id, res.Status, res.Error)
	return err
}
