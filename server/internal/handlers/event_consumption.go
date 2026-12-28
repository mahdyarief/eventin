package handlers

import (
	"regexp"
	"strings"

	"github.com/gofiber/fiber/v3"

	"eventin/internal/dtos"
	"eventin/internal/lib/apperr"
	"eventin/internal/lib/permission"
	"eventin/internal/models"
)

var consumptionFieldKeyPattern = regexp.MustCompile(`^[a-z][a-z0-9_]{0,63}$`)

func normalizeConsumptionSettings(e *models.Event) error {
	e.ConsumptionFieldKey = strings.TrimSpace(e.ConsumptionFieldKey)
	e.ConsumptionNote = strings.TrimSpace(e.ConsumptionNote)

	if e.ConsumptionPortionsPerPerson == 0 {
		e.ConsumptionPortionsPerPerson = models.MinConsumptionPortions
	}
	if e.ConsumptionPortionsPerPerson < models.MinConsumptionPortions || e.ConsumptionPortionsPerPerson > models.MaxConsumptionPortions {
		return apperr.New(apperr.KindBadRequest, "Jumlah porsi konsumsi per orang harus antara 1 dan 20.")
	}
	if e.ConsumptionFieldKey != "" && !consumptionFieldKeyPattern.MatchString(e.ConsumptionFieldKey) {
		return apperr.New(apperr.KindBadRequest, "Kunci kolom formulir konsumsi tidak valid.")
	}
	if len(e.ConsumptionNote) > models.MaxConsumptionNoteLen {
		return apperr.New(apperr.KindBadRequest, "Catatan konsumsi maksimal 300 karakter.")
	}
	return nil
}

func (h *EventHandler) Consumption(c fiber.Ctx) error {
	e, err := h.authorizeEvent(c, permission.EventsView)
	if err != nil {
		return err
	}
	summary, err := h.repo().EventConsumption(c.Context(), e)
	if err != nil {
		return err
	}
	c.Set("Cache-Control", "no-store")
	return dtos.OK(c, summary)
}
