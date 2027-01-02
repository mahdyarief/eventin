package handlers

import (
	"net/mail"
	"strings"
	"unicode/utf8"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"eventin/internal/dtos"
	"eventin/internal/lib/apperr"
	"eventin/internal/lib/permission"
	"eventin/internal/models"
)

const (
	maxVolunteerNameRunes  = 150
	maxVolunteerPhoneRunes = 40
	maxVolunteerEmailRunes = 200
	maxVolunteerRoleRunes  = 100
	maxVolunteerNotesRunes = 500
	maxShiftTaskRunes      = 200
	maxShiftLocRunes       = 200
	maxShiftNotesRunes     = 500
)

func validVolunteerStatus(status string) bool {
	switch status {
	case models.VolunteerStatusActive, models.VolunteerStatusStandby, models.VolunteerStatusInactive:
		return true
	default:
		return false
	}
}

func validateVolunteerInput(in models.VolunteerInput) (models.VolunteerInput, error) {
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return models.VolunteerInput{}, apperr.New(apperr.KindBadRequest, "Nama relawan wajib diisi.")
	}
	if utf8.RuneCountInString(name) > maxVolunteerNameRunes {
		return models.VolunteerInput{}, apperr.New(apperr.KindBadRequest, "Nama relawan maksimal %d karakter.", maxVolunteerNameRunes)
	}
	phone := strings.TrimSpace(in.Phone)
	if utf8.RuneCountInString(phone) > maxVolunteerPhoneRunes {
		return models.VolunteerInput{}, apperr.New(apperr.KindBadRequest, "Nomor telepon maksimal %d karakter.", maxVolunteerPhoneRunes)
	}
	email := strings.ToLower(strings.TrimSpace(in.Email))
	if utf8.RuneCountInString(email) > maxVolunteerEmailRunes {
		return models.VolunteerInput{}, apperr.New(apperr.KindBadRequest, "Email maksimal %d karakter.", maxVolunteerEmailRunes)
	}
	if email != "" {
		if _, err := mail.ParseAddress(email); err != nil {
			return models.VolunteerInput{}, apperr.New(apperr.KindBadRequest, "Format email tidak valid.")
		}
	}
	role := strings.TrimSpace(in.Role)
	if role == "" {
		return models.VolunteerInput{}, apperr.New(apperr.KindBadRequest, "Peran/divisi relawan wajib diisi.")
	}
	if utf8.RuneCountInString(role) > maxVolunteerRoleRunes {
		return models.VolunteerInput{}, apperr.New(apperr.KindBadRequest, "Peran relawan maksimal %d karakter.", maxVolunteerRoleRunes)
	}
	status := strings.TrimSpace(in.Status)
	if status == "" {
		status = models.VolunteerStatusActive
	}
	if !validVolunteerStatus(status) {
		return models.VolunteerInput{}, apperr.New(apperr.KindBadRequest, "Status relawan tidak valid.")
	}
	notes := strings.TrimSpace(in.Notes)
	if utf8.RuneCountInString(notes) > maxVolunteerNotesRunes {
		return models.VolunteerInput{}, apperr.New(apperr.KindBadRequest, "Catatan relawan maksimal %d karakter.", maxVolunteerNotesRunes)
	}
	return models.VolunteerInput{
		Name:   name,
		Phone:  phone,
		Email:  email,
		Role:   role,
		Status: status,
		Notes:  notes,
	}, nil
}

func validateVolunteerShiftInput(in models.VolunteerShiftInput) (models.VolunteerShiftInput, error) {
	if in.VolunteerID == uuid.Nil {
		return models.VolunteerShiftInput{}, apperr.New(apperr.KindBadRequest, "Relawan wajib dipilih.")
	}
	task := strings.TrimSpace(in.Task)
	if task == "" {
		return models.VolunteerShiftInput{}, apperr.New(apperr.KindBadRequest, "Tugas giliran wajib diisi.")
	}
	if utf8.RuneCountInString(task) > maxShiftTaskRunes {
		return models.VolunteerShiftInput{}, apperr.New(apperr.KindBadRequest, "Tugas giliran maksimal %d karakter.", maxShiftTaskRunes)
	}
	location := strings.TrimSpace(in.Location)
	if utf8.RuneCountInString(location) > maxShiftLocRunes {
		return models.VolunteerShiftInput{}, apperr.New(apperr.KindBadRequest, "Lokasi tugas maksimal %d karakter.", maxShiftLocRunes)
	}
	if in.StartsAt.IsZero() || in.EndsAt.IsZero() {
		return models.VolunteerShiftInput{}, apperr.New(apperr.KindBadRequest, "Waktu mulai dan selesai giliran wajib diisi.")
	}
	if !in.EndsAt.After(in.StartsAt) {
		return models.VolunteerShiftInput{}, apperr.New(apperr.KindBadRequest, "Waktu selesai harus setelah waktu mulai.")
	}
	if err := checkPeriodDates("Giliran", in.StartsAt, in.EndsAt); err != nil {
		return models.VolunteerShiftInput{}, err
	}
	notes := strings.TrimSpace(in.Notes)
	if utf8.RuneCountInString(notes) > maxShiftNotesRunes {
		return models.VolunteerShiftInput{}, apperr.New(apperr.KindBadRequest, "Catatan giliran maksimal %d karakter.", maxShiftNotesRunes)
	}
	var sessionID *uuid.UUID
	if in.SessionID != nil && *in.SessionID != uuid.Nil {
		id := *in.SessionID
		sessionID = &id
	}
	return models.VolunteerShiftInput{
		VolunteerID: in.VolunteerID,
		SessionID:   sessionID,
		Task:        task,
		Location:    location,
		StartsAt:    in.StartsAt.UTC(),
		EndsAt:      in.EndsAt.UTC(),
		Notes:       notes,
	}, nil
}

func parsePathUUID(c fiber.Ctx, param, message string) (uuid.UUID, error) {
	id, err := uuid.Parse(c.Params(param))
	if err != nil || id == uuid.Nil {
		return uuid.Nil, apperr.New(apperr.KindBadRequest, "%s", message)
	}
	return id, nil
}

func (h *EventHandler) ListVolunteers(c fiber.Ctx) error {
	e, err := h.authorizeEvent(c, permission.EventsEdit)
	if err != nil {
		return err
	}
	items, err := h.repo().ListVolunteers(c.Context(), e.ID)
	if err != nil {
		return err
	}
	c.Set("Cache-Control", "no-store")
	return dtos.OK(c, items)
}

func (h *EventHandler) CreateVolunteer(c fiber.Ctx) error {
	e, err := h.authorizeEvent(c, permission.EventsEdit)
	if err != nil {
		return err
	}
	var req models.VolunteerInput
	if err = readJSON(c, &req); err != nil {
		return err
	}
	in, err := validateVolunteerInput(req)
	if err != nil {
		return err
	}
	created, err := h.repo().CreateVolunteer(c.Context(), e.ID, in)
	if err != nil {
		return err
	}
	return dtos.Created(c, created, "Relawan ditambahkan.")
}

func (h *EventHandler) UpdateVolunteer(c fiber.Ctx) error {
	e, err := h.authorizeEvent(c, permission.EventsEdit)
	if err != nil {
		return err
	}
	volunteerID, err := parsePathUUID(c, "volunteerId", "ID relawan tidak valid.")
	if err != nil {
		return err
	}
	var req models.VolunteerInput
	if err = readJSON(c, &req); err != nil {
		return err
	}
	in, err := validateVolunteerInput(req)
	if err != nil {
		return err
	}
	updated, err := h.repo().UpdateVolunteer(c.Context(), e.ID, volunteerID, in)
	if err != nil {
		return err
	}
	return dtos.OK(c, updated)
}

func (h *EventHandler) DeleteVolunteer(c fiber.Ctx) error {
	e, err := h.authorizeEvent(c, permission.EventsEdit)
	if err != nil {
		return err
	}
	volunteerID, err := parsePathUUID(c, "volunteerId", "ID relawan tidak valid.")
	if err != nil {
		return err
	}
	if err = h.repo().DeleteVolunteer(c.Context(), e.ID, volunteerID); err != nil {
		return err
	}
	return dtos.OK(c, fiber.Map{"id": volunteerID, "deleted": true})
}

func (h *EventHandler) ListVolunteerShifts(c fiber.Ctx) error {
	e, err := h.authorizeEvent(c, permission.EventsEdit)
	if err != nil {
		return err
	}
	items, err := h.repo().ListVolunteerShifts(c.Context(), e.ID)
	if err != nil {
		return err
	}
	c.Set("Cache-Control", "no-store")
	return dtos.OK(c, items)
}

func (h *EventHandler) CreateVolunteerShift(c fiber.Ctx) error {
	e, err := h.authorizeEvent(c, permission.EventsEdit)
	if err != nil {
		return err
	}
	var req models.VolunteerShiftInput
	if err = readJSON(c, &req); err != nil {
		return err
	}
	in, err := validateVolunteerShiftInput(req)
	if err != nil {
		return err
	}
	created, err := h.repo().CreateVolunteerShift(c.Context(), e.ID, in)
	if err != nil {
		return err
	}
	return dtos.Created(c, created, "Jadwal giliran ditambahkan.")
}

func (h *EventHandler) UpdateVolunteerShift(c fiber.Ctx) error {
	e, err := h.authorizeEvent(c, permission.EventsEdit)
	if err != nil {
		return err
	}
	shiftID, err := parsePathUUID(c, "shiftId", "ID jadwal giliran tidak valid.")
	if err != nil {
		return err
	}
	var req models.VolunteerShiftInput
	if err = readJSON(c, &req); err != nil {
		return err
	}
	in, err := validateVolunteerShiftInput(req)
	if err != nil {
		return err
	}
	updated, err := h.repo().UpdateVolunteerShift(c.Context(), e.ID, shiftID, in)
	if err != nil {
		return err
	}
	return dtos.OK(c, updated)
}

func (h *EventHandler) DeleteVolunteerShift(c fiber.Ctx) error {
	e, err := h.authorizeEvent(c, permission.EventsEdit)
	if err != nil {
		return err
	}
	shiftID, err := parsePathUUID(c, "shiftId", "ID jadwal giliran tidak valid.")
	if err != nil {
		return err
	}
	if err = h.repo().DeleteVolunteerShift(c.Context(), e.ID, shiftID); err != nil {
		return err
	}
	return dtos.OK(c, fiber.Map{"id": shiftID, "deleted": true})
}
