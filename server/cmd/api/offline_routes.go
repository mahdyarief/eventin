package main

import (
	"github.com/gofiber/fiber/v3"

	"eventin/internal/handlers"
	"eventin/internal/middlewares"
)

// registerOfflineRoutes mounts the offline check-in endpoints; the handler
// checks checkin.scan in the event (authorizeEvent).
func registerOfflineRoutes(v1 fiber.Router, h *handlers.Handlers, m *middlewares.Middlewares) {
	v1.Get("/events/:id/offline-manifest", m.Authorization, h.Event.OfflineManifest)
}
