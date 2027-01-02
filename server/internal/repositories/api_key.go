package repositories

import (
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"

	"eventin/internal/models"
)

// APIKeyRepository stores integration API keys by their SHA-256 hash.
type APIKeyRepository struct {
	BaseRepository
}

const apiKeySelect = `
	SELECT k.id, k.name, k.key_prefix, k.scopes, k.last_used_at, k.expires_at, k.revoked_at,
	       k.created_by, u.name, k.created_at
	FROM api_keys k
	LEFT JOIN users u ON u.id = k.created_by`

const apiKeyReturning = `
	RETURNING id, name, key_prefix, scopes, last_used_at, expires_at, revoked_at,
	          created_by, (SELECT name FROM users WHERE id = created_by), created_at`

func scanAPIKey(row rowScanner) (models.APIKey, error) {
	var k models.APIKey
	err := row.Scan(&k.ID, &k.Name, &k.KeyPrefix, pq.Array(&k.Scopes), &k.LastUsedAt,
		&k.ExpiresAt, &k.RevokedAt, &k.CreatedBy, &k.CreatedByName, &k.CreatedAt)
	return k, translateNotFound("api_keys", err)
}

// apiKeyAuditSnapshot records key metadata in access_audit_logs without ever
// storing the raw key or its hash.
type apiKeyAuditSnapshot struct {
	Name         string     `json:"name"`
	KeyPrefix    string     `json:"key_prefix"`
	Scopes       []string   `json:"scopes"`
	ExpiresAt    *time.Time `json:"expires_at"`
	NeverExpires bool       `json:"never_expires"`
	RevokedAt    *time.Time `json:"revoked_at,omitempty"`
}

func newAPIKeyAuditSnapshot(k models.APIKey) apiKeyAuditSnapshot {
	return apiKeyAuditSnapshot{
		Name:         k.Name,
		KeyPrefix:    k.KeyPrefix,
		Scopes:       k.Scopes,
		ExpiresAt:    k.ExpiresAt,
		NeverExpires: k.ExpiresAt == nil,
		RevokedAt:    k.RevokedAt,
	}
}

// Insert stores a new key under keyHash and audits the creation in the same
// transaction.
func (r *APIKeyRepository) Insert(ctx context.Context, meta AuditMeta, k models.APIKey, keyHash string) (models.APIKey, error) {
	var saved models.APIKey
	err := r.inTx(ctx, func(tx *sql.Tx) error {
		var err error
		saved, err = scanAPIKey(tx.QueryRowContext(ctx, `
			INSERT INTO api_keys (name, key_prefix, key_hash, scopes, expires_at, created_by)
			VALUES ($1, $2, $3, $4, $5, $6)`+apiKeyReturning,
			k.Name, k.KeyPrefix, keyHash, pq.Array(k.Scopes), k.ExpiresAt, k.CreatedBy))
		if err != nil {
			return err
		}
		return insertAudit(ctx, tx, meta, auditAPIKeyCreate, auditTargetAPIKey, saved.ID,
			nil, newAPIKeyAuditSnapshot(saved))
	})
	return saved, err
}

// List returns every key, newest first; an admin screen holds few of them.
func (r *APIKeyRepository) List(ctx context.Context) ([]models.APIKey, error) {
	rows, err := r.queryContext(ctx, apiKeySelect+` ORDER BY k.created_at DESC`)
	if err != nil {
		return nil, err
	}
	return collectRows(rows, scanAPIKey)
}

// Revoke stamps revoked_at once and audits the revocation in the same
// transaction; revoking a revoked or unknown key is a 404.
func (r *APIKeyRepository) Revoke(ctx context.Context, meta AuditMeta, id uuid.UUID) error {
	return r.inTx(ctx, func(tx *sql.Tx) error {
		k, err := scanAPIKey(tx.QueryRowContext(ctx, `
			UPDATE api_keys SET revoked_at = now()
			WHERE id = $1 AND revoked_at IS NULL`+apiKeyReturning, id))
		if err != nil {
			return err
		}
		before := newAPIKeyAuditSnapshot(k)
		before.RevokedAt = nil
		after := newAPIKeyAuditSnapshot(k)
		return insertAudit(ctx, tx, meta, auditAPIKeyRevoke, auditTargetAPIKey, k.ID, before, after)
	})
}

// FindByHash returns the key whose hash matches, revoked or not; the caller
// decides with models.APIKey.Problem.
func (r *APIKeyRepository) FindByHash(ctx context.Context, keyHash string) (models.APIKey, error) {
	return scanAPIKey(r.queryRowContext(ctx, apiKeySelect+` WHERE k.key_hash = $1`, keyHash))
}

// Touch records that the key was used, at most once per minute.
func (r *APIKeyRepository) Touch(ctx context.Context, id uuid.UUID) error {
	_, err := r.execContext(ctx, `
		UPDATE api_keys SET last_used_at = now()
		WHERE id = $1 AND (last_used_at IS NULL OR last_used_at < now() - interval '1 minute')`, id)
	return err
}
