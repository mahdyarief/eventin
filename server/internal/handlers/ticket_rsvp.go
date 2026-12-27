package handlers

import (
	"encoding/base64"
	"strings"

	"github.com/gofiber/fiber/v3"

	"eventin/internal/dtos"
	"eventin/internal/lib/apperr"
	"eventin/internal/models"
)

func validateTicketToken(token string) error {
	if len(token) != 43 {
		return apperr.New(apperr.KindBadRequest, "Token tidak valid.")
	}
	raw, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil || len(raw) != 32 {
		return apperr.New(apperr.KindBadRequest, "Token tidak valid.")
	}
	return nil
}

func validateRSVPRequest(token, rawStatus string) (string, error) {
	if err := validateTicketToken(token); err != nil {
		return "", err
	}
	status := strings.ToLower(strings.TrimSpace(rawStatus))
	switch status {
	case models.RSVPStatusAttending, models.RSVPStatusNotAttending:
		return status, nil
	default:
		return "", apperr.New(apperr.KindBadRequest, "Pilihan RSVP harus hadir atau tidak hadir.")
	}
}

func (h *EventHandler) UpdateTicketRSVP(c fiber.Ctx) error {
	var input struct {
		Token      string `json:"token"`
		RSVPStatus string `json:"rsvp_status"`
	}
	if err := readJSON(c, &input); err != nil {
		return err
	}
	status, err := validateRSVPRequest(input.Token, input.RSVPStatus)
	if err != nil {
		return err
	}
	state, err := h.repo().UpdateTicketRSVP(c.Context(), c.Params("slug"), input.Token, status)
	if err != nil {
		return err
	}
	c.Set("Cache-Control", "no-store")
	return dtos.Response(c, fiber.StatusOK, state, nil, "Konfirmasi kehadiran disimpan.")
}

func (h *EventHandler) CancelTicket(c fiber.Ctx) error {
	var input struct {
		Token string `json:"token"`
	}
	if err := readJSON(c, &input); err != nil {
		return err
	}
	if err := validateTicketToken(input.Token); err != nil {
		return err
	}
	state, offer, err := h.repo().CancelTicketByToken(c.Context(), c.Params("slug"), input.Token)
	if err != nil {
		return err
	}
	if offer != nil {
		if event, evErr := h.repo().Public(c.Context(), c.Params("slug")); evErr == nil {
			h.sendWaitlistOffer(event, offer)
		}
	}
	c.Set("Cache-Control", "no-store")
	return dtos.Response(c, fiber.StatusOK, state, nil, "Tiket berhasil dibatalkan.")
}
