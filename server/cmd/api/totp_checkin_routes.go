package main

import (
	"github.com/gofiber/fiber/v3"

	"eventin/internal/handlers"
	"eventin/internal/middlewares"
)

// registerTotpCheckinRoutes mounts the rolling TOTP QR and the tokenized
// public check-in links. Event routes check their permission in the handler
// (authorizeEvent); the public scan is authorized by its link token alone.
func registerTotpCheckinRoutes(v1 fiber.Router, h *handlers.Handlers, m *middlewares.Middlewares) {
	idempotent := middlewares.Idempotency()

	v1.Get("/me/tickets/:slug/totp", m.Authorization, h.Event.MemberTicketTOTP)
	v1.Put("/events/:id/totp", m.Authorization, idempotent, h.Event.SetTOTP)
	v1.Post("/events/:id/checkins/totp", m.Authorization, middlewares.ScanRateLimit(), h.Event.CheckInTOTP)

	v1.Get("/events/:id/checkin-links", m.Authorization, h.Event.ListCheckinLinks)
	v1.Post("/events/:id/checkin-links", m.Authorization, idempotent, h.Event.CreateCheckinLink)
	v1.Delete("/events/:id/checkin-links/:linkId", m.Authorization, idempotent, h.Event.RevokeCheckinLink)
	// No ScanRateLimit here: it keys on the signed-in user, which would make
	// every link share one budget; v1's per-IP limiter applies instead.
	v1.Post("/public/checkin-links/:token/scan", h.Event.PublicCheckinScan)
}
