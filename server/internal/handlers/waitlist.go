package handlers

import (
	"fmt"
	"net/url"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/resend/resend-go/v4"

	"eventin/internal/dtos"
	"eventin/internal/lib/apperr"
	"eventin/internal/lib/eventdate"
	"eventin/internal/lib/permission"
	"eventin/internal/models"
)

func normalizeWaitlistOfferHours(e *models.Event) error {
	if e.WaitlistOfferHours == 0 {
		e.WaitlistOfferHours = models.DefaultWaitlistOfferHours
		return nil
	}
	if e.WaitlistOfferHours < models.MinWaitlistOfferHours || e.WaitlistOfferHours > models.MaxWaitlistOfferHours {
		return apperr.New(
			apperr.KindBadRequest,
			"Batas waktu klaim daftar tunggu harus antara %d dan %d jam.",
			models.MinWaitlistOfferHours, models.MaxWaitlistOfferHours,
		)
	}
	return nil
}

func validateWaitlistJoinRequest(req *models.WaitlistJoinRequest) error {
	req.Name = strings.TrimSpace(req.Name)
	req.Phone = strings.TrimSpace(req.Phone)
	if req.Name == "" || len(req.Name) > 150 || len(req.Phone) > 32 {
		return apperr.New(apperr.KindBadRequest, "Periksa nama dan nomor telepon.")
	}
	email, err := normalizeEmail(req.Email)
	if err != nil {
		return err
	}
	req.Email = email
	return nil
}

func waitlistOfferText(event models.Event, entry models.WaitlistEntry, link string) string {
	deadline := ""
	if entry.OfferExpiresAt != nil {
		deadline = eventdate.Format(*entry.OfferExpiresAt, event.Timezone, "", "")
	}
	return fmt.Sprintf(
		"Assalamu’alaikum %s,\n\nSatu tempat tersedia untuk %s di %s.\nSilakan klaim tiket Anda sebelum %s melalui tautan berikut:\n%s\n\nJika tidak diklaim hingga batas waktu berakhir, tempat akan ditawarkan kepada antrean berikutnya.",
		entry.Name, event.Title, event.Location, deadline, link,
	)
}

func (h *EventHandler) sendWaitlistOffer(event models.Event, dispatch *models.WaitlistOfferDispatch) bool {
	if dispatch == nil || dispatch.ClaimToken == "" {
		return false
	}
	link := h.ticketLink(event.Slug, url.Values{"waitlist": {dispatch.ClaimToken}})
	return h.deliver(dispatch.Entry.Email, &resend.SendEmailRequest{
		Subject: "Tempat Tersedia — " + event.Title,
		Text:    waitlistOfferText(event, dispatch.Entry, link),
	}) == nil
}

func (h *EventHandler) JoinWaitlist(c fiber.Ctx) error {
	var req models.WaitlistJoinRequest
	if err := readJSON(c, &req); err != nil {
		return err
	}
	if err := validateWaitlistJoinRequest(&req); err != nil {
		return err
	}
	slug := c.Params("slug")
	event, err := h.repo().Public(c.Context(), slug)
	if err != nil {
		return err
	}
	if err = checkRequiredPhone(event, req.Phone); err != nil {
		return err
	}
	req.Answers, err = ValidateAnswers(event.FormFields, req.Answers)
	if err != nil {
		return err
	}
	entry, _, err := h.repo().JoinWaitlist(c.Context(), slug, req)
	if err != nil {
		return err
	}
	return dtos.Created(c, entry, "Anda telah masuk ke daftar tunggu.")
}

func (h *EventHandler) PreviewWaitlistOffer(c fiber.Ctx) error {
	var input struct {
		Token string `json:"token"`
	}
	if err := readJSON(c, &input); err != nil {
		return err
	}
	if err := validateTicketToken(input.Token); err != nil {
		return err
	}
	preview, err := h.repo().PreviewWaitlistOffer(c.Context(), c.Params("slug"), input.Token)
	if err != nil {
		return err
	}
	c.Set("Cache-Control", "no-store")
	return dtos.Get(c, preview)
}

func (h *EventHandler) ClaimWaitlistOffer(c fiber.Ctx) error {
	var input struct {
		Token string `json:"token"`
	}
	if err := readJSON(c, &input); err != nil {
		return err
	}
	if err := validateTicketToken(input.Token); err != nil {
		return err
	}
	ticket := newTicket()
	event, entry, assigned, err := h.repo().ClaimWaitlistOffer(c.Context(), c.Params("slug"), input.Token, ticket.Token, ticket.Code)
	if err != nil {
		return err
	}
	ticket.Name = entry.Name
	ticket.Event = event
	ticket.SessionID = assigned.SessionID
	ticket.SessionTitle = assigned.SessionTitle
	ticket.Area = assigned.Area
	ticket.Gate = assigned.Gate
	if event.RequireApproval {
		pending := models.Ticket{
			Name:            entry.Name,
			SessionID:       assigned.SessionID,
			SessionTitle:    assigned.SessionTitle,
			Area:            assigned.Area,
			Gate:            assigned.Gate,
			ApprovalStatus:  models.ApprovalStatusPending,
			PendingApproval: true,
			Event:           event,
		}
		c.Set("Cache-Control", "no-store")
		return dtos.Created(c, pending, "Pendaftaran dari daftar tunggu diterima dan menunggu persetujuan admin.")
	}
	if err = h.prepareTicket(&ticket); err != nil {
		return err
	}
	ticket.EmailSent = h.sendTicket(entry.Email, ticket) == nil
	c.Set("Cache-Control", "no-store")
	return dtos.Created(c, ticket, "Tiket berhasil diklaim dari daftar tunggu.")
}

func (h *EventHandler) ListWaitlist(c fiber.Ctx) error {
	event, err := h.authorizeEvent(c, permission.AttendeesManage)
	if err != nil {
		return err
	}
	entries, err := h.repo().ListWaitlist(c.Context(), event.ID)
	if err != nil {
		return err
	}
	c.Set("Cache-Control", "no-store")
	return dtos.OK(c, entries)
}

func (h *EventHandler) AdvanceWaitlist(c fiber.Ctx) error {
	event, err := h.authorizeEvent(c, permission.AttendeesManage)
	if err != nil {
		return err
	}
	expiredCount, offers, err := h.repo().AdvanceWaitlist(c.Context(), event.ID)
	if err != nil {
		return err
	}
	result := models.WaitlistAdvanceResult{
		ExpiredCount: expiredCount,
		OfferedCount: len(offers),
		Entries:      make([]models.WaitlistAdvanceOffer, 0, len(offers)),
	}
	for i := range offers {
		sent := h.sendWaitlistOffer(event, &offers[i])
		result.Entries = append(result.Entries, models.WaitlistAdvanceOffer{
			ID:             offers[i].Entry.ID,
			Name:           offers[i].Entry.Name,
			Email:          offers[i].Entry.Email,
			OfferExpiresAt: offers[i].Entry.OfferExpiresAt,
			EmailSent:      sent,
		})
	}
	msg := fmt.Sprintf("%d penawaran kedaluwarsa, %d tempat ditawarkan.", result.ExpiredCount, result.OfferedCount)
	return dtos.Response(c, fiber.StatusOK, result, nil, msg)
}
