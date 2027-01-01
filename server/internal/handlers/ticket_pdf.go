package handlers

import (
	"fmt"
	"strconv"

	"github.com/gofiber/fiber/v3"

	"eventin/internal/lib/apperr"
	"eventin/internal/lib/emailtpl"
	"eventin/internal/lib/permission"
	"eventin/internal/lib/ticketpdf"
	"eventin/internal/repositories"
)

const (
	pdfContentType = "application/pdf"
	zipContentType = "application/zip"
)

func toTicketPDFData(org emailtpl.TemplateData, t repositories.ExportableTicket) ticketpdf.TicketData {
	return ticketpdf.TicketData{
		OrganizerAppName: org.OrganizerAppName,
		OrganizerName:    org.OrganizerName,
		OrganizerContact: org.OrganizerContact,
		ThemeColor:       t.ThemeColor,
		EventTitle:       t.EventTitle,
		EventSlug:        t.EventSlug,
		Speaker:          t.Speaker,
		StartsAt:         t.StartsAt,
		Timezone:         t.Timezone,
		HijriDate:        t.HijriDate,
		EndTimeLabel:     t.EndTimeLabel,
		Price:            t.Price,
		Location:         t.Location,
		AttendeeName:     t.AttendeeName,
		SessionTitle:     t.SessionTitle,
		Area:             t.Area,
		Gate:             t.Gate,
		Code:             t.Code,
		Token:            t.Token,
	}
}

func sendPDF(c fiber.Ctx, filename string, data []byte) error {
	c.Set("Cache-Control", "no-store")
	c.Attachment(filename)
	c.Set("Content-Type", pdfContentType)
	return c.Send(data)
}

func sendZIP(c fiber.Ctx, filename string, data []byte) error {
	c.Set("Cache-Control", "no-store")
	c.Attachment(filename)
	c.Set("Content-Type", zipContentType)
	return c.Send(data)
}

func noExportableTicketsErr(skipped int) error {
	if skipped > 0 {
		return apperr.New(apperr.KindConflict, "Semua tiket aktif merupakan tiket lama tanpa kredensial QR tersimpan. Kirim ulang tiket untuk membuat PDF/QR massal.")
	}
	return apperr.New(apperr.KindNotFound, "Belum ada tiket aktif untuk diunduh.")
}

// DownloadTicketPDF serves a branded single-ticket PDF validated by raw token (public).
func (h *EventHandler) DownloadTicketPDF(c fiber.Ctx) error {
	var input struct {
		Token string `json:"token"`
		Code  string `json:"code"`
	}
	if err := readJSON(c, &input); err != nil {
		return apperr.New(apperr.KindBadRequest, "Token tidak valid.")
	}
	if err := validateTicketToken(input.Token); err != nil {
		return err
	}
	item, err := h.repo().TicketForPublicPDF(c.Context(), c.Params("slug"), input.Token, input.Code)
	if err != nil {
		return err
	}
	org := h.organizerData(c.Context())
	pdfBytes, err := ticketpdf.RenderSingle(toTicketPDFData(org, item))
	if err != nil {
		return err
	}
	namePart := ticketpdf.SafeFilename(item.AttendeeName, "tiket")
	return sendPDF(c, fmt.Sprintf("tiket-%s-%s.pdf", item.EventSlug, namePart), pdfBytes)
}

// DownloadAttendeeTicketPDF serves a branded single-ticket PDF for an event manager.
func (h *EventHandler) DownloadAttendeeTicketPDF(c fiber.Ctx) error {
	e, err := h.authorizeEvent(c, permission.AttendeesManage)
	if err != nil {
		return err
	}
	regID, err := pathParamID(c, "registrationId", "registration")
	if err != nil {
		return err
	}
	item, err := h.repo().TicketForAdminPDF(c.Context(), e.ID, regID)
	if err != nil {
		return err
	}
	org := h.organizerData(c.Context())
	pdfBytes, err := ticketpdf.RenderSingle(toTicketPDFData(org, item))
	if err != nil {
		return err
	}
	namePart := ticketpdf.SafeFilename(item.AttendeeName, "tiket")
	return sendPDF(c, fmt.Sprintf("tiket-%s-%s.pdf", e.Slug, namePart), pdfBytes)
}

// ExportTicketsPDF returns a combined multi-page PDF of all active tickets for an event.
func (h *EventHandler) ExportTicketsPDF(c fiber.Ctx) error {
	e, err := h.authorizeEvent(c, permission.AttendeesExport)
	if err != nil {
		return err
	}
	items, skipped, err := h.repo().ActiveTicketsForExport(c.Context(), e.ID)
	if err != nil {
		return err
	}
	if len(items) == 0 {
		return noExportableTicketsErr(skipped)
	}
	org := h.organizerData(c.Context())
	tickets := make([]ticketpdf.TicketData, 0, len(items))
	for _, item := range items {
		tickets = append(tickets, toTicketPDFData(org, item))
	}
	pdfBytes, err := ticketpdf.RenderBulk(tickets)
	if err != nil {
		return err
	}
	if skipped > 0 {
		c.Set("X-Skipped-Legacy-Tickets", strconv.Itoa(skipped))
	}
	return sendPDF(c, fmt.Sprintf("tiket-semua-%s.pdf", e.Slug), pdfBytes)
}

// ExportTicketsQRZip returns a ZIP archive containing PNG QR images for all active tickets.
func (h *EventHandler) ExportTicketsQRZip(c fiber.Ctx) error {
	e, err := h.authorizeEvent(c, permission.AttendeesExport)
	if err != nil {
		return err
	}
	items, skipped, err := h.repo().ActiveTicketsForExport(c.Context(), e.ID)
	if err != nil {
		return err
	}
	if len(items) == 0 {
		return noExportableTicketsErr(skipped)
	}
	org := h.organizerData(c.Context())
	tickets := make([]ticketpdf.TicketData, 0, len(items))
	for _, item := range items {
		tickets = append(tickets, toTicketPDFData(org, item))
	}
	zipBytes, err := ticketpdf.RenderQRZip(tickets)
	if err != nil {
		return err
	}
	if skipped > 0 {
		c.Set("X-Skipped-Legacy-Tickets", strconv.Itoa(skipped))
	}
	return sendZIP(c, fmt.Sprintf("qr-tiket-%s.zip", e.Slug), zipBytes)
}

func sendInlinePDF(c fiber.Ctx, filename string, data []byte) error {
	c.Set("Cache-Control", "no-store")
	c.Set("Content-Disposition", fmt.Sprintf("inline; filename=%q", filename))
	c.Set("Content-Type", pdfContentType)
	return c.Send(data)
}

// DownloadAttendeeBadgePDF serves a cut-ready single name badge PDF for on-site printing.
// Accessible to both check-in staff and event managers.
func (h *EventHandler) DownloadAttendeeBadgePDF(c fiber.Ctx) error {
	e, err := h.authorizeEvent(c, permission.AttendeesView)
	if err != nil {
		return err
	}
	regID, err := pathParamID(c, "registrationId", "registration")
	if err != nil {
		return err
	}
	item, err := h.repo().BadgeForAdminPDF(c.Context(), e.ID, regID)
	if err != nil {
		return err
	}
	org := h.organizerData(c.Context())
	pdfBytes, err := ticketpdf.RenderBadgeSingle(toTicketPDFData(org, item))
	if err != nil {
		return err
	}
	namePart := ticketpdf.SafeFilename(item.AttendeeName, "peserta")
	return sendInlinePDF(c, fmt.Sprintf("tanda-nama-%s-%s.pdf", e.Slug, namePart), pdfBytes)
}

// ExportBadgesPDF serves a multi-page A4 PDF grid (4 badges/page) for bulk on-site printing.
func (h *EventHandler) ExportBadgesPDF(c fiber.Ctx) error {
	e, err := h.authorizeEvent(c, permission.AttendeesExport)
	if err != nil {
		return err
	}
	items, err := h.repo().ActiveBadgesForExport(c.Context(), e.ID)
	if err != nil {
		return err
	}
	if len(items) == 0 {
		return apperr.New(apperr.KindNotFound, "Belum ada peserta aktif untuk dicetak tanda namanya.")
	}
	org := h.organizerData(c.Context())
	tickets := make([]ticketpdf.TicketData, 0, len(items))
	for _, item := range items {
		tickets = append(tickets, toTicketPDFData(org, item))
	}
	pdfBytes, err := ticketpdf.RenderBadgeBulk(tickets)
	if err != nil {
		return err
	}
	return sendInlinePDF(c, fmt.Sprintf("tanda-nama-%s.pdf", e.Slug), pdfBytes)
}
