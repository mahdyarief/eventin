package handlers

import (
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"eventin/internal/app"
	"eventin/internal/dtos"
	"eventin/internal/lib"
	"eventin/internal/lib/apperr"
	"eventin/internal/lib/buildinfo"
	"eventin/internal/lib/storefront"
)

type installationHandler struct {
	app *app.Application
}

type installationResponse struct {
	Version                 string      `json:"version"`
	Commit                  string      `json:"commit"`
	StorefrontSchemaVersion *int        `json:"storefront_schema_version"`
	Capabilities            []string    `json:"capabilities"`
	Scopes                  []string    `json:"scopes"`
	KeyExpiresAt            **time.Time `json:"key_expires_at,omitempty"`
}

// Get answers GET /api/v1/installation for any signed-in user or valid API key.
// Sessions omit key_expires_at and report scopes []; keys report effective
// scopes and key_expires_at (null when the key never expires).
func (h *installationHandler) Get(c fiber.Ctx) error {
	access, err := callerAccess(c)
	if err != nil {
		return err
	}
	schemaVersion := storefront.SchemaVersion
	resp := installationResponse{
		Version:                 buildinfo.Version,
		Commit:                  buildinfo.Commit,
		StorefrontSchemaVersion: &schemaVersion,
		Capabilities: []string{
			"events.read",
			"events.write",
			"storefront.theme",
			"storefront.seo",
			"storefront.transfer",
			"site.identity",
		},
		Scopes: []string{},
	}
	keyID, isKey := lib.ContextGetAPIKeyID(c)
	if !isKey {
		return dtos.OK(c, resp)
	}
	resp.Scopes = access.Keys()
	expiresAt, err := h.keyExpiresAt(c, keyID)
	if err != nil {
		return err
	}
	// A non-nil outer pointer ensures encoding/json emits null for never-expiring keys.
	resp.KeyExpiresAt = &expiresAt
	return dtos.OK(c, resp)
}

func (h *installationHandler) keyExpiresAt(c fiber.Ctx, id uuid.UUID) (*time.Time, error) {
	keys, err := h.app.Repositories.APIKey.List(c.Context())
	if err != nil {
		return nil, err
	}
	for _, k := range keys {
		if k.ID == id {
			return k.ExpiresAt, nil
		}
	}
	return nil, apperr.New(apperr.KindUnauthorized, "Kunci API tidak valid, kedaluwarsa, atau dicabut.")
}
