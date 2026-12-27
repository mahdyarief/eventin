package handlers

import (
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"eventin/internal/app"
	"eventin/internal/dtos"
	"eventin/internal/lib/apperr"
	"eventin/internal/models"
)

type emailJobHandler struct{ app *app.Application }

var validEmailJobStatuses = map[string]bool{
	"pending":    true,
	"processing": true,
	"sent":       true,
	"failed":     true,
}

func parseEmailJobFilter(c fiber.Ctx, eventScope *uuid.UUID) (models.EmailJobListFilter, error) {
	status := strings.TrimSpace(c.Query("status"))
	if status != "" && !validEmailJobStatuses[status] {
		return models.EmailJobListFilter{}, apperr.New(apperr.KindBadRequest, "Status antrean email tidak valid.")
	}
	limit := 50
	if raw := strings.TrimSpace(c.Query("limit")); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 1 || parsed > 200 {
			return models.EmailJobListFilter{}, apperr.New(apperr.KindBadRequest, "Limit harus antara 1 dan 200.")
		}
		limit = parsed
	}
	filter := models.EmailJobListFilter{
		EventID: eventScope,
		Status:  status,
		Limit:   limit,
	}
	if eventScope == nil {
		if rawEvent := strings.TrimSpace(c.Query("event_id")); rawEvent != "" {
			id, err := uuid.Parse(rawEvent)
			if err != nil || id == uuid.Nil {
				return models.EmailJobListFilter{}, apperr.New(apperr.KindBadRequest, "ID acara tidak valid.")
			}
			filter.EventID = &id
		}
	}
	return filter, nil
}

func parseJobID(c fiber.Ctx) (uuid.UUID, error) {
	id, err := uuid.Parse(c.Params("jobId"))
	if err != nil || id == uuid.Nil {
		return uuid.Nil, apperr.New(apperr.KindBadRequest, "ID antrean email tidak valid.")
	}
	return id, nil
}

func (h *emailJobHandler) List(c fiber.Ctx) error {
	filter, err := parseEmailJobFilter(c, nil)
	if err != nil {
		return err
	}
	jobs, err := h.app.Repositories.EmailJob.List(c.Context(), filter)
	if err != nil {
		return err
	}
	return dtos.OK(c, jobs)
}

func (h *emailJobHandler) Retry(c fiber.Ctx) error {
	jobID, err := parseJobID(c)
	if err != nil {
		return err
	}
	job, err := h.app.Repositories.EmailJob.Retry(c.Context(), jobID, nil)
	if err != nil {
		return err
	}
	return dtos.OK(c, job)
}

func (h *EventHandler) ListEmailJobs(c fiber.Ctx) error {
	event, err := h.managed(c, true)
	if err != nil {
		return err
	}
	eventID := event.ID
	filter, err := parseEmailJobFilter(c, &eventID)
	if err != nil {
		return err
	}
	jobs, err := h.app.Repositories.EmailJob.List(c.Context(), filter)
	if err != nil {
		return err
	}
	return dtos.OK(c, jobs)
}

func (h *EventHandler) RetryEmailJob(c fiber.Ctx) error {
	event, err := h.managed(c, true)
	if err != nil {
		return err
	}
	jobID, err := parseJobID(c)
	if err != nil {
		return err
	}
	eventID := event.ID
	job, err := h.app.Repositories.EmailJob.Retry(c.Context(), jobID, &eventID)
	if err != nil {
		return err
	}
	return dtos.OK(c, job)
}
