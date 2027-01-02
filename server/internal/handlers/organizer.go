package handlers

import (
	"strings"
	"unicode/utf8"

	"github.com/gofiber/fiber/v3"

	"eventin/internal/app"
	"eventin/internal/dtos"
	"eventin/internal/lib/apperr"
	"eventin/internal/models"
)

type organizerHandler struct{ app *app.Application }

func (h *organizerHandler) Get(c fiber.Ctx) error {
	profile, err := h.app.Repositories.Organizer.Get(c.Context())
	if err != nil {
		return err
	}
	return dtos.OK(c, profile)
}

func (h *organizerHandler) Save(c fiber.Ctx) error {
	var profile models.Organizer
	if err := readJSON(c, &profile); err != nil {
		return err
	}
	for _, field := range []struct {
		value    *string
		label    string
		min, max int
	}{
		{&profile.AppName, "Nama aplikasi", 1, 60},
		{&profile.Name, "Nama penyelenggara", 1, 120},
		{&profile.Description, "Deskripsi", 0, 500},
		{&profile.Contact, "Kontak", 0, 250},
	} {
		value := strings.TrimSpace(*field.value)
		length := utf8.RuneCountInString(value)
		if length < field.min || length > field.max || strings.ContainsRune(value, 0) {
			return apperr.New(apperr.KindBadRequest, "%s harus berisi %d–%d karakter yang valid.", field.label, field.min, field.max)
		}
		*field.value = value
	}
	meta, err := auditMeta(c)
	if err != nil {
		return err
	}
	saved, err := h.app.Repositories.Organizer.Save(c.Context(), meta, profile)
	if err != nil {
		return err
	}
	return dtos.OK(c, saved)
}
