package handlers

import (
	"context"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"eventin/internal/app"
	"eventin/internal/dtos"
	"eventin/internal/lib/apperr"
	"eventin/internal/models"
	"eventin/internal/repositories"
)

// PublicSeriesStore abstracts read access for public series routes.
type PublicSeriesStore interface {
	GetPublicBySlug(ctx context.Context, slug string) (models.PublicSeriesDetail, error)
	GetPublicMaterialForOpen(ctx context.Context, slug string, materialID uuid.UUID) (models.MaterialOpenResult, error)
}

// PublicSeriesHandler handles public series pages and public material opening.
type PublicSeriesHandler struct {
	store     PublicSeriesStore
	uploadDir string
}

// NewPublicSeriesHandler constructs a handler wired to the application database.
func NewPublicSeriesHandler(application *app.Application) *PublicSeriesHandler {
	return &PublicSeriesHandler{
		store:     &repositories.PublicSeriesRepository{BaseRepository: repositories.BaseRepository{DB: application.DB}},
		uploadDir: application.Config.App.UploadDir,
	}
}

func parsePortalUUID(raw, label string) (uuid.UUID, error) {
	id, err := uuid.Parse(raw)
	if err != nil || id == uuid.Nil {
		return uuid.Nil, apperr.New(apperr.KindBadRequest, "ID %s tidak valid.", label)
	}
	return id, nil
}

// Detail serves GET /api/v1/public/series/:slug.
func (h *PublicSeriesHandler) Detail(c fiber.Ctx) error {
	detail, err := h.store.GetPublicBySlug(c.Context(), c.Params("slug"))
	if err != nil {
		return err
	}
	return dtos.Get(c, detail)
}

// OpenMaterial serves GET /api/v1/public/series/:slug/materials/:material_id/open.
func (h *PublicSeriesHandler) OpenMaterial(c fiber.Ctx) error {
	materialID, err := parsePortalUUID(c.Params("material_id"), "materi")
	if err != nil {
		return err
	}
	res, err := h.store.GetPublicMaterialForOpen(c.Context(), c.Params("slug"), materialID)
	if err != nil {
		return err
	}
	return streamSeriesMaterial(c, h.uploadDir, res)
}
