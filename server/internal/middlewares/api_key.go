package middlewares

import (
	"net/http"
	"slices"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"eventin/internal/lib"
	"eventin/internal/lib/apikey"
	"eventin/internal/lib/apperr"
	"eventin/internal/lib/permission"
)

// HeaderAPIKey carries an integration key ("evk_...").
const HeaderAPIKey = "X-API-Key"

// errInvalidAPIKey is the single 401 message returned for every malformed,
// unknown, revoked, expired, or orphaned API key.
var errInvalidAPIKey = apperr.New(apperr.KindUnauthorized, "Kunci API tidak valid, kedaluwarsa, atau dicabut.")

// AuthorizationOrKey accepts an X-API-Key header on routes that opt in to key
// auth, or falls back to Authorization when the header is absent. When the
// header is present (even empty or malformed), it never falls back to session
// or bearer credentials.
//
// A key's effective permissions are the intersection of its allowed scopes
// and its creator's current permissions, with IsSuperuser always false.
func (m *Middlewares) AuthorizationOrKey(keyScopes ...string) fiber.Handler {
	return func(c fiber.Ctx) error {
		if !hasAPIKeyHeader(c) {
			return m.Authorization(c)
		}
		return m.authorizeAPIKey(c, keyScopes)
	}
}

// RequireAPIKey accepts only X-API-Key and always rejects session cookies,
// bearer tokens, and anonymous requests with 401.
func (m *Middlewares) RequireAPIKey(keyScopes ...string) fiber.Handler {
	return func(c fiber.Ctx) error {
		if !hasAPIKeyHeader(c) {
			return errInvalidAPIKey
		}
		return m.authorizeAPIKey(c, keyScopes)
	}
}

func hasAPIKeyHeader(c fiber.Ctx) bool {
	return c.Request().Header.Peek(HeaderAPIKey) != nil
}

func (m *Middlewares) authorizeAPIKey(c fiber.Ctx, keyScopes []string) error {
	raw := c.Get(HeaderAPIKey)
	if !apikey.WellFormed(raw) {
		return errInvalidAPIKey
	}

	key, err := m.app.Repositories.APIKey.FindByHash(c.Context(), apikey.Hash(raw))
	if err != nil {
		return mapAPIKeyLookupErr(err)
	}

	now := time.Now()
	if key.Problem(now) != "" || key.CreatedBy == nil {
		return errInvalidAPIKey
	}

	creator, err := m.app.Repositories.Access.Load(c.Context(), *key.CreatedBy)
	if err != nil {
		return mapAPIKeyLookupErr(err)
	}
	if creator.Disabled {
		return errAccountDisabled
	}

	restricted := creator.Restrict(allowedKeyScopes(key.Scopes))
	if !restricted.HasAll(keyScopes...) {
		return apperr.ErrForbidden
	}

	lib.ContextSetUID(c, *key.CreatedBy)
	lib.ContextSetAccess(c, restricted)
	lib.ContextSetAPIKeyID(c, key.ID)

	if err := m.touchAPIKeyIfStale(c, key.ID, key.LastUsedAt, now); err != nil {
		return err
	}
	return c.Next()
}

func (m *Middlewares) touchAPIKeyIfStale(c fiber.Ctx, id uuid.UUID, lastUsedAt *time.Time, now time.Time) error {
	if lastUsedAt != nil && now.Sub(*lastUsedAt) < time.Minute {
		return nil
	}
	return m.app.Repositories.APIKey.Touch(c.Context(), id)
}

// mapAPIKeyLookupErr turns only not-found into errInvalidAPIKey; database and
// other internal failures propagate as-is (500).
func mapAPIKeyLookupErr(err error) error {
	if status, _ := apperr.From(err); status == http.StatusNotFound {
		return errInvalidAPIKey
	}
	return err
}

// allowedKeyScopes drops any scope outside permission.KeyScopes as defense in
// depth (for example if a database row was edited to include settings.manage).
func allowedKeyScopes(scopes []string) []string {
	out := make([]string, 0, len(scopes))
	for _, s := range scopes {
		if slices.Contains(permission.KeyScopes, s) {
			out = append(out, s)
		}
	}
	return out
}

// APIKeyID returns the id of the key AuthorizationOrKey admitted.
func APIKeyID(c fiber.Ctx) (uuid.UUID, bool) {
	return lib.ContextGetAPIKeyID(c)
}
