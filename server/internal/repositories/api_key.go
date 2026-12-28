package repositories

import (
	"context"

	"github.com/google/uuid"
	"github.com/lib/pq"

	"eventin/internal/models"
)

// APIKeyRepository stores integration API keys by their SHA-256 hash.
type APIKeyRepository struct {
	BaseRepository
}

const apiKeyColumns = `id, name, key_prefix, scopes, last_used_at, expires_at, revoked_at, created_by, created_at`

func scanAPIKey(row rowScanner) (models.APIKey, error) {
	var k models.APIKey
	err := row.Scan(&k.ID, &k.Name, &k.KeyPrefix, pq.Array(&k.Scopes), &k.LastUsedAt,
		&k.ExpiresAt, &k.RevokedAt, &k.CreatedBy, &k.CreatedAt)
	return k, translateNotFound("api_keys", err)
}

// Insert stores a new key under keyHash and returns the saved row.
func (r *APIKeyRepository) Insert(ctx context.Context, k models.APIKey, keyHash string) (models.APIKey, error) {
	return scanAPIKey(r.queryRowContext(ctx, `
		INSERT INTO api_keys (name, key_prefix, key_hash, scopes, expires_at, created_by)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING `+apiKeyColumns,
		k.Name, k.KeyPrefix, keyHash, pq.Array(k.Scopes), k.ExpiresAt, k.CreatedBy))
}

// List returns every key, newest first; an admin screen holds few of them.
func (r *APIKeyRepository) List(ctx context.Context) ([]models.APIKey, error) {
	rows, err := r.queryContext(ctx, `SELECT `+apiKeyColumns+` FROM api_keys ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	return collectRows(rows, scanAPIKey)
}

// Revoke stamps revoked_at once; revoking a revoked or unknown key is a 404.
func (r *APIKeyRepository) Revoke(ctx context.Context, id uuid.UUID) error {
	res, err := r.execContext(ctx, `UPDATE api_keys SET revoked_at = now() WHERE id = $1 AND revoked_at IS NULL`, id)
	if err != nil {
		return err
	}
	return requireAffected(res, "api key")
}

// FindByHash returns the key whose hash matches, revoked or not; the caller
// decides with models.APIKey.Problem.
func (r *APIKeyRepository) FindByHash(ctx context.Context, keyHash string) (models.APIKey, error) {
	return scanAPIKey(r.queryRowContext(ctx, `SELECT `+apiKeyColumns+` FROM api_keys WHERE key_hash = $1`, keyHash))
}

// Touch records that the key was just used.
func (r *APIKeyRepository) Touch(ctx context.Context, id uuid.UUID) error {
	_, err := r.execContext(ctx, `UPDATE api_keys SET last_used_at = now() WHERE id = $1`, id)
	return err
}
