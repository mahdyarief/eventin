package handlers

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base32"
	"net/url"
	"regexp"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"eventin/internal/dtos"
	"eventin/internal/lib"
	"eventin/internal/lib/apperr"
	"eventin/internal/lib/permission"
	"eventin/internal/models"
)

var inviteCodePattern = regexp.MustCompile(`^[A-Z0-9-]+$`)

func generateInviteCode() string {
	var raw [5]byte
	rand.Read(raw[:])
	return "INV-" + base32.StdEncoding.EncodeToString(raw[:])[:8]
}

func validateInviteCreate(req *models.InviteCreateRequest) error {
	req.Label = strings.TrimSpace(req.Label)
	if len(req.Label) > 150 {
		return apperr.New(apperr.KindBadRequest, "Label undangan maksimal 150 karakter.")
	}
	req.Code = strings.ToUpper(strings.TrimSpace(req.Code))
	if req.Code == "" {
		req.Code = generateInviteCode()
	}
	if len(req.Code) < 4 || len(req.Code) > 32 || !inviteCodePattern.MatchString(req.Code) {
		return apperr.New(apperr.KindBadRequest, "Kode undangan harus 4–32 karakter (huruf kapital, angka, atau tanda hubung).")
	}
	if req.MaxUses == 0 {
		req.MaxUses = 1
	}
	if req.MaxUses < models.MinInviteMaxUses || req.MaxUses > models.MaxInviteMaxUses {
		return apperr.New(apperr.KindBadRequest, "Batas penggunaan undangan harus antara %d dan %d.", models.MinInviteMaxUses, models.MaxInviteMaxUses)
	}
	return nil
}

func inviteIDParam(c fiber.Ctx) (uuid.UUID, error) {
	id, err := uuid.Parse(c.Params("inviteId"))
	if err != nil || id == uuid.Nil {
		return uuid.Nil, apperr.New(apperr.KindBadRequest, "ID undangan tidak valid.")
	}
	return id, nil
}

func (h *EventHandler) ListInvites(c fiber.Ctx) error {
	event, err := h.authorizeEvent(c, permission.AttendeesManage)
	if err != nil {
		return err
	}
	invites, err := h.repo().ListInvites(c.Context(), event.ID)
	if err != nil {
		return err
	}
	c.Set("Cache-Control", "no-store")
	return dtos.OK(c, invites)
}

func (h *EventHandler) CreateInvite(c fiber.Ctx) error {
	event, err := h.authorizeEvent(c, permission.AttendeesManage)
	if err != nil {
		return err
	}
	var req models.InviteCreateRequest
	if err = readJSON(c, &req); err != nil {
		return err
	}
	if err = validateInviteCreate(&req); err != nil {
		return err
	}
	userID, err := lib.ContextGetUID(c)
	if err != nil {
		return apperr.ErrUnauthorized
	}
	token := ticketToken()
	sum := sha256.Sum256([]byte(token))
	invite, err := h.repo().CreateInvite(c.Context(), event.ID, userID, req, sum[:])
	if err != nil {
		return err
	}
	inviteURL := h.ticketLink(event.Slug, url.Values{"invite": {token}})
	c.Set("Cache-Control", "no-store")
	return dtos.Created(c, models.InviteCreateResult{
		Invite:    invite,
		Token:     token,
		InviteURL: inviteURL,
	}, "Undangan dibuat.")
}

func (h *EventHandler) RevokeInvite(c fiber.Ctx) error {
	event, err := h.authorizeEvent(c, permission.AttendeesManage)
	if err != nil {
		return err
	}
	inviteID, err := inviteIDParam(c)
	if err != nil {
		return err
	}
	invite, err := h.repo().RevokeInvite(c.Context(), event.ID, inviteID)
	if err != nil {
		return err
	}
	c.Set("Cache-Control", "no-store")
	return dtos.OK(c, invite)
}

func (h *EventHandler) PreviewInvite(c fiber.Ctx) error {
	var body struct {
		Code  string `json:"code"`
		Token string `json:"token"`
	}
	if err := readJSON(c, &body); err != nil {
		return err
	}
	preview, err := h.repo().PreviewInvite(c.Context(), c.Params("slug"), body.Code, body.Token)
	if err != nil {
		return err
	}
	c.Set("Cache-Control", "no-store")
	return dtos.OK(c, preview)
}
