package handlers

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"net/mail"
	"regexp"
	"strings"
	"time"
	_ "time/tzdata"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"eventin/internal/app"
	"eventin/internal/dtos"
	"eventin/internal/lib"
	"eventin/internal/lib/apperr"
	"eventin/internal/models"
	"eventin/internal/repositories"
)

type EventHandler struct{ app *app.Application }

func (h *EventHandler) repo() *repositories.EventRepository { return &h.app.Repositories.Event }

func readJSON(c fiber.Ctx, body any) error {
	if err := json.Unmarshal(c.Body(), body); err != nil {
		return apperr.New(apperr.KindBadRequest, "Format data tidak valid.")
	}
	return nil
}

func normalizeEmail(email string) (string, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email || len(email) > 254 {
		return "", apperr.New(apperr.KindBadRequest, "Masukkan email yang valid.")
	}
	return email, nil
}

func (h *EventHandler) List(c fiber.Ctx) error {
	events, err := h.repo().List(c.Context(), uuid.Nil)
	if err != nil {
		return err
	}
	return dtos.OK(c, events)
}

func (h *EventHandler) Detail(c fiber.Ctx) error {
	e, err := h.repo().Public(c.Context(), c.Params("slug"))
	if err != nil {
		return err
	}
	return dtos.OK(c, e)
}

func (h *EventHandler) Manage(c fiber.Ctx) error {
	user, err := lib.ContextGetUID(c)
	if err != nil || user == uuid.Nil {
		return apperr.ErrUnauthorized
	}
	profile, err := h.app.Repositories.User.GetByID(c.Context(), user)
	if err != nil {
		return err
	}
	if !profile.CanManage {
		return apperr.ErrForbidden
	}
	events, err := h.repo().List(c.Context(), user)
	if err != nil {
		return err
	}
	return dtos.OK(c, events)
}

func (h *EventHandler) managed(c fiber.Ctx, managerOnly bool) (models.Event, error) {
	id, err := pathID(c, "event")
	if err != nil {
		return models.Event{}, err
	}
	user, err := lib.ContextGetUID(c)
	if err != nil {
		return models.Event{}, apperr.ErrUnauthorized
	}
	e, err := h.repo().Managed(c.Context(), user, id)
	if err == nil && managerOnly && e.Role != "manager" {
		return e, apperr.ErrForbidden
	}
	return e, err
}

func (h *EventHandler) Summary(c fiber.Ctx) error {
	e, err := h.managed(c, false)
	if err != nil {
		return err
	}
	return dtos.OK(c, e)
}

var eventSlug = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

func validateEvent(e *models.Event) error {
	e.Title = strings.TrimSpace(e.Title)
	e.Location = strings.TrimSpace(e.Location)
	if e.Title == "" || len(e.Title) > 250 || e.Location == "" || len(e.Location) > 500 || len(e.Speaker) > 250 || len(e.Gate) > 150 {
		return apperr.New(apperr.KindBadRequest, "Periksa judul, lokasi, pemateri dan gerbang acara.")
	}
	if len(e.Slug) > 100 || !eventSlug.MatchString(e.Slug) {
		return apperr.New(apperr.KindBadRequest, "Slug harus menggunakan huruf kecil, angka dan tanda hubung.")
	}
	if e.Status != "draft" && e.Status != "published" && e.Status != "closed" {
		return apperr.New(apperr.KindBadRequest, "Status acara tidak valid.")
	}
	if e.Capacity < 1 || e.Capacity > 2147483647 {
		return apperr.New(apperr.KindBadRequest, "Kuota tidak valid.")
	}
	if e.StartsAt.IsZero() || e.RegistrationOpensAt.IsZero() || !e.RegistrationOpensAt.Before(e.RegistrationClosesAt) {
		return apperr.New(apperr.KindBadRequest, "Periksa waktu pelaksanaan dan periode pendaftaran.")
	}
	if _, err := time.LoadLocation(e.Timezone); err != nil || e.Timezone == "" || e.Timezone == "Local" {
		return apperr.New(apperr.KindBadRequest, "Zona waktu tidak valid.")
	}
	return nil
}

func (h *EventHandler) Save(c fiber.Ctx) error {
	var e models.Event
	var err error
	if c.Method() == fiber.MethodPatch {
		e, err = h.managed(c, true)
	}
	if err != nil {
		return err
	}
	id := e.ID
	if err = readJSON(c, &e); err != nil {
		return err
	}
	e.ID = id // Only the authorized route may select a row to update.
	if err = validateEvent(&e); err != nil {
		return err
	}
	saved, err := h.repo().Save(c.Context(), e)
	if err != nil {
		return err
	}
	uid, err := lib.ContextGetUID(c)
	if err != nil {
		return err
	}
	e, err = h.repo().Managed(c.Context(), uid, saved)
	if err != nil {
		return err
	}
	if id == uuid.Nil {
		return dtos.Created(c, e, "Acara dibuat.")
	}
	return dtos.OK(c, e)
}

func (h *EventHandler) Staff(c fiber.Ctx) error {
	e, err := h.managed(c, true)
	if err != nil {
		return err
	}
	body := struct{ Email, Role string }{Role: "staff"}
	if err = readJSON(c, &body); err != nil {
		return err
	}
	email, err := normalizeEmail(body.Email)
	if err != nil {
		return err
	}
	if body.Role != "staff" && body.Role != "manager" {
		return apperr.New(apperr.KindBadRequest, "Peran tidak valid.")
	}
	if err = h.repo().Assign(c.Context(), e.ID, email, body.Role); err != nil {
		return err
	}
	return dtos.OK(c, fiber.Map{"email": email, "role": body.Role})
}

func safeCSV(value string) string {
	trimmed := strings.TrimSpace(value)
	if trimmed != "" && strings.ContainsRune("=+-@", rune(trimmed[0])) {
		return "'" + value
	}
	return value
}

func (h *EventHandler) Export(c fiber.Ctx) error {
	e, err := h.managed(c, true)
	if err != nil {
		return err
	}
	people, err := h.repo().Attendees(c.Context(), e.ID, repositories.AttendeeFilter{})
	if err != nil {
		return err
	}
	var buf bytes.Buffer
	writer := csv.NewWriter(&buf)
	if err = writer.Write([]string{"Nama", "Email", "WhatsApp", "Waktu masuk", "Gerbang"}); err != nil {
		return err
	}
	loc, err := time.LoadLocation(e.Timezone)
	if err != nil {
		return err
	}
	for _, p := range people {
		entered := ""
		if p.CheckedAt != nil {
			entered = p.CheckedAt.In(loc).Format(time.RFC3339)
		}
		if err = writer.Write([]string{safeCSV(p.Name), safeCSV(p.Email), safeCSV(p.Phone), entered, safeCSV(p.Gate)}); err != nil {
			return err
		}
	}
	writer.Flush()
	if err = writer.Error(); err != nil {
		return err
	}
	c.Set("Cache-Control", "no-store")
	c.Attachment(e.Slug + ".csv")
	c.Set("Content-Type", "text/csv; charset=utf-8")
	return c.Send(buf.Bytes())
}
