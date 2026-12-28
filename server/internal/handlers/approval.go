package handlers

import (
	"fmt"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/resend/resend-go/v4"

	"eventin/internal/dtos"
	"eventin/internal/lib"
	"eventin/internal/lib/apperr"
	"eventin/internal/lib/permission"
	"eventin/internal/models"
)

func parseApprovalNote(c fiber.Ctx) (string, error) {
	if len(strings.TrimSpace(string(c.Body()))) == 0 {
		return "", nil
	}
	var body models.ApprovalActionRequest
	if err := readJSON(c, &body); err != nil {
		return "", err
	}
	note := strings.TrimSpace(body.Note)
	if len(note) > 500 {
		return "", apperr.New(apperr.KindBadRequest, "Catatan maksimal 500 karakter.")
	}
	return note, nil
}

func (h *EventHandler) sendRejectionEmail(event models.Event, name, email, note string) bool {
	if email == "" {
		return false
	}
	reason := ""
	if note != "" {
		reason = "\nCatatan panitia: " + note
	}
	text := fmt.Sprintf(
		"Assalamu’alaikum %s,\n\nMohon maaf, pendaftaran Anda untuk %s belum dapat disetujui.%s",
		name, event.Title, reason,
	)
	return h.deliver(email, &resend.SendEmailRequest{
		Subject: "Status Pendaftaran — " + event.Title,
		Text:    text,
	}) == nil
}

func (h *EventHandler) ApproveRegistration(c fiber.Ctx) error {
	e, err := h.authorizeEvent(c, permission.AttendeesManage)
	if err != nil {
		return err
	}
	regID, err := registrationIDParam(c)
	if err != nil {
		return err
	}
	userID, err := lib.ContextGetUID(c)
	if err != nil {
		return apperr.ErrUnauthorized
	}
	note, err := parseApprovalNote(c)
	if err != nil {
		return err
	}
	ticket := newTicket()
	ticket.Event = e
	res, err := h.repo().ApproveRegistration(c.Context(), e.ID, regID, userID, note, ticket.Token, ticket.Code)
	if err != nil {
		return err
	}
	ticket.Name = res.GuestName
	ticket.SessionID = res.Assigned.SessionID
	ticket.SessionTitle = res.Assigned.SessionTitle
	ticket.Area = res.Assigned.Area
	ticket.Gate = res.Assigned.Gate
	if res.IssuedNew {
		if err = h.prepareTicket(&ticket); err != nil {
			return err
		}
		ticket.EmailSent = h.sendTicket(res.GuestEmail, ticket) == nil
	}
	c.Set("Cache-Control", "no-store")
	return dtos.OK(c, models.AttendeeTicket{Attendee: res.Attendee, Ticket: ticket})
}

func (h *EventHandler) RejectRegistration(c fiber.Ctx) error {
	e, err := h.authorizeEvent(c, permission.AttendeesManage)
	if err != nil {
		return err
	}
	regID, err := registrationIDParam(c)
	if err != nil {
		return err
	}
	userID, err := lib.ContextGetUID(c)
	if err != nil {
		return apperr.ErrUnauthorized
	}
	note, err := parseApprovalNote(c)
	if err != nil {
		return err
	}
	attendee, err := h.repo().RejectRegistration(c.Context(), e.ID, regID, userID, note)
	if err != nil {
		return err
	}
	_ = h.sendRejectionEmail(e, attendee.Name, attendee.Email, note)
	c.Set("Cache-Control", "no-store")
	return dtos.OK(c, attendee)
}
