package main

import (
	"github.com/gofiber/fiber/v3"

	"eventin/internal/handlers"
	"eventin/internal/lib/permission"
	"eventin/internal/middlewares"
)

// registerStorefrontRoutes mounts session-authenticated storefront management
// routes under /api/v1/storefront. API key access is added in a later PR.
func registerStorefrontRoutes(v1 fiber.Router, h *handlers.Handlers, m *middlewares.Middlewares) {
	sf := v1.Group("/storefront", m.Authorization)
	canEdit := m.RequirePermission(permission.StorefrontEdit)
	canPublish := m.RequirePermission(permission.StorefrontPublish)

	sf.Get("/", canEdit, h.Storefront.Get)
	sf.Patch("/draft", canEdit, h.Storefront.PatchDraft)
	sf.Delete("/draft", canEdit, h.Storefront.DiscardDraft)
	sf.Post("/publish", canPublish, h.Storefront.Publish)
	sf.Post("/rollback", canPublish, h.Storefront.Rollback)
	sf.Get("/revisions", canEdit, h.Storefront.ListRevisions)
	sf.Get("/export", canEdit, h.Storefront.Export)
	sf.Post("/import", canEdit, h.Storefront.Import)
}
