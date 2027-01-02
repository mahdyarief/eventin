package main

import (
	"time"

	"github.com/gofiber/fiber/v3"

	"eventin/internal/handlers"
	"eventin/internal/lib/permission"
	"eventin/internal/middlewares"
)

// registerOrganizerRoutes mounts the site identity: public reads, and writes
// for sessions or API keys that may publish the storefront.
func registerOrganizerRoutes(v1 fiber.Router, h *handlers.Handlers, m *middlewares.Middlewares) {
	canWrite := m.RequireAnyPermission(permission.SettingsManage, permission.StorefrontPublish)
	// Dedicated 20/min bucket for identity updates, separate from storefront revision writes.
	writeLimit := middlewares.APIKeyRateLimit(storefrontWriteRateLimit, time.Minute)
	idempotent := middlewares.Idempotency()

	v1.Get("/media/site/:filename", h.Organizer.ServeImage)
	v1.Get("/organizer", h.Organizer.Get)
	v1.Put("/organizer", m.AuthorizationOrKey(permission.StorefrontPublish), canWrite, writeLimit, idempotent, h.Organizer.Save)
	v1.Post("/organizer/logo", m.AuthorizationOrKey(permission.StorefrontPublish), canWrite, writeLimit, h.Organizer.UploadLogo)
	v1.Delete("/organizer/logo", m.AuthorizationOrKey(permission.StorefrontPublish), canWrite, writeLimit, h.Organizer.DeleteLogo)
	v1.Post("/organizer/icon", m.AuthorizationOrKey(permission.StorefrontPublish), canWrite, writeLimit, h.Organizer.UploadIcon)
	v1.Delete("/organizer/icon", m.AuthorizationOrKey(permission.StorefrontPublish), canWrite, writeLimit, h.Organizer.DeleteIcon)
	v1.Post("/organizer/hero", m.AuthorizationOrKey(permission.StorefrontPublish), canWrite, writeLimit, h.Organizer.UploadHero)
	v1.Put("/organizer/hero", m.AuthorizationOrKey(permission.StorefrontPublish), canWrite, writeLimit, h.Organizer.SetHeroHidden)
	v1.Delete("/organizer/hero", m.AuthorizationOrKey(permission.StorefrontPublish), canWrite, writeLimit, h.Organizer.DeleteHero)
}
