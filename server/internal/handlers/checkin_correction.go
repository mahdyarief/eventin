package handlers

import (
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"eventin/internal/dtos"
	"eventin/internal/lib"
	"eventin/internal/lib/apperr"
	"eventin/internal/lib/permission"
	"eventin/internal/models"
	"eventin/internal/repositories"
)

type checkOutBody struct {
	Code           string `json:"code"`
	Token          string `json:"token"`
	RegistrationID string `json:"registration_id"`
	Gate           string `json:"gate"`
	Reason         string `json:"reason"`
}

type checkInCorrectionBody struct {
	Action string `json:"action"`
	Gate   string `json:"gate"`
	Reason string `json:"reason"`
}

func parseCheckInCorrectionBody(body checkInCorrectionBody) (action, gate, reason string, err error) {
	action = strings.TrimSpace(body.Action)
	gate = strings.TrimSpace(body.Gate)
	reason = strings.TrimSpace(body.Reason)
	switch action {
	case models.CheckInAuditUndo, models.CheckInAuditCorrection:
		if reason == "" {
			return "", "", "", apperr.New(apperr.KindBadRequest, "Alasan wajib diisi untuk undo atau koreksi kehadiran.")
		}
	case models.CheckInAuditCheckOut:
	default:
		return "", "", "", apperr.New(apperr.KindBadRequest, "Tindakan koreksi check-in tidak valid.")
	}
	if len(reason) > 500 {
		return "", "", "", apperr.New(apperr.KindBadRequest, "Alasan maksimal 500 karakter.")
	}
	if len(gate) > 150 {
		return "", "", "", apperr.New(apperr.KindBadRequest, "Nama gerbang maksimal 150 karakter.")
	}
	return action, gate, reason, nil
}

func isValidCheckInAuditAction(action string) bool {
	switch action {
	case models.CheckInAuditUndo,
		models.CheckInAuditCorrection,
		models.CheckInAuditCheckOut,
		models.CheckInAuditReentry:
		return true
	default:
		return false
	}
}

func parseCheckInAuditFilter(eventID uuid.UUID, registrationID, action, limit, offset string) (models.CheckInAuditFilter, error) {
	filter := models.CheckInAuditFilter{EventID: eventID, Limit: 25, Offset: 0}
	if limit != "" {
		n, err := strconv.Atoi(strings.TrimSpace(limit))
		if err != nil || n < 1 || n > 100 {
			return filter, apperr.New(apperr.KindBadRequest, "Batas halaman harus antara 1 dan 100.")
		}
		filter.Limit = n
	}
	if offset != "" {
		n, err := strconv.Atoi(strings.TrimSpace(offset))
		if err != nil || n < 0 {
			return filter, apperr.New(apperr.KindBadRequest, "Offset tidak valid.")
		}
		filter.Offset = n
	}
	trimmedAction := strings.TrimSpace(action)
	if trimmedAction != "" && !isValidCheckInAuditAction(trimmedAction) {
		return filter, apperr.New(apperr.KindBadRequest, "Jenis tindakan audit tidak valid.")
	}
	filter.Action = trimmedAction
	if rawReg := strings.TrimSpace(registrationID); rawReg != "" {
		id, err := uuid.Parse(rawReg)
		if err != nil || id == uuid.Nil {
			return filter, apperr.New(apperr.KindBadRequest, "ID peserta tidak valid.")
		}
		filter.RegistrationID = &id
	}
	return filter, nil
}

func (h *EventHandler) CheckOut(c fiber.Ctx) error {
	id, err := pathID(c, "event")
	if err != nil {
		return err
	}
	user, err := lib.ContextGetUID(c)
	if err != nil {
		return apperr.ErrUnauthorized
	}
	var body checkOutBody
	if err = readJSON(c, &body); err != nil {
		return err
	}
	reason := strings.TrimSpace(body.Reason)
	if len(reason) > 500 {
		return apperr.New(apperr.KindBadRequest, "Alasan maksimal 500 karakter.")
	}
	s := repositories.Scan{UserID: user, EventID: id, GlobalRole: globalCheckinRole(c)}
	if err = parseCheckInCredential(checkInBody{
		Code:           body.Code,
		Token:          body.Token,
		RegistrationID: body.RegistrationID,
		Gate:           body.Gate,
	}, &s); err != nil {
		return err
	}
	result, err := h.repo().CheckOut(c.Context(), s, reason)
	if err != nil {
		return err
	}
	c.Set("Cache-Control", "no-store")
	return dtos.OK(c, result)
}

func (h *EventHandler) CorrectCheckIn(c fiber.Ctx) error {
	e, err := h.authorizeEvent(c, permission.CheckinScan)
	if err != nil {
		return err
	}
	regID, err := uuid.Parse(c.Params("registrationId"))
	if err != nil || regID == uuid.Nil {
		return apperr.New(apperr.KindBadRequest, "ID peserta tidak valid.")
	}
	actorID, err := lib.ContextGetUID(c)
	if err != nil {
		return apperr.ErrUnauthorized
	}
	var body checkInCorrectionBody
	if err = readJSON(c, &body); err != nil {
		return err
	}
	action, gate, reason, err := parseCheckInCorrectionBody(body)
	if err != nil {
		return err
	}
	result, err := h.repo().CorrectCheckIn(c.Context(), repositories.CheckInCorrectionInput{
		EventID:        e.ID,
		RegistrationID: regID,
		ActorID:        actorID,
		Action:         action,
		Gate:           gate,
		Reason:         reason,
		GlobalRole:     globalCheckinRole(c),
	})
	if err != nil {
		return err
	}
	c.Set("Cache-Control", "no-store")
	return dtos.OK(c, result)
}

func (h *EventHandler) CheckInAuditLogs(c fiber.Ctx) error {
	e, err := h.authorizeEvent(c, permission.EventsView)
	if err != nil {
		return err
	}
	filter, err := parseCheckInAuditFilter(
		e.ID,
		c.Query("registration_id"),
		c.Query("action"),
		c.Query("limit"),
		c.Query("offset"),
	)
	if err != nil {
		return err
	}
	result, err := h.repo().ListCheckInAuditLogs(c.Context(), filter)
	if err != nil {
		return err
	}
	c.Set("Cache-Control", "no-store")
	return dtos.OK(c, result)
}
