package handlers

import (
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"eventin/internal/dtos"
	"eventin/internal/lib"
	"eventin/internal/lib/apperr"
	"eventin/internal/lib/permission"
	"eventin/internal/lib/totp"
	"eventin/internal/models"
	"eventin/internal/repositories"
)

// SetTOTP turns the rolling QR on or off for an event.
func (h *EventHandler) SetTOTP(c fiber.Ctx) error {
	event, err := h.authorizeEvent(c, permission.EventsEdit)
	if err != nil {
		return err
	}
	var body struct {
		Enabled *bool `json:"enabled"`
	}
	if err = readJSON(c, &body); err != nil {
		return err
	}
	if body.Enabled == nil {
		return apperr.New(apperr.KindBadRequest, "Isi enabled dengan true atau false.")
	}
	if err = h.repo().SetEventTOTP(c.Context(), event.ID, *body.Enabled); err != nil {
		return err
	}
	return dtos.OK(c, fiber.Map{"totp_enabled": *body.Enabled})
}

// MemberTicketTOTP returns the signed-in owner's current rolling QR payload.
func (h *EventHandler) MemberTicketTOTP(c fiber.Ctx) error {
	email, err := h.memberEmail(c)
	if err != nil {
		return err
	}
	regID, err := parseOptionalRegistrationID(c.Query("registration_id"))
	if err != nil {
		return err
	}
	token, secret, err := h.repo().MemberTicketTOTP(c.Context(), c.Params("slug"), email, regID)
	if err != nil {
		return err
	}
	now := time.Now()
	code, err := totp.Code(secret, now)
	if err != nil {
		return err
	}
	return dtos.OK(c, models.TicketTOTP{
		Payload:   totp.Payload(token, code),
		Code:      code,
		ExpiresIn: int(totp.ExpiresIn(now).Round(time.Second) / time.Second),
	})
}

// CheckInTOTP checks in a rolling QR: the code must be current (±1 step)
// for a ticket of an event with the rolling QR turned on.
func (h *EventHandler) CheckInTOTP(c fiber.Ctx) error {
	event, err := h.authorizeEvent(c, permission.CheckinScan)
	if err != nil {
		return err
	}
	user, err := lib.ContextGetUID(c)
	if err != nil {
		return err
	}
	var body struct {
		Payload string `json:"payload"`
		Gate    string `json:"gate"`
	}
	if err = readJSON(c, &body); err != nil {
		return err
	}
	token, code, ok := totp.ParsePayload(body.Payload)
	gate := strings.TrimSpace(body.Gate)
	if !ok || len(token) > 256 || len(gate) > 150 {
		return apperr.New(apperr.KindBadRequest, "QR bergulir tidak valid.")
	}
	if err = h.verifyTicketTOTP(c, event.ID, token, code); err != nil {
		return err
	}
	s := repositories.Scan{UserID: user, EventID: event.ID, GlobalRole: globalCheckinRole(c), Token: token, Gate: gate}
	if s.RequestID, err = scanRequestID(c.Get("X-Idempotency-Key")); err != nil {
		return err
	}
	result, err := h.repo().CheckIn(c.Context(), s)
	if err != nil {
		return err
	}
	return respondCheckIn(c, result)
}

// verifyTicketTOTP rejects a wrong or expired code. A token that is not
// this event's ticket passes through, so CheckIn logs and denies it.
func (h *EventHandler) verifyTicketTOTP(c fiber.Ctx, eventID uuid.UUID, token, code string) error {
	enabled, secret, found, err := h.repo().TicketTOTPSecret(c.Context(), eventID, token)
	if err != nil || !found {
		return err
	}
	if !enabled {
		return apperr.New(apperr.KindBadRequest, "QR bergulir tidak aktif untuk acara ini.")
	}
	if secret == "" || !totp.Verify(secret, code, time.Now()) {
		return apperr.New(apperr.KindForbidden, "Kode QR kedaluwarsa atau salah. Minta peserta menampilkan QR terbaru.")
	}
	return nil
}
