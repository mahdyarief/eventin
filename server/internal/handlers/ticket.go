package handlers

import (
	"bytes"
	"crypto/rand"
	"encoding/base32"
	"encoding/base64"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"eventin/internal/dtos"
	"eventin/internal/lib"
	"eventin/internal/lib/apperr"
	"eventin/internal/models"
	"eventin/internal/repositories"
)

func ticketToken() string {
	var raw [32]byte
	rand.Read(raw[:])
	return base64.RawURLEncoding.EncodeToString(raw[:])
}

func newTicket() models.Ticket {
	var raw [8]byte
	rand.Read(raw[:])
	return models.Ticket{Token: ticketToken(), Code: base32.StdEncoding.EncodeToString(raw[:])[:12]}
}

func (h *EventHandler) respondWithTicket(c fiber.Ctx, guest models.Registration, ticket models.Ticket) error {
	ticket.Name = guest.Name
	if ticket.Event.WhatsAppTemplate == "" {
		if tmpl, err := h.app.Repositories.WhatsAppTemplate.EffectiveBody(c.Context(), ticket.Event.ID); err == nil {
			ticket.Event.WhatsAppTemplate = tmpl
		}
	}
	if err := h.prepareTicket(&ticket); err != nil {
		return err
	}
	ticket.EmailSent = h.sendTicket(guest.Email, ticket) == nil
	c.Set("Cache-Control", "no-store")
	return dtos.Created(c, ticket, "Tiket diterbitkan.")
}

func (h *EventHandler) Register(c fiber.Ctx) error {
	var guest models.Registration
	if err := readJSON(c, &guest); err != nil {
		return err
	}
	if err := validateRegistration(&guest); err != nil {
		return err
	}
	slug := c.Params("slug")
	event, err := h.repo().Public(c.Context(), slug)
	if err != nil {
		return err
	}
	if err = checkRequiredPhone(event, guest.Phone); err != nil {
		return err
	}
	guest.Answers, err = ValidateAnswers(event.FormFields, guest.Answers)
	if err != nil {
		return err
	}
	ticket := newTicket()
	var assigned models.TicketAssignment
	ticket.Event, assigned, err = h.repo().Register(c.Context(), slug, guest, ticket.Token, ticket.Code)
	if err != nil {
		return err
	}
	ticket.SessionID = assigned.SessionID
	ticket.SessionTitle = assigned.SessionTitle
	ticket.Area = assigned.Area
	ticket.Gate = assigned.Gate
	if event.RequireApproval {
		pending := models.Ticket{
			Name:            guest.Name,
			SessionID:       assigned.SessionID,
			SessionTitle:    assigned.SessionTitle,
			Area:            assigned.Area,
			Gate:            assigned.Gate,
			ApprovalStatus:  models.ApprovalStatusPending,
			PendingApproval: true,
			Event:           ticket.Event,
		}
		c.Set("Cache-Control", "no-store")
		return dtos.Created(c, pending, "Pendaftaran diterima dan menunggu persetujuan admin.")
	}
	return h.respondWithTicket(c, guest, ticket)
}

func parseOptionalRegistrationID(raw string) (uuid.UUID, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return uuid.Nil, nil
	}
	id, err := uuid.Parse(trimmed)
	if err != nil || id == uuid.Nil {
		return uuid.Nil, apperr.New(apperr.KindBadRequest, "ID pendaftaran tidak valid.")
	}
	return id, nil
}

func (h *EventHandler) RequestRecovery(c fiber.Ctx) error {
	var body struct {
		Email          string `json:"email"`
		RegistrationID string `json:"registration_id"`
	}
	if err := readJSON(c, &body); err != nil {
		return err
	}
	email, err := normalizeEmail(body.Email)
	if err != nil {
		return err
	}
	regID, err := parseOptionalRegistrationID(body.RegistrationID)
	if err != nil {
		return err
	}
	token := ticketToken()
	slug := c.Params("slug")
	eventID, send, err := h.repo().RequestRecovery(c.Context(), slug, email, token, regID)
	if err != nil {
		return err
	}
	if send && h.sendRecovery(eventID, email, slug, token) != nil {
		h.app.Logger.Warn("ticket recovery email delivery failed")
	}
	return dtos.Message(c, fiber.StatusAccepted, "Jika terdaftar, tautan pemulihan akan dikirim melalui email.")
}

func (h *EventHandler) Replace(c fiber.Ctx) error {
	var body struct{ Token string }
	if err := readJSON(c, &body); err != nil {
		return err
	}
	slug := c.Params("slug")
	event, err := h.repo().Public(c.Context(), slug)
	if err != nil {
		return err
	}
	ticket := newTicket()
	ticket.Event = event
	guest, err := h.repo().Replace(c.Context(), slug, body.Token, ticket.Token, ticket.Code)
	if err != nil {
		return err
	}
	return h.respondWithTicket(c, guest, ticket)
}

func scanRequestID(key string) (uuid.UUID, error) {
	if key == "" {
		return uuid.Nil, nil
	}
	id, err := uuid.Parse(key)
	if err != nil || id == uuid.Nil {
		return uuid.Nil, apperr.New(apperr.KindBadRequest, "ID permintaan tidak valid.")
	}
	return id, nil
}

type checkInBody struct {
	Code           string `json:"code"`
	Token          string `json:"token"`
	RegistrationID string `json:"registration_id"`
	Gate           string `json:"gate"`
}

func parseCheckInCredential(body checkInBody, s *repositories.Scan) error {
	s.Token = strings.TrimSpace(body.Token)
	s.Code = strings.ToUpper(strings.NewReplacer("-", "", " ", "").Replace(strings.TrimSpace(body.Code)))
	rawRegID := strings.TrimSpace(body.RegistrationID)
	s.Gate = strings.TrimSpace(body.Gate)

	count := 0
	if s.Token != "" {
		count++
	}
	if s.Code != "" {
		count++
	}
	if rawRegID != "" {
		count++
	}
	if count != 1 || len(s.Code) > 64 || len(s.Token) > 256 || len(s.Gate) > 150 {
		return apperr.New(apperr.KindBadRequest, "Gunakan satu QR, kode tiket, atau peserta yang valid.")
	}
	if rawRegID == "" {
		return nil
	}
	regID, err := uuid.Parse(rawRegID)
	if err != nil || regID == uuid.Nil {
		return apperr.New(apperr.KindBadRequest, "ID peserta tidak valid.")
	}
	s.RegistrationID = regID
	return nil
}

func (h *EventHandler) CheckInSearch(c fiber.Ctx) error {
	id, err := pathID(c, "event")
	if err != nil {
		return err
	}
	user, err := lib.ContextGetUID(c)
	if err != nil {
		return err
	}
	query := strings.TrimSpace(c.Query("q"))
	if len(query) > 150 {
		return apperr.New(apperr.KindBadRequest, "Kata kunci pencarian terlalu panjang.")
	}
	items, err := h.repo().SearchCheckInAttendees(c.Context(), id, user, globalCheckinRole(c) != "", query)
	if err != nil {
		return err
	}
	c.Set("Cache-Control", "no-store")
	return dtos.OK(c, items)
}

func (h *EventHandler) CheckIn(c fiber.Ctx) error {
	id, err := pathID(c, "event")
	if err != nil {
		return err
	}
	user, err := lib.ContextGetUID(c)
	if err != nil {
		return err
	}
	var body checkInBody
	if err = readJSON(c, &body); err != nil {
		return err
	}
	s := repositories.Scan{UserID: user, EventID: id, GlobalRole: globalCheckinRole(c)}
	if err = parseCheckInCredential(body, &s); err != nil {
		return err
	}
	s.RequestID, err = scanRequestID(c.Get("X-Idempotency-Key"))
	if err != nil {
		return err
	}
	result, err := h.repo().CheckIn(c.Context(), s)
	if err != nil {
		return err
	}
	return respondCheckIn(c, result)
}

// respondCheckIn answers a scan: 201 when attendance was recorded, 409 when
// the ticket was already used.
func respondCheckIn(c fiber.Ctx, result models.CheckIn) error {
	c.Set("Cache-Control", "no-store")
	if result.Result == "already_checked_in" {
		msg := result.Message
		if msg == "" {
			msg = "Tiket sudah digunakan."
		}
		return dtos.Response(c, fiber.StatusConflict, result, nil, msg)
	}
	msg := result.Message
	if msg == "" {
		msg = "Kehadiran tercatat."
	}
	return dtos.Created(c, result, msg)
}

func (h *EventHandler) memberEmail(c fiber.Ctx) (string, error) {
	c.Set("Cache-Control", "no-store")
	uid, err := lib.ContextGetUID(c)
	if err != nil {
		return "", apperr.ErrUnauthorized
	}
	return h.app.Repositories.User.VerifiedEmail(c.Context(), uid)
}

func (h *EventHandler) MemberTickets(c fiber.Ctx) error {
	email, err := h.memberEmail(c)
	if err != nil {
		return err
	}
	tickets, err := h.repo().MemberTickets(c.Context(), email)
	if err != nil {
		return err
	}
	for i := range tickets {
		if tickets[i].Revoked {
			stripPublicEventSecrets(&tickets[i].Event)
		}
	}
	return dtos.OK(c, tickets)
}

func (h *EventHandler) MemberReplace(c fiber.Ctx) error {
	email, err := h.memberEmail(c)
	if err != nil {
		return err
	}
	var body struct {
		RegistrationID string `json:"registration_id"`
	}
	if len(bytes.TrimSpace(c.Body())) > 0 {
		if err = readJSON(c, &body); err != nil {
			return err
		}
	}
	regID, err := parseOptionalRegistrationID(body.RegistrationID)
	if err != nil {
		return err
	}
	slug := c.Params("slug")
	event, err := h.repo().Public(c.Context(), slug)
	if err != nil {
		return err
	}
	ticket := newTicket()
	ticket.Event = event
	guest, err := h.repo().ReplaceMemberTicket(c.Context(), slug, email, regID, ticket.Token, ticket.Code)
	if err != nil {
		return err
	}
	return h.respondWithTicket(c, guest, ticket)
}
