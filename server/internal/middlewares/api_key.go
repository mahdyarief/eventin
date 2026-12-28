package middlewares

import (
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"eventin/internal/lib/apikey"
	"eventin/internal/lib/apperr"
)

// HeaderAPIKey carries an integration key ("evk_...").
const HeaderAPIKey = "X-API-Key"

// apiKeyIDLocal holds the authenticated key's id for handlers.
const apiKeyIDLocal = "api_key_id"

// AuthenticateAPIKey admits a request carrying a live (not revoked, not
// expired) integration key that holds every scope in required, and records
// its use. Routes opt in to it explicitly; it does not set a user.
func (m *Middlewares) AuthenticateAPIKey(required ...string) fiber.Handler {
	return func(c fiber.Ctx) error {
		raw := c.Get(HeaderAPIKey)
		if !apikey.WellFormed(raw) {
			return apperr.ErrUnauthorized
		}
		key, err := m.app.Repositories.APIKey.FindByHash(c.Context(), apikey.Hash(raw))
		if err != nil {
			return apperr.ErrUnauthorized
		}
		if problem := key.Problem(time.Now(), required...); problem != "" {
			return apperr.New(apperr.KindForbidden, "api key %s", problem)
		}
		if err := m.app.Repositories.APIKey.Touch(c.Context(), key.ID); err != nil {
			return err
		}
		c.Locals(apiKeyIDLocal, key.ID)
		return c.Next()
	}
}

// APIKeyID returns the id of the key AuthenticateAPIKey admitted.
func APIKeyID(c fiber.Ctx) (uuid.UUID, bool) {
	id, ok := c.Locals(apiKeyIDLocal).(uuid.UUID)
	return id, ok
}
