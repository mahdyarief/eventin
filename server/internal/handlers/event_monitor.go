package handlers

import (
	"github.com/gofiber/fiber/v3"

	"eventin/internal/dtos"
	"eventin/internal/lib/permission"
)

func (h *EventHandler) Monitor(c fiber.Ctx) error {
	e, err := h.authorizeEvent(c, permission.ReportsView)
	if err != nil {
		return err
	}
	monitor, err := h.repo().EventMonitor(c.Context(), e.ID, e.Timezone, e.Capacity)
	if err != nil {
		return err
	}
	c.Set("Cache-Control", "no-store")
	return dtos.OK(c, monitor)
}
