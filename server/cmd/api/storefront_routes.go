package main

import (
	"time"

	"github.com/gofiber/fiber/v3"

	"eventin/internal/handlers"
	"eventin/internal/lib/permission"
	"eventin/internal/middlewares"
)

const (
	storefrontWriteRateLimit   = 20
	storefrontPublishRateLimit = 10
)

// registerStorefrontRoutes mounts storefront management routes under
// /api/v1/storefront for both signed-in sessions and scoped API keys.
func registerStorefrontRoutes(v1 fiber.Router, h *handlers.Handlers, m *middlewares.Middlewares) {
	sf := v1.Group("/storefront")
	editAuth := m.AuthorizationOrKey(permission.StorefrontEdit)
	publishAuth := m.AuthorizationOrKey(permission.StorefrontPublish)
	canEdit := m.RequirePermission(permission.StorefrontEdit)
	canPublish := m.RequirePermission(permission.StorefrontPublish)

	// Separate 20/min per-key buckets by design: storefront writes share one
	// budget here, preview link minting has its own budget, and PUT /organizer
	// has its own budget so previewing or editing identity never starves draft
	// writes (combined ceiling: 60/min per key).
	writeLimit := middlewares.APIKeyRateLimit(storefrontWriteRateLimit, time.Minute)
	// Publish and rollback share one hourly API key budget.
	publishLimit := middlewares.APIKeyRateLimit(storefrontPublishRateLimit, time.Hour)

	sf.Get("/", editAuth, canEdit, h.Storefront.Get)
	sf.Patch("/draft", editAuth, canEdit, writeLimit, h.Storefront.PatchDraft)
	sf.Delete("/draft", editAuth, canEdit, writeLimit, h.Storefront.DiscardDraft)
	sf.Post("/publish", publishAuth, canPublish, writeLimit, publishLimit, h.Storefront.Publish)
	sf.Post("/rollback", publishAuth, canPublish, writeLimit, publishLimit, h.Storefront.Rollback)
	sf.Get("/revisions", editAuth, canEdit, h.Storefront.ListRevisions)
	sf.Get("/export", editAuth, canEdit, h.Storefront.Export)
	sf.Post("/import", editAuth, canEdit, writeLimit, h.Storefront.Import)
}
