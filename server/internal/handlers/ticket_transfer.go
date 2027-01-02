package handlers

import (
	"github.com/gofiber/fiber/v3"

	"eventin/internal/lib"
	"eventin/internal/lib/apperr"
	"eventin/internal/lib/permission"
	"eventin/internal/models"
	"eventin/internal/repositories"
)

// transferBody is the new holder of a transferred ticket; RegistrationID
// picks one of several tickets a member holds in the same event.
type transferBody struct {
	Name           string `json:"name"`
	Email          string `json:"email"`
	Phone          string `json:"phone"`
	RegistrationID string `json:"registration_id"`
}

func readTransferBody(c fiber.Ctx) (transferBody, models.Registration, error) {
	var body transferBody
	if err := readJSON(c, &body); err != nil {
		return body, models.Registration{}, err
	}
	holder := models.Registration{Name: body.Name, Email: body.Email, Phone: body.Phone}
	return body, holder, validateRegistration(&holder)
}

func auditMeta(c fiber.Ctx) (repositories.AuditMeta, error) {
	uid, err := lib.ContextGetUID(c)
	if err != nil {
		return repositories.AuditMeta{}, apperr.ErrUnauthorized
	}
	meta := repositories.AuditMeta{ActorID: uid, RequestID: lib.RequestID(c)}
	if keyID, ok := lib.ContextGetAPIKeyID(c); ok {
		meta.APIKeyID = &keyID
	}
	return meta, nil
}

// transfer runs a transfer for an already authorized caller and answers
// with the new ticket, emailed to the new holder.
func (h *EventHandler) transfer(c fiber.Ctx, event models.Event, in repositories.TicketTransfer) error {
	meta, err := auditMeta(c)
	if err != nil {
		return err
	}
	ticket := newTicket()
	ticket.Event = event
	in.EventID, in.Token, in.Code, in.Meta = event.ID, ticket.Token, ticket.Code, meta
	guest, err := h.repo().TransferTicket(c.Context(), in)
	if err != nil {
		return err
	}
	return h.respondWithTicket(c, guest, ticket)
}

// TransferAttendee answers POST /events/:id/attendees/:registrationId/transfer.
func (h *EventHandler) TransferAttendee(c fiber.Ctx) error {
	e, err := h.authorizeEvent(c, permission.AttendeesManage)
	if err != nil {
		return err
	}
	regID, err := registrationIDParam(c)
	if err != nil {
		return err
	}
	_, holder, err := readTransferBody(c)
	if err != nil {
		return err
	}
	return h.transfer(c, e, repositories.TicketTransfer{RegistrationID: regID, Holder: holder})
}

// MemberTransfer answers POST /me/tickets/:slug/transfer for the verified
// owner of the ticket.
func (h *EventHandler) MemberTransfer(c fiber.Ctx) error {
	email, err := h.memberEmail(c)
	if err != nil {
		return err
	}
	body, holder, err := readTransferBody(c)
	if err != nil {
		return err
	}
	requested, err := parseOptionalRegistrationID(body.RegistrationID)
	if err != nil {
		return err
	}
	event, err := h.repo().Public(c.Context(), c.Params("slug"))
	if err != nil {
		return err
	}
	regID, err := h.repo().MemberRegistrationID(c.Context(), event.ID, email, requested)
	if err != nil {
		return err
	}
	return h.transfer(c, event, repositories.TicketTransfer{RegistrationID: regID, OwnerEmail: email, Holder: holder})
}

// RestoreAttendee answers POST /events/:id/attendees/:registrationId/restore.
func (h *EventHandler) RestoreAttendee(c fiber.Ctx) error {
	e, err := h.authorizeEvent(c, permission.AttendeesManage)
	if err != nil {
		return err
	}
	regID, err := registrationIDParam(c)
	if err != nil {
		return err
	}
	meta, err := auditMeta(c)
	if err != nil {
		return err
	}
	ticket := newTicket()
	ticket.Event = e
	guest, err := h.repo().RestoreTicket(c.Context(), meta, e.ID, regID, ticket.Token, ticket.Code)
	if err != nil {
		return err
	}
	return h.respondWithTicket(c, guest, ticket)
}
