package handlers

import (
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"eventin/internal/app"
	"eventin/internal/dtos"
	"eventin/internal/lib"
	"eventin/internal/lib/apperr"
	"eventin/internal/models"
	"eventin/internal/repositories"
)

type speakerHandler struct {
	app *app.Application
}

func (h *speakerHandler) repo() *repositories.SpeakerRepository {
	return &h.app.Repositories.Speaker
}

func normalizeSpeaker(body dtos.SpeakerBody) (models.Speaker, error) {
	name := strings.TrimSpace(body.Name)
	title := strings.TrimSpace(body.Title)
	bio := strings.TrimSpace(body.Bio)
	if name == "" || len(name) > 250 {
		return models.Speaker{}, apperr.New(apperr.KindBadRequest, "Nama pemateri wajib diisi (maksimal 250 karakter).")
	}
	if len(title) > 150 {
		return models.Speaker{}, apperr.New(apperr.KindBadRequest, "Gelar pemateri maksimal 150 karakter.")
	}
	if len(bio) > 1000 {
		return models.Speaker{}, apperr.New(apperr.KindBadRequest, "Profil singkat pemateri maksimal 1000 karakter.")
	}
	return models.Speaker{Name: name, Title: title, Bio: bio}, nil
}

func (h *speakerHandler) List(c fiber.Ctx) error {
	var q dtos.ListQuery
	if err := lib.ValidateRequestQuery(c, &q); err != nil {
		return err
	}
	q.Clamp()

	params := listParams(q)
	speakers, err := h.repo().List(c.Context(), params)
	if err != nil {
		return err
	}
	total, err := h.repo().Count(c.Context(), params)
	if err != nil {
		return err
	}
	return dtos.List(c, speakers, dtos.ListMeta(int(total), q.Offset, q.Limit))
}

func (h *speakerHandler) Get(c fiber.Ctx) error {
	id, err := pathID(c, "speaker")
	if err != nil {
		return err
	}
	speaker, err := h.repo().Get(c.Context(), id)
	if err != nil {
		return err
	}
	return dtos.Get(c, speaker)
}

func (h *speakerHandler) Create(c fiber.Ctx) error {
	var body dtos.SpeakerBody
	if err := lib.ValidateRequestBody(c, &body); err != nil {
		return err
	}
	speaker, err := normalizeSpeaker(body)
	if err != nil {
		return err
	}
	if speaker.ID, err = uuid.NewV7(); err != nil {
		return err
	}
	if err := h.repo().Insert(c.Context(), speaker); err != nil {
		return err
	}
	speaker, err = h.repo().Get(c.Context(), speaker.ID)
	if err != nil {
		return err
	}
	return dtos.Created(c, speaker, "Pemateri ditambahkan.")
}

func (h *speakerHandler) Update(c fiber.Ctx) error {
	id, err := pathID(c, "speaker")
	if err != nil {
		return err
	}
	var body dtos.SpeakerBody
	if err := lib.ValidateRequestBody(c, &body); err != nil {
		return err
	}
	speaker, err := normalizeSpeaker(body)
	if err != nil {
		return err
	}
	speaker.ID = id
	if err := h.repo().Update(c.Context(), speaker); err != nil {
		return err
	}
	speaker, err = h.repo().Get(c.Context(), id)
	if err != nil {
		return err
	}
	return dtos.OK(c, speaker)
}

func (h *speakerHandler) Delete(c fiber.Ctx) error {
	return mutateByID(c, "speaker", h.repo().Delete, "Pemateri dihapus.")
}

func (h *speakerHandler) Restore(c fiber.Ctx) error {
	return mutateByID(c, "speaker", h.repo().Restore, "Pemateri dipulihkan.")
}

func (h *speakerHandler) DeletePermanently(c fiber.Ctx) error {
	return mutateByID(c, "speaker", h.repo().ForceDelete, "Pemateri dihapus permanen.")
}
