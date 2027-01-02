package handlers

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"html"
	"net/url"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/resend/resend-go/v4"
	qrcode "github.com/skip2/go-qrcode"

	"eventin/internal/dtos"
	"eventin/internal/lib/apperr"
	"eventin/internal/lib/emailqueue"
	"eventin/internal/lib/emailtpl"
	"eventin/internal/lib/eventdate"
	"eventin/internal/lib/rupiah"
	"eventin/internal/models"
	"eventin/internal/repositories"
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

func (h *EventHandler) organizerData(ctx context.Context) emailtpl.TemplateData {
	org, err := h.app.Repositories.Organizer.Get(ctx)
	if err != nil || org == nil {
		return emailtpl.TemplateData{OrganizerAppName: "Eventin", OrganizerName: "Eventin"}
	}
	return emailtpl.TemplateData{
		OrganizerAppName: org.AppName,
		OrganizerName:    org.Name,
		OrganizerContact: org.Contact,
	}
}

func eventSchedule(e models.Event) string {
	return eventdate.Format(e.StartsAt, e.Timezone, e.HijriDate, e.EndTimeLabel)
}

func (h *EventHandler) enqueueEmailJob(ctx context.Context, eventID uuid.UUID, kind, recipient, subject string, payload emailqueue.JobPayload) error {
	raw, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	_, err = h.app.Repositories.EmailJob.Enqueue(ctx, repositories.EmailJobEnqueueInput{
		EventID:     eventID,
		Kind:        kind,
		Recipient:   recipient,
		Subject:     subject,
		Payload:     raw,
		MaxAttempts: emailqueue.DefaultMaxAttempts,
	})
	return err
}

func (h *EventHandler) sendTicket(email string, ticket models.Ticket) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	gate := ticket.Gate
	if gate == "" {
		gate = ticket.Event.Gate
	}
	data := h.organizerData(ctx)
	data.Name = ticket.Name
	data.Event = ticket.Event.Title
	data.Time = eventSchedule(ticket.Event)
	data.Price = rupiah.Format(ticket.Event.Price)
	data.Location = ticket.Event.Location
	data.Session = ticket.SessionTitle
	data.Area = formatTicketArea(ticket.Area)
	data.Gate = gate
	data.Code = ticket.Code
	data.TicketURL = h.ticketLink(ticket.Event.Slug, url.Values{"ticket": {ticket.Token}, "code": {ticket.Code}})

	subjTmpl, bodyTmpl, err := h.app.Repositories.EmailTemplate.Effective(ctx, ticket.Event.ID)
	if err != nil {
		subjTmpl, bodyTmpl = emailtpl.DefaultSubject, emailtpl.DefaultBodyHTML
	}
	rendered := emailtpl.RenderDocument(subjTmpl, bodyTmpl, data)

	payload := emailqueue.JobPayload{
		Text:        rendered.Text,
		HTML:        rendered.HTML,
		Attachments: []emailqueue.TicketAttachmentSpec{{Filename: emailqueue.QRAttachmentName, Token: ticket.Token}},
	}
	if err := h.enqueueEmailJob(ctx, ticket.Event.ID, emailqueue.KindTicket, email, rendered.Subject, payload); err != nil {
		return err
	}
	h.maybeSyncTicketReminders(ctx, ticket.Event)
	return nil
}

func (h *EventHandler) sendFamilyTickets(email string, batch models.FamilyTicketBatch) error {
	if len(batch.Tickets) == 0 {
		return nil
	}
	if len(batch.Tickets) == 1 {
		return h.sendTicket(email, batch.Tickets[0])
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	first := batch.Tickets[0]
	gate := first.Gate
	if gate == "" {
		gate = batch.Event.Gate
	}
	data := h.organizerData(ctx)
	data.Event = batch.Event.Title
	data.Time = eventSchedule(batch.Event)
	data.Price = rupiah.Format(batch.Event.Price)
	data.Location = batch.Event.Location
	data.Session = first.SessionTitle
	data.Area = formatTicketArea(first.Area)
	data.Gate = gate

	var textBuf strings.Builder
	var htmlBuf strings.Builder
	fmt.Fprintf(&textBuf, "Assalamu’alaikum,\n\nPendaftaran keluarga (%d tiket) untuk %s di %s berhasil.\nWaktu: %s\nHTM: %s\n\nSetiap anggota memiliki QR dan kode masuk terpisah:\n", len(batch.Tickets), batch.Event.Title, batch.Event.Location, data.Time, data.Price)
	fmt.Fprintf(&htmlBuf, "<p>Assalamu’alaikum,</p><p>Pendaftaran keluarga (<strong>%d tiket</strong>) untuk <strong>%s</strong> di %s berhasil.</p><p>Waktu: %s<br />HTM: %s</p><ol>", len(batch.Tickets), html.EscapeString(batch.Event.Title), html.EscapeString(batch.Event.Location), html.EscapeString(data.Time), data.Price)

	attachments := make([]emailqueue.TicketAttachmentSpec, 0, len(batch.Tickets))
	for i, ticket := range batch.Tickets {
		link := h.ticketLink(batch.Event.Slug, url.Values{"ticket": {ticket.Token}, "code": {ticket.Code}})
		fmt.Fprintf(&textBuf, "\n%d. %s — Kode: %s\n   %s\n", i+1, ticket.Name, ticket.Code, link)
		fmt.Fprintf(&htmlBuf, `<li><strong>%s</strong> — Kode: <code>%s</code><br /><a href="%s" target="_blank" rel="noopener noreferrer" style="color:#0f766e;">Buka tiket QR</a></li>`, html.EscapeString(ticket.Name), html.EscapeString(ticket.Code), html.EscapeString(link))
		attachments = append(attachments, emailqueue.TicketAttachmentSpec{
			Filename: fmt.Sprintf("tiket-%d.png", i+1),
			Token:    ticket.Token,
		})
	}
	textBuf.WriteString("\nTunjukkan QR masing-masing anggota kepada petugas saat check-in.")
	htmlBuf.WriteString("</ol><p>Tunjukkan QR masing-masing anggota kepada petugas saat check-in.</p>")

	subject := fmt.Sprintf("Tiket Keluarga (%d tiket) — %s", len(batch.Tickets), batch.Event.Title)
	if err := h.enqueueEmailJob(ctx, batch.Event.ID, emailqueue.KindFamilyTickets, email, subject, emailqueue.JobPayload{
		Text:        textBuf.String(),
		HTML:        emailtpl.WrapBrandedHTML(subject, htmlBuf.String(), data),
		Attachments: attachments,
	}); err != nil {
		return err
	}
	h.maybeSyncTicketReminders(ctx, batch.Event)
	return nil
}

func (h *EventHandler) sendRecovery(eventID uuid.UUID, email, slug, token string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	link := h.ticketLink(slug, url.Values{"recover": {token}})
	text := "Buka tautan berikut untuk mengonfirmasi penggantian tiket. QR lama akan berhenti berlaku setelah Anda mengonfirmasi. Abaikan email ini jika Anda tidak meminta penggantian.\n\n" + link
	data := h.organizerData(ctx)
	data.TicketURL = link
	bodyHTML := "<p>Buka tautan berikut untuk mengonfirmasi penggantian tiket. QR lama akan berhenti berlaku setelah Anda mengonfirmasi.</p><p>Abaikan email ini jika Anda tidak meminta penggantian.</p>"
	subject := emailtpl.RenderSubject("Ganti tiket {{organizer}}", data)
	return h.enqueueEmailJob(ctx, eventID, emailqueue.KindRecovery, email, subject, emailqueue.JobPayload{
		Text: text,
		HTML: emailtpl.WrapBrandedHTML(subject, bodyHTML, data),
	})
}

func (h *EventHandler) deliver(email string, msg *resend.SendEmailRequest) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	data := h.organizerData(ctx)
	bodyHTML := "<p>" + strings.ReplaceAll(html.EscapeString(msg.Text), "\n", "<br />") + "</p>"
	return h.enqueueEmailJob(ctx, uuid.Nil, emailqueue.KindGeneric, email, msg.Subject, emailqueue.JobPayload{
		Text: msg.Text,
		HTML: emailtpl.WrapBrandedHTML(msg.Subject, bodyHTML, data),
	})
}
