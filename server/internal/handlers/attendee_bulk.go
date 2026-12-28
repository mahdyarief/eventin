package handlers

import (
	"errors"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"eventin/internal/dtos"
	"eventin/internal/lib/apperr"
	"eventin/internal/lib/permission"
	"eventin/internal/models"
)

const (
	bulkActionRevoke = "revoke"
	bulkActionResend = "resend"
	maxBulkAttendees = 200
)

type attendeeBulkRequest struct {
	Action          string   `json:"action"`
	RegistrationIDs []string `json:"registration_ids"`
}

func validateBulkRequest(req attendeeBulkRequest) (string, []uuid.UUID, error) {
	action := strings.TrimSpace(strings.ToLower(req.Action))
	if action != bulkActionRevoke && action != bulkActionResend {
		return "", nil, apperr.New(apperr.KindBadRequest, "Tindakan massal tidak valid.")
	}
	if len(req.RegistrationIDs) == 0 {
		return "", nil, apperr.New(apperr.KindBadRequest, "Pilih minimal satu peserta.")
	}
	seen := make(map[uuid.UUID]struct{}, len(req.RegistrationIDs))
	ids := make([]uuid.UUID, 0, len(req.RegistrationIDs))
	for _, raw := range req.RegistrationIDs {
		id, err := uuid.Parse(strings.TrimSpace(raw))
		if err != nil || id == uuid.Nil {
			return "", nil, apperr.New(apperr.KindBadRequest, "Terdapat ID peserta yang tidak valid.")
		}
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}
		ids = append(ids, id)
	}
	if len(ids) > maxBulkAttendees {
		return "", nil, apperr.New(apperr.KindBadRequest, "Maksimal 200 peserta per tindakan massal.")
	}
	return action, ids, nil
}

func bulkErrorReason(err error) string {
	var appErr *apperr.Error
	if errors.As(err, &appErr) {
		return appErr.Message
	}
	return "Gagal memproses peserta ini."
}

func (h *EventHandler) BulkAttendees(c fiber.Ctx) error {
	e, err := h.authorizeEvent(c, permission.AttendeesManage)
	if err != nil {
		return err
	}
	var req attendeeBulkRequest
	if err = readJSON(c, &req); err != nil {
		return err
	}
	action, ids, err := validateBulkRequest(req)
	if err != nil {
		return err
	}

	result := models.AttendeeBulkResult{
		Action: action,
		Total:  len(ids),
		Items:  make([]models.AttendeeBulkItem, 0, len(ids)),
	}
	for _, id := range ids {
		item := h.runBulkItem(c, e, action, id)
		if item.Status == "ok" {
			result.SuccessCount++
		} else {
			result.FailedCount++
		}
		result.Items = append(result.Items, item)
	}

	c.Set("Cache-Control", "no-store")
	return dtos.OK(c, result)
}

func (h *EventHandler) runBulkItem(c fiber.Ctx, e models.Event, action string, id uuid.UUID) models.AttendeeBulkItem {
	if action == bulkActionRevoke {
		attendee, err := h.repo().RevokeAttendee(c.Context(), e.ID, id)
		if err != nil {
			return models.AttendeeBulkItem{ID: id, Status: "failed", Reason: bulkErrorReason(err)}
		}
		return models.AttendeeBulkItem{
			ID:     id,
			Name:   attendee.Name,
			Email:  attendee.Email,
			Status: "ok",
		}
	}

	ticket := newTicket()
	ticket.Event = e
	guest, err := h.repo().RotateAttendeeTicket(c.Context(), e.ID, id, ticket.Token, ticket.Code)
	if err != nil {
		return models.AttendeeBulkItem{ID: id, Status: "failed", Reason: bulkErrorReason(err)}
	}
	ticket.Name = guest.Name
	if err = h.prepareTicket(&ticket); err != nil {
		return models.AttendeeBulkItem{ID: id, Name: guest.Name, Email: guest.Email, Status: "failed", Reason: "Gagal menyiapkan QR tiket baru."}
	}
	emailSent := h.sendTicket(guest.Email, ticket) == nil
	return models.AttendeeBulkItem{
		ID:        id,
		Name:      guest.Name,
		Email:     guest.Email,
		Status:    "ok",
		EmailSent: emailSent,
	}
}
