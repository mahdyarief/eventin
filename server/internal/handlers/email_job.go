package handlers

import (
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"eventin/internal/app"
	"eventin/internal/dtos"
	"eventin/internal/lib/apperr"
	"eventin/internal/lib/permission"
	"eventin/internal/models"
)

type emailJobHandler struct{ app *app.Application }

const (
	defaultEmailHistoryLimit = 20
	maxEmailHistoryLimit     = 100
	maxEmailSearchLen        = 120
)

var validEmailJobStatuses = map[string]bool{
	"pending":    true,
	"processing": true,
	"sent":       true,
	"failed":     true,
}

var validEmailJobKinds = map[string]bool{
	"ticket":         true,
	"family_tickets": true,
	"recovery":       true,
	"waitlist_offer": true,
	"rejection":      true,
	"generic":        true,
	"reminder_h1":    true,
	"reminder_soon":  true,
	"announcement":   true,
}

func parseEmailJobHistoryQuery(rawStatus, rawKind, rawEventID, rawSearch, rawLimit, rawOffset string) (models.EmailJobHistoryFilter, error) {
	status := strings.TrimSpace(rawStatus)
	if status != "" && !validEmailJobStatuses[status] {
		return models.EmailJobHistoryFilter{}, apperr.New(apperr.KindBadRequest, "Status antrean email tidak valid.")
	}
	kind := strings.TrimSpace(rawKind)
	if kind != "" && !validEmailJobKinds[kind] {
		return models.EmailJobHistoryFilter{}, apperr.New(apperr.KindBadRequest, "Jenis email tidak valid.")
	}
	search := strings.TrimSpace(rawSearch)
	if len([]rune(search)) > maxEmailSearchLen {
		return models.EmailJobHistoryFilter{}, apperr.New(apperr.KindBadRequest, "Kata kunci pencarian maksimal 120 karakter.")
	}
	limit := defaultEmailHistoryLimit
	if raw := strings.TrimSpace(rawLimit); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 1 || parsed > maxEmailHistoryLimit {
			return models.EmailJobHistoryFilter{}, apperr.New(apperr.KindBadRequest, "Limit harus antara 1 dan 100.")
		}
		limit = parsed
	}
	offset := 0
	if raw := strings.TrimSpace(rawOffset); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 0 {
			return models.EmailJobHistoryFilter{}, apperr.New(apperr.KindBadRequest, "Offset tidak valid.")
		}
		offset = parsed
	}
	filter := models.EmailJobHistoryFilter{
		Status: status,
		Kind:   kind,
		Search: search,
		Limit:  limit,
		Offset: offset,
	}
	if raw := strings.TrimSpace(rawEventID); raw != "" {
		id, err := uuid.Parse(raw)
		if err != nil || id == uuid.Nil {
			return models.EmailJobHistoryFilter{}, apperr.New(apperr.KindBadRequest, "ID acara tidak valid.")
		}
		filter.EventID = &id
	}
	return filter, nil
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
	c.Set("Cache-Control", "no-store")
	return dtos.OK(c, jobs)
}

func (h *emailJobHandler) History(c fiber.Ctx) error {
	access, err := callerAccess(c)
	if err != nil {
		return err
	}
	uid, allJobs := access.UserID, access.Has(permission.ReportsView)
	allowed, err := h.app.Repositories.Event.CanManageAnyAttendees(c.Context(), uid, allJobs)
	if err != nil {
		return err
	}
	if !allowed {
		return apperr.ErrForbidden
	}
	filter, err := parseEmailJobHistoryQuery(
		c.Query("status"),
		c.Query("kind"),
		c.Query("event_id"),
		c.Query("q"),
		c.Query("limit"),
		c.Query("offset"),
	)
	if err != nil {
		return err
	}
	if filter.EventID != nil {
		if _, err := authorizeEventIn(c, &h.app.Repositories.Event, *filter.EventID, permission.ReportsView); err != nil {
			return err
		}
	}
	items, total, err := h.app.Repositories.EmailJob.ListHistory(c.Context(), uid, allJobs, filter)
	if err != nil {
		return err
	}
	c.Set("Cache-Control", "no-store")
	return dtos.OK(c, models.EmailJobHistoryPage{
		Items:  items,
		Total:  total,
		Limit:  filter.Limit,
		Offset: filter.Offset,
	})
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
	event, err := h.authorizeEvent(c, permission.CommsSend)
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
	c.Set("Cache-Control", "no-store")
	return dtos.OK(c, jobs)
}

func (h *EventHandler) RetryEmailJob(c fiber.Ctx) error {
	event, err := h.authorizeEvent(c, permission.CommsSend)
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
