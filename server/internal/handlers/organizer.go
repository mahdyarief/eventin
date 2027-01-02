package handlers

import (
	"strings"
	"unicode/utf8"

	"github.com/gofiber/fiber/v3"

	"eventin/internal/app"
	"eventin/internal/dtos"
	"eventin/internal/lib/apperr"
	"eventin/internal/lib/singleline"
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
		value      *string
		label      string
		min, max   int
		singleLine bool
	}{
		{&profile.AppName, "Nama aplikasi", 1, 60, true},
		{&profile.Name, "Nama penyelenggara", 1, 120, true},
		{&profile.Description, "Deskripsi", 0, 500, false},
		{&profile.Contact, "Kontak", 0, 250, false},
	} {
		value := strings.TrimSpace(*field.value)
		// Both names go into email subjects and the sender name.
		if field.singleLine && !singleline.Valid(value) {
			return apperr.New(apperr.KindBadRequest, "%s tidak boleh memuat baris baru atau karakter kontrol.", field.label)
		}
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
