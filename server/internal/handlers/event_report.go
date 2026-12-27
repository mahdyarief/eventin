package handlers

import (
	"github.com/gofiber/fiber/v3"

	"eventin/internal/dtos"
)

func (h *EventHandler) Reports(c fiber.Ctx) error {
	e, err := h.managed(c, true)
	if err != nil {
		return err
	}
	report, err := h.repo().EventReport(c.Context(), e.ID, e.Timezone, e.Capacity)
	if err != nil {
		return err
	}
	c.Set("Cache-Control", "no-store")
	return dtos.OK(c, report)
}
