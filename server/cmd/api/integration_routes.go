package main

import (
	"github.com/gofiber/fiber/v3"

	"eventin/internal/handlers"
	"eventin/internal/lib/permission"
	"eventin/internal/middlewares"
)

// registerIntegrationRoutes mounts integration API key and outgoing webhook
// management under /admin, for settings managers only. The guard sits on each
// route: a Group middleware would also apply to every other /admin route.
// The creates skip Idempotency so the one-time key/secret is never cached.
func registerIntegrationRoutes(v1 fiber.Router, h *handlers.Handlers, m *middlewares.Middlewares) {
	idempotent := middlewares.Idempotency()
	admin := v1.Group("/admin", m.Authorization)
	settingsManage := m.RequirePermission(permission.SettingsManage)

	admin.Get("/api-keys", settingsManage, h.APIKey.List)
	admin.Post("/api-keys", settingsManage, h.APIKey.Create)
	admin.Delete("/api-keys/:id", settingsManage, idempotent, h.APIKey.Revoke)

	admin.Get("/webhooks", settingsManage, h.Webhook.List)
	admin.Post("/webhooks", settingsManage, h.Webhook.Create)
	admin.Patch("/webhooks/:id", settingsManage, idempotent, h.Webhook.Update)
	admin.Delete("/webhooks/:id", settingsManage, idempotent, h.Webhook.Delete)
}
