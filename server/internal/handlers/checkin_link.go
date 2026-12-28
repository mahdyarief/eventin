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
	"eventin/internal/models"
	"eventin/internal/repositories"
)

// maxCheckinLinkLifetime bounds how long a shared, login-free link can live.
const maxCheckinLinkLifetime = 30 * 24 * time.Hour

// ListCheckinLinks lists the event's public check-in links without tokens.
func (h *EventHandler) ListCheckinLinks(c fiber.Ctx) error {
	event, err := h.authorizeEvent(c, permission.EventsStaff)
	if err != nil {
		return err
	}
	links, err := h.repo().ListCheckinLinks(c.Context(), event.ID)
	if err != nil {
		return err
	}
	c.Set("Cache-Control", "no-store")
	return dtos.OK(c, links)
}

// CreateCheckinLink issues a link; its raw token is in this response only.
func (h *EventHandler) CreateCheckinLink(c fiber.Ctx) error {
	event, err := h.authorizeEvent(c, permission.EventsStaff)
	if err != nil {
		return err
	}
	user, err := lib.ContextGetUID(c)
	if err != nil {
		return err
	}
	var body struct {
		Label     string    `json:"label"`
		Gate      string    `json:"gate"`
		ExpiresAt time.Time `json:"expires_at"`
	}
	if err = readJSON(c, &body); err != nil {
		return err
	}
	link := models.PublicCheckinLink{
		EventID: event.ID, CreatedBy: user, ExpiresAt: body.ExpiresAt,
		Label: strings.TrimSpace(body.Label), Gate: strings.TrimSpace(body.Gate),
	}
	if err = validateCheckinLink(link, time.Now()); err != nil {
		return err
	}
	token := ticketToken()
	created, err := h.repo().CreateCheckinLink(c.Context(), link, token)
	if err != nil {
		return err
	}
	created.Token = token
	c.Set("Cache-Control", "no-store")
	return dtos.Created(c, created, "Tautan check-in dibuat. Salin sekarang; token tidak ditampilkan lagi.")
}

func validateCheckinLink(link models.PublicCheckinLink, now time.Time) error {
	if link.Label == "" || len(link.Label) > 100 {
		return apperr.New(apperr.KindBadRequest, "Isi label tautan (maksimal 100 karakter).")
	}
	if link.Gate == "" || len(link.Gate) > 150 {
		return apperr.New(apperr.KindBadRequest, "Isi gerbang tautan (maksimal 150 karakter).")
	}
	if !link.ExpiresAt.After(now) || link.ExpiresAt.After(now.Add(maxCheckinLinkLifetime)) {
		return apperr.New(apperr.KindBadRequest, "Waktu kedaluwarsa harus di masa depan dan paling lama 30 hari.")
	}
	return nil
}

// RevokeCheckinLink ends a link immediately.
func (h *EventHandler) RevokeCheckinLink(c fiber.Ctx) error {
	event, err := h.authorizeEvent(c, permission.EventsStaff)
	if err != nil {
		return err
	}
	linkID, err := pathParamID(c, "linkId", "tautan check-in")
	if err != nil {
		return err
	}
	if err = h.repo().RevokeCheckinLink(c.Context(), event.ID, linkID); err != nil {
		return err
	}
	return dtos.OK(c, fiber.Map{"id": linkID})
}

// PublicCheckinScan checks a ticket in through a link, without a login. The
// link pins the event and gate; search by attendee is refused so the link
// cannot list who registered.
func (h *EventHandler) PublicCheckinScan(c fiber.Ctx) error {
	raw := c.Params("token")
	if raw == "" || len(raw) > 256 {
		return apperr.New(apperr.KindNotFound, "Tautan check-in tidak valid atau sudah kedaluwarsa.")
	}
	link, err := h.repo().ActiveCheckinLink(c.Context(), raw)
	if err != nil {
		return err
	}
	var body checkInBody
	if err = readJSON(c, &body); err != nil {
		return err
	}
	s := publicLinkScan(link)
	if err = parseCheckInCredential(body, &s); err != nil {
		return err
	}
	if s.RegistrationID != uuid.Nil {
		return apperr.New(apperr.KindBadRequest, "Tautan publik hanya menerima QR atau kode tiket.")
	}
	s.Gate = link.Gate
	if s.RequestID, err = scanRequestID(c.Get("X-Idempotency-Key")); err != nil {
		return err
	}
	result, err := h.repo().CheckIn(c.Context(), s)
	if err != nil {
		return err
	}
	result.RegistrationID = nil
	return respondCheckIn(c, result)
}

// publicLinkScan scans as the link's creator acting as gate staff, so the
// scan log and check-in record who vouched for the volunteer.
func publicLinkScan(link models.ActiveCheckinLink) repositories.Scan {
	return repositories.Scan{
		UserID: link.CreatedBy, EventID: link.EventID,
		GlobalRole: permission.EventRoleStaff, FixedGate: link.Gate,
	}
}
