package handlers

import (
	"encoding/json"
	"math"
	"net/mail"
	"regexp"
	"strings"
	"time"
	_ "time/tzdata"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"eventin/internal/app"
	"eventin/internal/dtos"
	"eventin/internal/lib/apperr"
	"eventin/internal/lib/permission"
	"eventin/internal/lib/sanitize"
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
	events, err := h.repo().List(c.Context(), uuid.Nil, false)
	if err != nil {
		return err
	}
	decorateEvents(events)
	return dtos.OK(c, models.NewPublicEvents(events))
}

func (h *EventHandler) Detail(c fiber.Ctx) error {
	e, err := h.repo().Public(c.Context(), c.Params("slug"))
	if err != nil {
		return err
	}
	if tmpl, err := h.app.Repositories.WhatsAppTemplate.EffectiveBody(c.Context(), e.ID); err == nil {
		e.WhatsAppTemplate = tmpl
	}
	decorateEvent(&e)
	return dtos.OK(c, models.NewPublicEvent(e))
}

func (h *EventHandler) Manage(c fiber.Ctx) error {
	access, err := callerAccess(c)
	if err != nil {
		return err
	}
	allEvents := seesAllEvents(access)
	profile, err := h.app.Repositories.User.GetByID(c.Context(), access.UserID, allEvents)
	if err != nil {
		return err
	}
	if !profile.CanManage {
		return apperr.ErrForbidden
	}
	events, err := h.repo().List(c.Context(), access.UserID, allEvents)
	if err != nil {
		return err
	}
	for i := range events {
		showAsManager(&events[i], access)
	}
	decorateEvents(events)
	return dtos.OK(c, events)
}

func (h *EventHandler) Summary(c fiber.Ctx) error {
	e, err := h.authorizeEvent(c, permission.EventsView)
	if err != nil {
		return err
	}
	decorateEvent(&e)
	return dtos.OK(c, e)
}

var eventSlug = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

func isValidEventStatus(status string) bool {
	switch status {
	case models.EventStatusDraft, models.EventStatusPublished, models.EventStatusClosed, models.EventStatusCancelled, models.EventStatusArchived:
		return true
	default:
		return false
	}
}

const maxDescriptionBytes = 20_000

func validateEvent(e *models.Event) error {
	e.Title = strings.TrimSpace(e.Title)
	e.Location = strings.TrimSpace(e.Location)
	if e.Title == "" || len(e.Title) > 250 || e.Location == "" || len(e.Location) > 500 || len(e.Speaker) > 250 || len(e.Gate) > 150 {
		return apperr.New(apperr.KindBadRequest, "Periksa judul, lokasi, pemateri dan gerbang acara.")
	}
	if len(e.DescriptionHTML) > maxDescriptionBytes {
		return apperr.New(apperr.KindBadRequest, "Deskripsi acara maksimal 20.000 karakter.")
	}
	e.DescriptionHTML = sanitize.HTML(e.DescriptionHTML)
	if len(e.Slug) > 100 || !eventSlug.MatchString(e.Slug) {
		return apperr.New(apperr.KindBadRequest, "Slug harus menggunakan huruf kecil, angka dan tanda hubung.")
	}
	if !isValidEventStatus(e.Status) {
		return apperr.New(apperr.KindBadRequest, "Status acara tidak valid.")
	}
	if e.ID == uuid.Nil && (e.Status == models.EventStatusCancelled || e.Status == models.EventStatusArchived) {
		return apperr.New(apperr.KindBadRequest, "Acara baru hanya dapat berstatus draf, terbit, atau ditutup.")
	}
	if e.Capacity < 1 || e.Capacity > 2147483647 {
		return apperr.New(apperr.KindBadRequest, "Kuota tidak valid.")
	}
	if e.Price < 0 || e.Price > math.MaxInt32 {
		return apperr.New(apperr.KindBadRequest, "Harga harus berupa rupiah bulat antara 0 dan 2.147.483.647.")
	}
	if err := normalizeEventInfo(e); err != nil {
		return err
	}
	if err := normalizeAreaQuotaSettings(e); err != nil {
		return err
	}
	if err := normalizeFamilySettings(e); err != nil {
		return err
	}
	if err := normalizeWaitlistOfferHours(e); err != nil {
		return err
	}
	if err := normalizeConsumptionSettings(e); err != nil {
		return err
	}
	if e.StartsAt.IsZero() || e.RegistrationOpensAt.IsZero() || !e.RegistrationOpensAt.Before(e.RegistrationClosesAt) {
		return apperr.New(apperr.KindBadRequest, "Periksa waktu pelaksanaan dan periode pendaftaran.")
	}
	if err := checkEventDate("Waktu mulai", e.StartsAt); err != nil {
		return err
	}
	if err := checkEventDate("Waktu buka pendaftaran", e.RegistrationOpensAt); err != nil {
		return err
	}
	if err := checkEventDate("Waktu tutup pendaftaran", e.RegistrationClosesAt); err != nil {
		return err
	}
	if _, err := time.LoadLocation(e.Timezone); err != nil || e.Timezone == "" || e.Timezone == "Local" {
		return apperr.New(apperr.KindBadRequest, "Zona waktu tidak valid.")
	}
	return validateEventCustomization(e)
}

func normalizeCancelReason(raw string) (string, error) {
	reason := strings.TrimSpace(raw)
	if len(reason) > 500 {
		return "", apperr.New(apperr.KindBadRequest, "Alasan pembatalan maksimal 500 karakter.")
	}
	return reason, nil
}

func (h *EventHandler) applySpeakerRef(c fiber.Ctx, e *models.Event) error {
	if e.SpeakerID == nil {
		return nil
	}
	speaker, err := h.app.Repositories.Speaker.Get(c.Context(), *e.SpeakerID)
	if status, _ := apperr.From(err); status == 404 {
		return apperr.New(apperr.KindBadRequest, "Pemateri tidak ditemukan.")
	}
	if err != nil {
		return err
	}
	if strings.TrimSpace(e.Speaker) == "" {
		e.Speaker = strings.TrimSpace(strings.TrimSpace(speaker.Title) + " " + speaker.Name)
	}
	return nil
}

func (h *EventHandler) applyLocationRef(c fiber.Ctx, e *models.Event) error {
	if e.LocationID == nil {
		return nil
	}
	location, err := h.app.Repositories.Location.Get(c.Context(), *e.LocationID)
	if status, _ := apperr.From(err); status == 404 {
		return apperr.New(apperr.KindBadRequest, "Lokasi tidak ditemukan.")
	}
	if err != nil {
		return err
	}
	if strings.TrimSpace(e.Location) == "" {
		e.Location = location.Name
	}
	if strings.TrimSpace(e.Gate) == "" && location.DefaultGate != "" {
		e.Gate = location.DefaultGate
	}
	return nil
}

func (h *EventHandler) resolveEventRefs(c fiber.Ctx, e *models.Event) error {
	if err := h.applySpeakerRef(c, e); err != nil {
		return err
	}
	return h.applyLocationRef(c, e)
}

func (h *EventHandler) Save(c fiber.Ctx) error {
	var e models.Event
	var err error
	if c.Method() == fiber.MethodPatch {
		e, err = h.authorizeEvent(c, permission.EventsEdit)
	}
	if err != nil {
		return keyReachError(c, err)
	}
	write, err := eventWrite(c, e)
	if err != nil {
		return err
	}
	if err = requireVersion(c, &write); err != nil {
		return err
	}
	id, previousStatus := e.ID, e.Status
	if id == uuid.Nil {
		previousStatus = models.EventStatusDraft
	}
	if err = readJSON(c, &e); err != nil {
		return err
	}
	e.ID = id // Only the authorized route may select a row to update.
	if err = h.resolveEventRefs(c, &e); err != nil {
		return err
	}
	if err = validateEvent(&e); err != nil {
		return err
	}
	if e.Status != previousStatus && !eventAllows(c, e, permission.EventsPublish) {
		return apperr.New(apperr.KindForbidden, "Anda tidak berhak mengubah status terbit acara.")
	}
	saved, err := h.repo().Save(c.Context(), e, write)
	if err != nil {
		return err
	}
	e, err = h.savedEvent(c, saved, id == uuid.Nil)
	if err != nil {
		return err
	}
	decorateEvent(&e)
	if id == uuid.Nil {
		return dtos.Created(c, e, "Acara dibuat.")
	}
	if _, syncErr := h.syncEventReminders(c.Context(), e, true); syncErr != nil {
		h.app.Logger.Error("failed to sync event reminders after save", "event_id", e.ID, "error", syncErr)
	}
	return dtos.OK(c, e)
}

// savedEvent reads an event back after Save. A creator may hold
// events.create without events.view, so a new event is read unscoped.
func (h *EventHandler) savedEvent(c fiber.Ctx, id uuid.UUID, created bool) (models.Event, error) {
	if !created {
		return h.authorizeEventID(c, id, permission.EventsEdit)
	}
	access, err := callerAccess(c)
	if err != nil {
		return models.Event{}, err
	}
	e, err := h.repo().Managed(c.Context(), access.UserID, id, true)
	showAsManager(&e, access)
	return e, err
}

func (h *EventHandler) Cancel(c fiber.Ctx) error {
	e, err := h.authorizeEvent(c, permission.EventsPublish)
	if err != nil {
		return err
	}
	body := struct {
		Reason string `json:"reason"`
	}{}
	if len(strings.TrimSpace(string(c.Body()))) > 0 {
		err = readJSON(c, &body)
	}
	if err != nil {
		return err
	}
	reason, err := normalizeCancelReason(body.Reason)
	if err != nil {
		return err
	}
	if err = h.repo().Cancel(c.Context(), e.ID, reason); err != nil {
		return err
	}
	h.cancelPendingReminders(c.Context(), e.ID)
	updated, err := h.authorizeEventID(c, e.ID, permission.EventsView)
	if err != nil {
		return err
	}
	decorateEvent(&updated)
	return dtos.OK(c, updated)
}

func (h *EventHandler) Archive(c fiber.Ctx) error {
	e, err := h.authorizeEvent(c, permission.EventsPublish)
	if err != nil {
		return err
	}
	if err = h.repo().Archive(c.Context(), e.ID); err != nil {
		return err
	}
	h.cancelPendingReminders(c.Context(), e.ID)
	updated, err := h.authorizeEventID(c, e.ID, permission.EventsView)
	if err != nil {
		return err
	}
	decorateEvent(&updated)
	return dtos.OK(c, updated)
}

func (h *EventHandler) Delete(c fiber.Ctx) error {
	e, err := h.authorizeEvent(c, permission.EventsDelete)
	if err != nil {
		return err
	}
	bannerFile, err := h.repo().DeleteDraft(c.Context(), e.ID)
	if err != nil {
		return err
	}
	removeBannerFile(h.bannerDir(), bannerFile)
	return dtos.OK(c, fiber.Map{"id": e.ID, "deleted": true})
}
