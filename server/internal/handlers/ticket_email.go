package handlers

import (
	"context"
	"encoding/base64"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/resend/resend-go/v4"
	qrcode "github.com/skip2/go-qrcode"

	"eventin/internal/dtos"
	"eventin/internal/lib/apperr"
	"eventin/internal/models"
)

const pngPrefix = "data:image/png;base64,"

func (h *EventHandler) prepareTicket(ticket *models.Ticket) error {
	png, err := qrcode.Encode(ticket.Token, qrcode.Medium, 384)
	if err != nil {
		return err
	}
	ticket.QR = pngPrefix + base64.StdEncoding.EncodeToString(png)
	return nil
}

// TicketPreview renders a current credential without consuming it.
func (h *EventHandler) TicketPreview(c fiber.Ctx) error {
	var ticket models.Ticket
	var input struct {
		Token string `json:"token"`
	}
	if err := readJSON(c, &input); err != nil {
		return apperr.New(apperr.KindBadRequest, "Token tidak valid.")
	}
	if err := validateTicketToken(input.Token); err != nil {
		return err
	}
	preview, err := h.repo().VerifyTicket(c.Context(), c.Params("slug"), input.Token)
	if err != nil {
		return err
	}
	ticket.Token = input.Token
	if err := h.prepareTicket(&ticket); err != nil {
		return err
	}
	c.Set("Cache-Control", "no-store")
	return dtos.Get(c, fiber.Map{
		"name":               preview.Name,
		"qr":                 ticket.QR,
		"ticket_holder_info": preview.TicketHolderInfo,
		"session_title":      preview.SessionTitle,
		"area":               preview.Area,
		"gate":               preview.Gate,
		"rsvp_status":        preview.RSVPStatus,
		"rsvp_updated_at":    preview.RSVPUpdatedAt,
		"checked_at":         preview.CheckedAt,
	})
}

func (h *EventHandler) ticketLink(slug string, fragment url.Values) string {
	origin := h.app.Config.TicketOrigin()
	return origin + "/e/" + url.PathEscape(slug) + "#" + fragment.Encode()
}

func formatTicketDetails(sessionTitle, area, gate string) string {
	var parts []string
	if sessionTitle != "" {
		parts = append(parts, "Sesi: "+sessionTitle)
	}
	if label := formatTicketArea(area); label != "" {
		parts = append(parts, "Area: "+label)
	}
	if gate != "" {
		parts = append(parts, "Gerbang: "+gate)
	}
	if len(parts) == 0 {
		return ""
	}
	return "\n" + strings.Join(parts, "\n")
}

func (h *EventHandler) sendTicket(email string, ticket models.Ticket) error {
	png, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(ticket.QR, pngPrefix))
	if err != nil {
		return err
	}
	gate := ticket.Gate
	if gate == "" {
		gate = ticket.Event.Gate
	}
	details := formatTicketDetails(ticket.SessionTitle, ticket.Area, gate)
	link := h.ticketLink(ticket.Event.Slug, url.Values{"ticket": {ticket.Token}, "code": {ticket.Code}})
	text := fmt.Sprintf("Assalamu’alaikum %s,\n\nPendaftaran untuk %s di %s berhasil.%s\n\nTunjukkan QR terlampir atau kode %s kepada petugas.\n\nBuka tiket pribadi Anda\n%s\n\nSimpan tiket ini untuk Anda sendiri.", ticket.Name, ticket.Event.Title, ticket.Event.Location, details, ticket.Code, link)
	return h.deliver(email, &resend.SendEmailRequest{Subject: "Tiket Eventin", Text: text, Attachments: []*resend.Attachment{{Filename: "eventin.png", Content: png}}})
}

func (h *EventHandler) sendFamilyTickets(email string, batch models.FamilyTicketBatch) error {
	if len(batch.Tickets) == 0 {
		return nil
	}
	if len(batch.Tickets) == 1 {
		return h.sendTicket(email, batch.Tickets[0])
	}
	first := batch.Tickets[0]
	gate := first.Gate
	if gate == "" {
		gate = batch.Event.Gate
	}
	details := formatTicketDetails(first.SessionTitle, first.Area, gate)
	var body strings.Builder
	fmt.Fprintf(&body, "Assalamu’alaikum,\n\nPendaftaran keluarga (%d tiket) untuk %s di %s berhasil.%s\n\nSetiap anggota memiliki QR dan kode masuk terpisah:\n", len(batch.Tickets), batch.Event.Title, batch.Event.Location, details)
	attachments := make([]*resend.Attachment, 0, len(batch.Tickets))
	for i, ticket := range batch.Tickets {
		png, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(ticket.QR, pngPrefix))
		if err != nil {
			return err
		}
		link := h.ticketLink(batch.Event.Slug, url.Values{"ticket": {ticket.Token}, "code": {ticket.Code}})
		fmt.Fprintf(&body, "\n%d. %s — Kode: %s\n   %s\n", i+1, ticket.Name, ticket.Code, link)
		attachments = append(attachments, &resend.Attachment{
			Filename: fmt.Sprintf("tiket-%d.png", i+1),
			Content:  png,
		})
	}
	body.WriteString("\nTunjukkan QR masing-masing anggota kepada petugas saat check-in.")
	return h.deliver(email, &resend.SendEmailRequest{
		Subject:     fmt.Sprintf("Tiket Keluarga Eventin (%d tiket)", len(batch.Tickets)),
		Text:        body.String(),
		Attachments: attachments,
	})
}

func (h *EventHandler) sendRecovery(email, slug, token string) error {
	link := h.ticketLink(slug, url.Values{"recover": {token}})
	return h.deliver(email, &resend.SendEmailRequest{Subject: "Ganti tiket Eventin", Text: "Buka tautan berikut untuk mengonfirmasi penggantian tiket. QR lama akan berhenti berlaku setelah Anda mengonfirmasi. Abaikan email ini jika Anda tidak meminta penggantian.\n\n" + link})
}

func (h *EventHandler) deliver(email string, msg *resend.SendEmailRequest) error {
	cfg := h.app.Config.Auth
	if !cfg.EmailEnabled() {
		return fmt.Errorf("email delivery disabled")
	}
	msg.From = cfg.EmailFrom
	msg.To = []string{email}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, err := resend.NewClient(cfg.ResendAPIKey).Emails.SendWithContext(ctx, msg)
	return err
}
