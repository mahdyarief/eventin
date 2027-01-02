package handlers

import (
	"slices"
	"time"

	"github.com/gofiber/fiber/v3"

	"eventin/internal/app"
	"eventin/internal/dtos"
	"eventin/internal/lib"
	"eventin/internal/lib/apikey"
	"eventin/internal/lib/apperr"
	"eventin/internal/lib/permission"
	"eventin/internal/models"
	"eventin/internal/repositories"
)

// apiKeyHandler lets settings managers mint, list and revoke integration keys.
type apiKeyHandler struct {
	app *app.Application
}

func (h *apiKeyHandler) repo() *repositories.APIKeyRepository {
	return &h.app.Repositories.APIKey
}

// List answers GET /admin/api-keys; hashes and raw keys are never listed.
func (h *apiKeyHandler) List(c fiber.Ctx) error {
	keys, err := h.repo().List(c.Context())
	if err != nil {
		return err
	}
	return dtos.List(c, keys, dtos.ListMeta(len(keys), 0, len(keys)))
}

// Create answers POST /admin/api-keys with the raw key, shown this once.
func (h *apiKeyHandler) Create(c fiber.Ctx) error {
	var body dtos.APIKeyCreateBody
	if err := lib.ValidateRequestBody(c, &body); err != nil {
		return err
	}
	scopes, err := validateAPIKeyScopes(body.Scopes)
	if err != nil {
		return err
	}
	if err := validateAPIKeyExpiry(body.ExpiresAt, body.NeverExpires, time.Now()); err != nil {
		return err
	}
	access, meta, err := actor(c)
	if err != nil {
		return err
	}
	if err := permission.CanGrant(access, scopes...); err != nil {
		return err
	}
	generated, err := apikey.Generate()
	if err != nil {
		return err
	}
	var expiresAt *time.Time
	if !body.NeverExpires {
		expiresAt = body.ExpiresAt
	}
	key, err := h.repo().Insert(c.Context(), meta, models.APIKey{
		Name: body.Name, KeyPrefix: generated.Prefix, Scopes: scopes,
		ExpiresAt: expiresAt, CreatedBy: &access.UserID,
	}, generated.Hash)
	if err != nil {
		return err
	}
	return dtos.Created(c, apiKeyCreated{APIKey: key, Key: generated.Raw}, "api key created; store it now, it is not shown again")
}

// Revoke answers DELETE /admin/api-keys/:id; the row stays for the record.
func (h *apiKeyHandler) Revoke(c fiber.Ctx) error {
	id, err := pathID(c, "api key")
	if err != nil {
		return err
	}
	_, meta, err := actor(c)
	if err != nil {
		return err
	}
	if err := h.repo().Revoke(c.Context(), meta, id); err != nil {
		return err
	}
	return dtos.Message(c, fiber.StatusOK, "api key revoked")
}

func validateAPIKeyScopes(raw []string) ([]string, error) {
	if err := dtos.CheckTokens("scopes", raw); err != nil {
		return nil, err
	}
	for _, s := range raw {
		if !slices.Contains(permission.KeyScopes, s) {
			return nil, apperr.New(apperr.KindBadRequest, "scope %q is not allowed for api keys", s)
		}
	}
	return permission.NewSet(raw...).Keys(), nil
}

func validateAPIKeyExpiry(expiresAt *time.Time, neverExpires bool, now time.Time) error {
	if expiresAt == nil && !neverExpires {
		return apperr.New(apperr.KindBadRequest, "expires_at or never_expires is required")
	}
	if expiresAt != nil && neverExpires {
		return apperr.New(apperr.KindBadRequest, "expires_at and never_expires cannot both be set")
	}
	if expiresAt != nil && !expiresAt.After(now) {
		return apperr.New(apperr.KindBadRequest, "expires_at must be in the future")
	}
	if expiresAt != nil && expiresAt.UTC().Year() > 9999 {
		return apperr.New(apperr.KindBadRequest, "expires_at must be a valid timestamp")
	}
	return nil
}

// apiKeyCreated is the only response that carries the raw key.
type apiKeyCreated struct {
	models.APIKey
	Key string `json:"key"`
}
