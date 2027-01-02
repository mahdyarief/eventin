package main

import (
	"time"

	"github.com/gofiber/fiber/v3"

	"eventin/internal/handlers"
	"eventin/internal/lib/permission"
	"eventin/internal/middlewares"
)

// registerStorefrontPreviewRoutes mounts storefront preview link creation
// (session or storefront.edit API key, rate-limited per key) and public token
// resolution (no session or key).
func registerStorefrontPreviewRoutes(v1 fiber.Router, h *handlers.Handlers, m *middlewares.Middlewares) {
	v1.Post("/storefront/revisions/:number/preview",
		m.AuthorizationOrKey(permission.StorefrontEdit),
		m.RequirePermission(permission.StorefrontEdit),
		// Dedicated 20/min bucket so preview minting cannot exhaust draft-write budget.
		middlewares.APIKeyRateLimit(storefrontWriteRateLimit, time.Minute),
		h.Storefront.CreatePreview,
	)
	v1.Post("/storefront/preview", h.Storefront.Preview)
}
