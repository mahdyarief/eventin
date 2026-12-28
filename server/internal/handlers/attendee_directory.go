package handlers

import (
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"eventin/internal/dtos"
	"eventin/internal/lib/apperr"
	"eventin/internal/lib/permission"
	"eventin/internal/models"
	"eventin/internal/repositories"
)

const (
	defaultDirectoryLimit = 50
	maxDirectoryLimit     = 200
)

func parseDirectoryPagination(limitRaw, offsetRaw string) (int, int, error) {
	limit := defaultDirectoryLimit
	if strings.TrimSpace(limitRaw) != "" {
		parsed, err := strconv.Atoi(strings.TrimSpace(limitRaw))
		if err != nil || parsed < 1 {
			return 0, 0, apperr.New(apperr.KindBadRequest, "Parameter limit tidak valid.")
		}
		if parsed > maxDirectoryLimit {
			parsed = maxDirectoryLimit
		}
		limit = parsed
	}

	offset := 0
	if strings.TrimSpace(offsetRaw) != "" {
		parsed, err := strconv.Atoi(strings.TrimSpace(offsetRaw))
		if err != nil || parsed < 0 {
			return 0, 0, apperr.New(apperr.KindBadRequest, "Parameter offset tidak valid.")
		}
		offset = parsed
	}

	return limit, offset, nil
}

func parseDirectoryEventID(raw string) (*uuid.UUID, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil, nil
	}
	id, err := uuid.Parse(trimmed)
	if err != nil || id == uuid.Nil {
		return nil, apperr.New(apperr.KindBadRequest, "ID acara tidak valid.")
	}
	return &id, nil
}

// requireDirectoryAccess lets in managers of any event and holders of global
// attendees.view; allEvents tells the queries to skip event scoping.
func (h *EventHandler) requireDirectoryAccess(c fiber.Ctx) (uid uuid.UUID, allEvents bool, err error) {
	access, err := callerAccess(c)
	if err != nil {
		return uuid.Nil, false, err
	}
	allEvents = access.Has(permission.AttendeesView)
	allowed, err := h.repo().CanManageAnyAttendees(c.Context(), access.UserID, allEvents)
	if err != nil {
		return uuid.Nil, false, err
	}
	if !allowed {
		return uuid.Nil, false, apperr.ErrForbidden
	}
	return access.UserID, allEvents, nil
}

func (h *EventHandler) AttendeeDirectory(c fiber.Ctx) error {
	uid, allEvents, err := h.requireDirectoryAccess(c)
	if err != nil {
		return err
	}
	eventID, err := parseDirectoryEventID(c.Query("event_id"))
	if err != nil {
		return err
	}
	if eventID != nil {
		if _, err := h.authorizeEventID(c, *eventID, permission.AttendeesView); err != nil {
			return err
		}
	}
	limit, offset, err := parseDirectoryPagination(c.Query("limit"), c.Query("offset"))
	if err != nil {
		return err
	}
	items, total, err := h.repo().AttendeeDirectory(c.Context(), uid, repositories.DirectoryFilter{
		Search:  c.Query("q"),
		EventID: eventID,
		Limit:   limit,
		Offset:  offset,
		// Without a global grant the query keeps only events the user manages.
		AllEvents: allEvents,
	})
	if err != nil {
		return err
	}
	c.Set("Cache-Control", "no-store")
	return dtos.OK(c, models.DirectoryAttendeeList{
		Items:  items,
		Total:  total,
		Limit:  limit,
		Offset: offset,
	})
}

func (h *EventHandler) AttendeeHistory(c fiber.Ctx) error {
	uid, allEvents, err := h.requireDirectoryAccess(c)
	if err != nil {
		return err
	}
	email, err := normalizeEmail(c.Query("email"))
	if err != nil {
		return err
	}
	detail, err := h.repo().AttendeeHistory(c.Context(), uid, allEvents, email)
	if err != nil {
		return err
	}
	c.Set("Cache-Control", "no-store")
	return dtos.OK(c, detail)
}
