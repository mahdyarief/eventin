package handlers

import (
	"github.com/gofiber/fiber/v3"

	"eventin/internal/app"
	"eventin/internal/dtos"
	"eventin/internal/lib"
	"eventin/internal/lib/apperr"
	"eventin/internal/repositories"
)

type meHandler struct {
	app *app.Application
}

func (h *meHandler) repo() *repositories.UserRepository {
	return &h.app.Repositories.User
}

// Get returns the signed-in user's profile, including the application role
// Authula itself does not know about.
func (h *meHandler) Get(c fiber.Ctx) error {
	uid, err := lib.ContextGetUID(c)
	if err != nil {
		return apperr.ErrUnauthorized
	}

	user, err := h.repo().GetByID(c.Context(), uid)
	if err != nil {
		return err
	}
	return dtos.Get(c, user)
}

func (h *meHandler) Options(c fiber.Ctx) error {
	return dtos.OK(c, fiber.Map{
		"signup_enabled": h.app.Config.Auth.EmailEnabled(),
		"google_enabled": h.app.Config.Auth.GoogleEnabled(),
	})
}
