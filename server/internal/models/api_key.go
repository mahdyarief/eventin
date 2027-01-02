package models

import (
	"slices"
	"time"

	"github.com/google/uuid"
)

// APIKey is an integration key. The raw key and its hash never leave the server.
type APIKey struct {
	ID            uuid.UUID  `json:"id"`
	Name          string     `json:"name"`
	KeyPrefix     string     `json:"key_prefix"`
	Scopes        []string   `json:"scopes"`
	LastUsedAt    *time.Time `json:"last_used_at"`
	ExpiresAt     *time.Time `json:"expires_at"`
	RevokedAt     *time.Time `json:"revoked_at"`
	CreatedBy     *uuid.UUID `json:"created_by"`
	CreatedByName *string    `json:"created_by_name"`
	CreatedAt     time.Time  `json:"created_at"`
}

// APIKeyProblem names why a key may not be used; "" means it may.
type APIKeyProblem string

const (
	APIKeyRevoked      APIKeyProblem = "revoked"
	APIKeyExpired      APIKeyProblem = "expired"
	APIKeyMissingScope APIKeyProblem = "missing_scope"
)

// Problem reports why the key cannot serve a request needing every scope in
// required at now, or "" when it can.
func (k APIKey) Problem(now time.Time, required ...string) APIKeyProblem {
	if k.RevokedAt != nil {
		return APIKeyRevoked
	}
	if k.ExpiresAt != nil && !now.Before(*k.ExpiresAt) {
		return APIKeyExpired
	}
	for _, scope := range required {
		if !slices.Contains(k.Scopes, scope) {
			return APIKeyMissingScope
		}
	}
	return ""
}
