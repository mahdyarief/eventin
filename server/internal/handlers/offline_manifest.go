package handlers

import (
	"github.com/gofiber/fiber/v3"

	"eventin/internal/dtos"
	"eventin/internal/lib/permission"
)

// OfflineManifest returns the hashed ticket list a scanner caches before it
// loses its connection. The server stays the source of truth: offline
// answers are provisional until the queued scan syncs.
func (h *EventHandler) OfflineManifest(c fiber.Ctx) error {
	event, err := h.authorizeEvent(c, permission.CheckinScan)
	if err != nil {
		return err
	}
	manifest, err := h.repo().OfflineManifest(c.Context(), event.ID)
	if err != nil {
		return err
	}
	c.Set("Cache-Control", "no-store")
	return dtos.OK(c, manifest)
}
