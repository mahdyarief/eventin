package handlers

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"eventin/internal/dtos"
	"eventin/internal/lib/apperr"
	"eventin/internal/lib/permission"
	"eventin/internal/models"
)

const (
	maxEventSessions       = 50
	maxSessionTitleRunes   = 200
	maxSessionLocRunes     = 250
	maxSessionSpeakerRunes = 200
	maxSessionGateRunes    = 150
)

type sessionInput struct {
	ID        *uuid.UUID `json:"id,omitempty"`
	Title     string     `json:"title"`
	StartsAt  time.Time  `json:"starts_at"`
	EndsAt    time.Time  `json:"ends_at"`
	Location  string     `json:"location"`
	Speaker   string     `json:"speaker"`
	Gate      string     `json:"gate"`
	Capacity  *int       `json:"capacity,omitempty"`
	SortOrder int        `json:"sort_order"`
}

type replaceSessionsRequest struct {
	Sessions []sessionInput `json:"sessions"`
}

func validateSessionInput(in sessionInput, defaultOrder int, label string) (models.EventSession, error) {
	title := strings.TrimSpace(in.Title)
	if title == "" {
		return models.EventSession{}, apperr.New(apperr.KindBadRequest, "%s: judul sesi wajib diisi.", label)
	}
	if utf8.RuneCountInString(title) > maxSessionTitleRunes {
		return models.EventSession{}, apperr.New(apperr.KindBadRequest, "%s: judul sesi maksimal %d karakter.", label, maxSessionTitleRunes)
	}
	location := strings.TrimSpace(in.Location)
	if utf8.RuneCountInString(location) > maxSessionLocRunes {
		return models.EventSession{}, apperr.New(apperr.KindBadRequest, "%s: lokasi sesi maksimal %d karakter.", label, maxSessionLocRunes)
	}
	speaker := strings.TrimSpace(in.Speaker)
	if utf8.RuneCountInString(speaker) > maxSessionSpeakerRunes {
		return models.EventSession{}, apperr.New(apperr.KindBadRequest, "%s: pemateri sesi maksimal %d karakter.", label, maxSessionSpeakerRunes)
	}
	gate := strings.TrimSpace(in.Gate)
	if utf8.RuneCountInString(gate) > maxSessionGateRunes {
		return models.EventSession{}, apperr.New(apperr.KindBadRequest, "%s: gerbang sesi maksimal %d karakter.", label, maxSessionGateRunes)
	}
	if in.Capacity != nil && *in.Capacity < 1 {
		return models.EventSession{}, apperr.New(apperr.KindBadRequest, "%s: kapasitas sesi minimal 1 peserta.", label)
	}
	if exceedsInt32(in.Capacity) {
		return models.EventSession{}, apperr.New(apperr.KindBadRequest, "%s: kapasitas sesi maksimal 2.147.483.647 peserta.", label)
	}
	if in.StartsAt.IsZero() || in.EndsAt.IsZero() {
		return models.EventSession{}, apperr.New(apperr.KindBadRequest, "%s: waktu mulai dan selesai wajib diisi.", label)
	}
	if !in.EndsAt.After(in.StartsAt) {
		return models.EventSession{}, apperr.New(apperr.KindBadRequest, "%s: waktu selesai harus setelah waktu mulai.", label)
	}
	if err := checkPeriodDates(label, in.StartsAt, in.EndsAt); err != nil {
		return models.EventSession{}, err
	}
	order := in.SortOrder
	if defaultOrder >= 0 {
		order = defaultOrder
	}
	if order < 0 {
		return models.EventSession{}, apperr.New(apperr.KindBadRequest, "%s: urutan sesi tidak boleh negatif.", label)
	}
	var id uuid.UUID
	if in.ID != nil && *in.ID != uuid.Nil {
		id = *in.ID
	}
	return models.EventSession{
		ID:        id,
		Title:     title,
		StartsAt:  in.StartsAt.UTC(),
		EndsAt:    in.EndsAt.UTC(),
		Location:  location,
		Speaker:   speaker,
		Gate:      gate,
		Capacity:  in.Capacity,
		SortOrder: order,
	}, nil
}

func validateReplaceSessions(req replaceSessionsRequest) ([]models.EventSession, error) {
	if len(req.Sessions) > maxEventSessions {
		return nil, apperr.New(apperr.KindBadRequest, "Maksimal %d sesi per acara.", maxEventSessions)
	}
	out := make([]models.EventSession, 0, len(req.Sessions))
	seenIDs := make(map[uuid.UUID]struct{}, len(req.Sessions))
	for i, item := range req.Sessions {
		label := fmt.Sprintf("Sesi %d", i+1)
		validated, err := validateSessionInput(item, i, label)
		if err != nil {
			return nil, err
		}
		if validated.ID != uuid.Nil {
			if _, dup := seenIDs[validated.ID]; dup {
				return nil, apperr.New(apperr.KindBadRequest, "%s: ID sesi tidak boleh duplikat.", label)
			}
			seenIDs[validated.ID] = struct{}{}
		}
		out = append(out, validated)
	}
	return out, nil
}

func shiftEventSessions(sessions []models.EventSession, shift time.Duration) ([]models.EventSession, error) {
	if len(sessions) == 0 {
		return nil, nil
	}
	shifted := make([]models.EventSession, len(sessions))
	for i, s := range sessions {
		shifted[i] = models.EventSession{
			Title:     s.Title,
			StartsAt:  s.StartsAt.Add(shift).UTC(),
			EndsAt:    s.EndsAt.Add(shift).UTC(),
			Location:  s.Location,
			Speaker:   s.Speaker,
			Gate:      s.Gate,
			Capacity:  s.Capacity,
			SortOrder: i,
		}
		if err := checkPeriodDates(fmt.Sprintf("Sesi %d", i+1), shifted[i].StartsAt, shifted[i].EndsAt); err != nil {
			return nil, err
		}
	}
	return shifted, nil
}

func sessionPathID(c fiber.Ctx) (uuid.UUID, error) {
	id, err := uuid.Parse(c.Params("sessionId"))
	if err != nil || id == uuid.Nil {
		return uuid.Nil, apperr.New(apperr.KindBadRequest, "ID sesi tidak valid.")
	}
	return id, nil
}

func (h *EventHandler) Sessions(c fiber.Ctx) error {
	e, err := h.authorizeEvent(c, permission.EventsView)
	if err != nil {
		return err
	}
	sessions, err := h.repo().ListSessions(c.Context(), e.ID)
	if err != nil {
		return err
	}
	return dtos.OK(c, sessions)
}

func (h *EventHandler) ReplaceSessions(c fiber.Ctx) error {
	e, err := h.authorizeEvent(c, permission.EventsEdit)
	if err != nil {
		return err
	}
	var req replaceSessionsRequest
	if err = readJSON(c, &req); err != nil {
		return err
	}
	sessions, err := validateReplaceSessions(req)
	if err != nil {
		return err
	}
	saved, err := h.repo().ReplaceSessions(c.Context(), e.ID, sessions)
	if err != nil {
		return err
	}
	return dtos.OK(c, saved)
}

func (h *EventHandler) CreateSession(c fiber.Ctx) error {
	e, err := h.authorizeEvent(c, permission.EventsEdit)
	if err != nil {
		return err
	}
	var req sessionInput
	if err = readJSON(c, &req); err != nil {
		return err
	}
	session, err := validateSessionInput(req, -1, "Sesi")
	if err != nil {
		return err
	}
	created, err := h.repo().CreateSession(c.Context(), e.ID, session)
	if err != nil {
		return err
	}
	return dtos.Created(c, created, "Sesi acara ditambahkan.")
}

func (h *EventHandler) UpdateSession(c fiber.Ctx) error {
	e, err := h.authorizeEvent(c, permission.EventsEdit)
	if err != nil {
		return err
	}
	sessionID, err := sessionPathID(c)
	if err != nil {
		return err
	}
	var req sessionInput
	if err = readJSON(c, &req); err != nil {
		return err
	}
	session, err := validateSessionInput(req, -1, "Sesi")
	if err != nil {
		return err
	}
	updated, err := h.repo().UpdateSession(c.Context(), e.ID, sessionID, session)
	if err != nil {
		return err
	}
	return dtos.OK(c, updated)
}

func (h *EventHandler) DeleteSession(c fiber.Ctx) error {
	e, err := h.authorizeEvent(c, permission.EventsEdit)
	if err != nil {
		return err
	}
	sessionID, err := sessionPathID(c)
	if err != nil {
		return err
	}
	if err = h.repo().DeleteSession(c.Context(), e.ID, sessionID); err != nil {
		return err
	}
	return dtos.OK(c, fiber.Map{"id": sessionID, "deleted": true})
}
