package handlers

import (
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v3"

	"eventin/internal/dtos"
	"eventin/internal/lib"
	"eventin/internal/lib/apperr"
	"eventin/internal/lib/permission"
	"eventin/internal/models"
	"eventin/internal/repositories"
)

type mealRedeemBody struct {
	Code           string `json:"code"`
	Token          string `json:"token"`
	RegistrationID string `json:"registration_id"`
	Note           string `json:"note"`
}

func parseMealRedeemBody(body mealRedeemBody, s *repositories.Scan) (string, error) {
	err := parseCheckInCredential(checkInBody{
		Code:           body.Code,
		Token:          body.Token,
		RegistrationID: body.RegistrationID,
	}, s)
	if err != nil {
		return "", err
	}
	note := strings.TrimSpace(body.Note)
	if len(note) > models.MaxMealRedemptionNoteLen {
		return "", apperr.New(apperr.KindBadRequest, "Catatan penukaran maksimal 300 karakter.")
	}
	return note, nil
}

func parseMealRedemptionPagination(rawLimit, rawOffset string) (int, int, error) {
	limit := 25
	offset := 0
	if rawLimit != "" {
		n, err := strconv.Atoi(strings.TrimSpace(rawLimit))
		if err != nil || n < 1 || n > 100 {
			return 0, 0, apperr.New(apperr.KindBadRequest, "Batas halaman harus antara 1 dan 100.")
		}
		limit = n
	}
	if rawOffset != "" {
		n, err := strconv.Atoi(strings.TrimSpace(rawOffset))
		if err != nil || n < 0 {
			return 0, 0, apperr.New(apperr.KindBadRequest, "Offset tidak valid.")
		}
		offset = n
	}
	return limit, offset, nil
}

func (h *EventHandler) RedeemMeal(c fiber.Ctx) error {
	id, err := pathID(c, "event")
	if err != nil {
		return err
	}
	user, err := lib.ContextGetUID(c)
	if err != nil {
		return apperr.ErrUnauthorized
	}
	var body mealRedeemBody
	if err = readJSON(c, &body); err != nil {
		return err
	}
	s := repositories.Scan{UserID: user, EventID: id, GlobalRole: globalCheckinRole(c)}
	note, err := parseMealRedeemBody(body, &s)
	if err != nil {
		return err
	}
	result, err := h.repo().RedeemMeal(c.Context(), s, note)
	if err != nil {
		return err
	}
	c.Set("Cache-Control", "no-store")
	if result.Result == models.MealRedemptionStatusAlreadyRedeemed {
		msg := result.Message
		if msg == "" {
			msg = "Jatah konsumsi sudah ditukar sebelumnya."
		}
		return dtos.Response(c, fiber.StatusConflict, result, nil, msg)
	}
	msg := result.Message
	if msg == "" {
		msg = "Penukaran konsumsi tercatat."
	}
	return dtos.Created(c, result, msg)
}

func (h *EventHandler) MealRedemptions(c fiber.Ctx) error {
	e, err := h.authorizeEvent(c, permission.EventsView)
	if err != nil {
		return err
	}
	limit, offset, err := parseMealRedemptionPagination(c.Query("limit"), c.Query("offset"))
	if err != nil {
		return err
	}
	result, err := h.repo().ListMealRedemptions(c.Context(), e, limit, offset)
	if err != nil {
		return err
	}
	c.Set("Cache-Control", "no-store")
	return dtos.OK(c, result)
}
