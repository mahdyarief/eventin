package handlers

import (
	"github.com/gofiber/fiber/v3"

	"eventin/internal/app"
	"eventin/internal/dtos"
	"eventin/internal/lib"
)

// privacyHandler serves the data-subject rights of UU PDP for the signed-in user.
type privacyHandler struct {
	app *app.Application
}

// DeleteAccount answers POST /me/delete-account {confirm_email}: it
// anonymizes the caller's data, then signs the account out everywhere.
func (h *privacyHandler) DeleteAccount(c fiber.Ctx) error {
	var body dtos.DeleteAccountRequest
	if err := lib.ValidateRequestBody(c, &body); err != nil {
		return err
	}
	_, meta, err := actor(c)
	if err != nil {
		return err
	}
	if err := h.app.Repositories.Access.DeleteOwnAccount(c.Context(), meta, body.ConfirmEmail); err != nil {
		return err
	}
	revokeSessions(c, h.app, meta.ActorID.String())
	return dtos.Message(c, fiber.StatusOK, "akun telah dihapus dan data dianonimkan")
}
