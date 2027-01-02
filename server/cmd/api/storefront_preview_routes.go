package main

import (
	"github.com/gofiber/fiber/v3"

	"eventin/internal/handlers"
	"eventin/internal/lib/permission"
	"eventin/internal/middlewares"
)

// registerStorefrontPreviewRoutes mounts storefront preview link creation
// (authenticated, storefront.edit) and public token resolution (no session).
func registerStorefrontPreviewRoutes(v1 fiber.Router, h *handlers.Handlers, m *middlewares.Middlewares) {
	v1.Post("/storefront/revisions/:number/preview", m.Authorization, m.RequirePermission(permission.StorefrontEdit), h.Storefront.CreatePreview)
	v1.Post("/storefront/preview", h.Storefront.Preview)
}
