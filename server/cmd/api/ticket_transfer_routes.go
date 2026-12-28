package main

import (
	"github.com/gofiber/fiber/v3"

	"eventin/internal/handlers"
	"eventin/internal/middlewares"
)

// registerTicketTransferRoutes mounts ticket transfer and restore. The
// handlers check attendees.manage in the event, or ticket ownership by the
// member's verified email.
func registerTicketTransferRoutes(v1 fiber.Router, h *handlers.Handlers, m *middlewares.Middlewares) {
	idempotent := middlewares.Idempotency()
	v1.Post("/me/tickets/:slug/transfer", m.Authorization, idempotent, h.Event.MemberTransfer)
	v1.Post("/events/:id/attendees/:registrationId/transfer", m.Authorization, idempotent, h.Event.TransferAttendee)
	v1.Post("/events/:id/attendees/:registrationId/restore", m.Authorization, idempotent, h.Event.RestoreAttendee)
}
