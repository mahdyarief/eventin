package handlers

import (
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"eventin/internal/dtos"
	"eventin/internal/lib/apperr"
	"eventin/internal/lib/permission"
	"eventin/internal/models"
	"eventin/internal/repositories"
)

func validateRegistration(guest *models.Registration) error {
	guest.Name = strings.TrimSpace(guest.Name)
	guest.Phone = strings.TrimSpace(guest.Phone)
	if guest.Name == "" || len(guest.Name) > 150 || len(guest.Phone) > 32 {
		return apperr.New(apperr.KindBadRequest, "Periksa nama dan nomor telepon.")
	}
	email, err := normalizeEmail(guest.Email)
	if err != nil {
		return err
	}
	guest.Email = email
	return nil
}

func normalizeAttendeeStatus(raw string) (string, error) {
	status := strings.TrimSpace(strings.ToLower(raw))
	switch status {
	case "", "all":
		return "", nil
	case repositories.AttendeeStatusCheckedIn, repositories.AttendeeStatusCheckedOut, repositories.AttendeeStatusNotCheckedIn, repositories.AttendeeStatusRevoked, repositories.AttendeeStatusPending, repositories.AttendeeStatusRejected:
		return status, nil
	default:
		return "", apperr.New(apperr.KindBadRequest, "Filter status tidak valid.")
	}
}

func registrationIDParam(c fiber.Ctx) (uuid.UUID, error) {
	id, err := uuid.Parse(c.Params("registrationId"))
	if err != nil || id == uuid.Nil {
		return uuid.Nil, apperr.New(apperr.KindBadRequest, "ID peserta tidak valid.")
	}
	return id, nil
}

func (h *EventHandler) Attendees(c fiber.Ctx) error {
	e, err := h.authorizeEvent(c, permission.AttendeesManage)
	if err != nil {
		return err
	}
	status, err := normalizeAttendeeStatus(c.Query("status"))
	if err != nil {
		return err
	}
	people, err := h.repo().Attendees(c.Context(), e.ID, repositories.AttendeeFilter{
		Search: c.Query("q"),
		Status: status,
	})
	if err != nil {
		return err
	}
	c.Set("Cache-Control", "no-store")
	return dtos.OK(c, people)
}

func (h *EventHandler) AddAttendee(c fiber.Ctx) error {
	e, err := h.authorizeEvent(c, permission.AttendeesManage)
	if err != nil {
		return err
	}
	var guest models.Registration
	if err = readJSON(c, &guest); err != nil {
		return err
	}
	if err = validateRegistration(&guest); err != nil {
		return err
	}
	ticket := newTicket()
	ticket.Event = e
	ticket.Name = guest.Name
	attendee, err := h.repo().AddAttendee(c.Context(), e.ID, guest, ticket.Token, ticket.Code)
	if err != nil {
		return err
	}
	ticket.SessionID = attendee.SessionID
	ticket.SessionTitle = attendee.SessionTitle
	ticket.Area = attendee.Area
	ticket.Gate = attendee.AssignedGate
	if err = h.prepareTicket(&ticket); err != nil {
		return err
	}
	ticket.EmailSent = h.sendTicket(guest.Email, ticket) == nil
	c.Set("Cache-Control", "no-store")
	return dtos.Created(c, models.AttendeeTicket{Attendee: attendee, Ticket: ticket}, "Peserta ditambahkan.")
}

func (h *EventHandler) UpdateAttendee(c fiber.Ctx) error {
	e, err := h.authorizeEvent(c, permission.AttendeesManage)
	if err != nil {
		return err
	}
	regID, err := registrationIDParam(c)
	if err != nil {
		return err
	}
	var guest models.Registration
	if err = readJSON(c, &guest); err != nil {
		return err
	}
	if err = validateRegistration(&guest); err != nil {
		return err
	}
	attendee, err := h.repo().UpdateAttendee(c.Context(), e.ID, regID, guest)
	if err != nil {
		return err
	}
	c.Set("Cache-Control", "no-store")
	return dtos.OK(c, attendee)
}

func (h *EventHandler) RevokeAttendee(c fiber.Ctx) error {
	e, err := h.authorizeEvent(c, permission.AttendeesManage)
	if err != nil {
		return err
	}
	regID, err := registrationIDParam(c)
	if err != nil {
		return err
	}
	attendee, err := h.repo().RevokeAttendee(c.Context(), e.ID, regID)
	if err != nil {
		return err
	}
	c.Set("Cache-Control", "no-store")
	return dtos.OK(c, attendee)
}

func (h *EventHandler) ResendAttendeeTicket(c fiber.Ctx) error {
	e, err := h.authorizeEvent(c, permission.AttendeesManage)
	if err != nil {
		return err
	}
	regID, err := registrationIDParam(c)
	if err != nil {
		return err
	}
	ticket := newTicket()
	ticket.Event = e
	guest, err := h.repo().RotateAttendeeTicket(c.Context(), e.ID, regID, ticket.Token, ticket.Code)
	if err != nil {
		return err
	}
	return h.respondWithTicket(c, guest, ticket)
}
