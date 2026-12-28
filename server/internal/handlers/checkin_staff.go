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
)

type staffAssignmentBody struct {
	Email             string `json:"email"`
	Role              string `json:"role"`
	AssignedGate      string `json:"assigned_gate"`
	AssignedSessionID string `json:"assigned_session_id"`
}

func parseStaffAssignmentBody(body staffAssignmentBody) (email, role, gate string, sessionID *uuid.UUID, err error) {
	email, err = normalizeEmail(body.Email)
	if err != nil {
		return "", "", "", nil, err
	}
	role = strings.TrimSpace(body.Role)
	if role == "" {
		role = "staff"
	}
	if role != "staff" && role != "manager" {
		return "", "", "", nil, apperr.New(apperr.KindBadRequest, "Peran tidak valid.")
	}
	gate = strings.TrimSpace(body.AssignedGate)
	if len(gate) > 150 {
		return "", "", "", nil, apperr.New(apperr.KindBadRequest, "Nama gerbang maksimal 150 karakter.")
	}
	rawSession := strings.TrimSpace(body.AssignedSessionID)
	if rawSession != "" {
		id, parseErr := uuid.Parse(rawSession)
		if parseErr != nil || id == uuid.Nil {
			return "", "", "", nil, apperr.New(apperr.KindBadRequest, "ID sesi petugas tidak valid.")
		}
		sessionID = &id
	}
	return email, role, gate, sessionID, nil
}

func isValidScanStatus(status string) bool {
	switch status {
	case models.ScanStatusAccepted,
		models.ScanStatusAlreadyCheckedIn,
		models.ScanStatusDenied,
		models.ScanStatusWrongSession,
		models.ScanStatusWrongEvent,
		models.ScanStatusRevoked,
		models.ScanStatusCheckedOut,
		models.ScanStatusReentered,
		models.ScanStatusReentryDenied:
		return true
	default:
		return false
	}
}

type scanLogQueryParams struct {
	Status    string
	Gate      string
	SessionID string
	StaffID   string
	Limit     string
	Offset    string
}

func parseScanLogFilter(eventID, callerID uuid.UUID, isManager bool, q scanLogQueryParams) (models.ScanLogFilter, error) {
	filter := models.ScanLogFilter{EventID: eventID, Limit: 25, Offset: 0}
	if q.Limit != "" {
		n, err := strconv.Atoi(strings.TrimSpace(q.Limit))
		if err != nil || n < 1 || n > 100 {
			return filter, apperr.New(apperr.KindBadRequest, "Batas halaman harus antara 1 dan 100.")
		}
		filter.Limit = n
	}
	if q.Offset != "" {
		n, err := strconv.Atoi(strings.TrimSpace(q.Offset))
		if err != nil || n < 0 {
			return filter, apperr.New(apperr.KindBadRequest, "Offset tidak valid.")
		}
		filter.Offset = n
	}
	status := strings.TrimSpace(q.Status)
	if status != "" && !isValidScanStatus(status) {
		return filter, apperr.New(apperr.KindBadRequest, "Status riwayat scan tidak valid.")
	}
	filter.Status = status
	gate := strings.TrimSpace(q.Gate)
	if len(gate) > 150 {
		return filter, apperr.New(apperr.KindBadRequest, "Filter gerbang terlalu panjang.")
	}
	filter.Gate = gate
	if rawSession := strings.TrimSpace(q.SessionID); rawSession != "" {
		id, err := uuid.Parse(rawSession)
		if err != nil || id == uuid.Nil {
			return filter, apperr.New(apperr.KindBadRequest, "ID sesi tidak valid.")
		}
		filter.SessionID = &id
	}
	if !isManager {
		id := callerID
		filter.ScannedBy = &id
		return filter, nil
	}
	if rawStaff := strings.TrimSpace(q.StaffID); rawStaff != "" {
		id, err := uuid.Parse(rawStaff)
		if err != nil || id == uuid.Nil {
			return filter, apperr.New(apperr.KindBadRequest, "ID petugas tidak valid.")
		}
		filter.ScannedBy = &id
	}
	return filter, nil
}

func (h *EventHandler) ListStaff(c fiber.Ctx) error {
	e, err := h.authorizeEvent(c, permission.EventsStaff)
	if err != nil {
		return err
	}
	items, err := h.repo().ListStaff(c.Context(), e.ID)
	if err != nil {
		return err
	}
	c.Set("Cache-Control", "no-store")
	return dtos.OK(c, items)
}

func (h *EventHandler) Staff(c fiber.Ctx) error {
	e, err := h.authorizeEvent(c, permission.EventsStaff)
	if err != nil {
		return err
	}
	body := staffAssignmentBody{Role: "staff"}
	if err = readJSON(c, &body); err != nil {
		return err
	}
	email, role, gate, sessionID, err := parseStaffAssignmentBody(body)
	if err != nil {
		return err
	}
	assigned, err := h.repo().AssignStaff(c.Context(), e.ID, email, role, gate, sessionID)
	if err != nil {
		return err
	}
	return dtos.OK(c, assigned)
}

func (h *EventHandler) ScanLogs(c fiber.Ctx) error {
	e, err := h.authorizeEvent(c, permission.EventsView)
	if err != nil {
		return err
	}
	callerID, err := lib.ContextGetUID(c)
	if err != nil {
		return apperr.ErrUnauthorized
	}
	filter, err := parseScanLogFilter(e.ID, callerID, eventAllows(c, e, permission.ReportsView), scanLogQueryParams{
		Status:    c.Query("status"),
		Gate:      c.Query("gate"),
		SessionID: c.Query("session_id"),
		StaffID:   c.Query("staff_id"),
		Limit:     c.Query("limit"),
		Offset:    c.Query("offset"),
	})
	if err != nil {
		return err
	}
	result, err := h.repo().ListScanLogs(c.Context(), filter)
	if err != nil {
		return err
	}
	c.Set("Cache-Control", "no-store")
	return dtos.OK(c, result)
}
