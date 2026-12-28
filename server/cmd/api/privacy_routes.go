package main

import (
	"github.com/gofiber/fiber/v3"

	"eventin/internal/handlers"
	"eventin/internal/middlewares"
)

// registerPrivacyRoutes mounts the signed-in user's UU PDP data rights.
func registerPrivacyRoutes(v1 fiber.Router, h *handlers.Handlers, m *middlewares.Middlewares) {
	v1.Post("/me/delete-account", m.Authorization, h.Privacy.DeleteAccount)
}
