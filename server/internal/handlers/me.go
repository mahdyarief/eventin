package handlers

import (
	"github.com/gofiber/fiber/v3"

	"eventin/internal/app"
	"eventin/internal/dtos"
	"eventin/internal/lib"
	"eventin/internal/lib/apperr"
	"eventin/internal/models"
	"eventin/internal/repositories"
)

type meHandler struct {
	app *app.Application
}

func (h *meHandler) repo() *repositories.UserRepository {
	return &h.app.Repositories.User
}

// meResponse keeps the legacy role and can_manage fields and adds the RBAC
// role and global permissions, which the web app uses only to gate its views.
type meResponse struct {
	models.User
	RoleName    string   `json:"role_name"`
	IsSuperuser bool     `json:"is_superuser"`
	Permissions []string `json:"permissions"`
}

// Get returns the signed-in user's profile, including the application role
// and permissions Authula itself does not know about.
func (h *meHandler) Get(c fiber.Ctx) error {
	uid, err := lib.ContextGetUID(c)
	if err != nil {
		return apperr.ErrUnauthorized
	}

	user, err := h.repo().GetByID(c.Context(), uid)
	if err != nil {
		return err
	}

	// Authorization loaded and stored it for this request.
	access, _ := lib.ContextGetAccess(c)
	return dtos.Get(c, meResponse{
		User:        user,
		RoleName:    access.RoleName,
		IsSuperuser: access.IsSuperuser,
		Permissions: access.Keys(),
	})
}

func (h *meHandler) Options(c fiber.Ctx) error {
	return dtos.OK(c, fiber.Map{
		"signup_enabled": h.app.Config.Auth.EmailEnabled(),
		"google_enabled": h.app.Config.Auth.GoogleEnabled(),
	})
}
