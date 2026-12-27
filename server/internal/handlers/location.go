package handlers

import (
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"eventin/internal/app"
	"eventin/internal/dtos"
	"eventin/internal/lib"
	"eventin/internal/lib/apperr"
	"eventin/internal/lib/mapsurl"
	"eventin/internal/models"
	"eventin/internal/repositories"
)

type locationHandler struct {
	app *app.Application
}

func (h *locationHandler) repo() *repositories.LocationRepository {
	return &h.app.Repositories.Location
}

func normalizeLocation(body dtos.LocationBody) (models.Location, error) {
	name := strings.TrimSpace(body.Name)
	address := strings.TrimSpace(body.Address)
	defaultGate := strings.TrimSpace(body.DefaultGate)
	if name == "" || len(name) > 250 {
		return models.Location{}, apperr.New(apperr.KindBadRequest, "Nama lokasi wajib diisi (maksimal 250 karakter).")
	}
	if len(address) > 500 {
		return models.Location{}, apperr.New(apperr.KindBadRequest, "Alamat lokasi maksimal 500 karakter.")
	}
	if len(defaultGate) > 150 {
		return models.Location{}, apperr.New(apperr.KindBadRequest, "Gerbang bawaan maksimal 150 karakter.")
	}
	normalizedURL, err := mapsurl.Normalize(body.MapsURL)
	if err != nil {
		return models.Location{}, apperr.New(apperr.KindBadRequest, "%s", err.Error())
	}
	return models.Location{
		Name:        name,
		Address:     address,
		DefaultGate: defaultGate,
		MapsURL:     normalizedURL,
	}, nil
}

func (h *locationHandler) List(c fiber.Ctx) error {
	var q dtos.ListQuery
	if err := lib.ValidateRequestQuery(c, &q); err != nil {
		return err
	}
	q.Clamp()

	params := listParams(q)
	locations, err := h.repo().List(c.Context(), params)
	if err != nil {
		return err
	}
	total, err := h.repo().Count(c.Context(), params)
	if err != nil {
		return err
	}
	return dtos.List(c, locations, dtos.ListMeta(int(total), q.Offset, q.Limit))
}

func (h *locationHandler) Get(c fiber.Ctx) error {
	id, err := pathID(c, "location")
	if err != nil {
		return err
	}
	location, err := h.repo().Get(c.Context(), id)
	if err != nil {
		return err
	}
	return dtos.Get(c, location)
}

func (h *locationHandler) Create(c fiber.Ctx) error {
	var body dtos.LocationBody
	if err := lib.ValidateRequestBody(c, &body); err != nil {
		return err
	}
	location, err := normalizeLocation(body)
	if err != nil {
		return err
	}
	if location.ID, err = uuid.NewV7(); err != nil {
		return err
	}
	if err := h.repo().Insert(c.Context(), location); err != nil {
		return err
	}
	location, err = h.repo().Get(c.Context(), location.ID)
	if err != nil {
		return err
	}
	return dtos.Created(c, location, "Lokasi ditambahkan.")
}

func (h *locationHandler) Update(c fiber.Ctx) error {
	id, err := pathID(c, "location")
	if err != nil {
		return err
	}
	var body dtos.LocationBody
	if err := lib.ValidateRequestBody(c, &body); err != nil {
		return err
	}
	location, err := normalizeLocation(body)
	if err != nil {
		return err
	}
	location.ID = id
	if err := h.repo().Update(c.Context(), location); err != nil {
		return err
	}
	location, err = h.repo().Get(c.Context(), id)
	if err != nil {
		return err
	}
	return dtos.OK(c, location)
}

func (h *locationHandler) Delete(c fiber.Ctx) error {
	return mutateByID(c, "location", h.repo().Delete, "Lokasi dihapus.")
}

func (h *locationHandler) Restore(c fiber.Ctx) error {
	return mutateByID(c, "location", h.repo().Restore, "Lokasi dipulihkan.")
}

func (h *locationHandler) DeletePermanently(c fiber.Ctx) error {
	return mutateByID(c, "location", h.repo().ForceDelete, "Lokasi dihapus permanen.")
}
