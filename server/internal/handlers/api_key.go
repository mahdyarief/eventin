package handlers

import (
	"time"

	"github.com/gofiber/fiber/v3"

	"eventin/internal/app"
	"eventin/internal/dtos"
	"eventin/internal/lib"
	"eventin/internal/lib/apikey"
	"eventin/internal/lib/apperr"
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
	if err := dtos.CheckTokens("scopes", body.Scopes); err != nil {
		return err
	}
	if body.ExpiresAt != nil && !body.ExpiresAt.After(time.Now()) {
		return apperr.New(apperr.KindBadRequest, "expires_at must be in the future")
	}
	uid, err := lib.ContextGetUID(c)
	if err != nil {
		return apperr.ErrUnauthorized
	}
	generated, err := apikey.Generate()
	if err != nil {
		return err
	}
	key, err := h.repo().Insert(c.Context(), models.APIKey{
		Name: body.Name, KeyPrefix: generated.Prefix, Scopes: body.Scopes,
		ExpiresAt: body.ExpiresAt, CreatedBy: &uid,
	}, generated.Hash)
	if err != nil {
		return err
	}
	return dtos.Created(c, apiKeyCreated{APIKey: key, Key: generated.Raw}, "api key created; store it now, it is not shown again")
}

// Revoke answers DELETE /admin/api-keys/:id; the row stays for the record.
func (h *apiKeyHandler) Revoke(c fiber.Ctx) error {
	return mutateByID(c, "api key", h.repo().Revoke, "api key revoked")
}

// apiKeyCreated is the only response that carries the raw key.
type apiKeyCreated struct {
	models.APIKey
	Key string `json:"key"`
}
