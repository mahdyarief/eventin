package handlers

import (
	"fmt"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"eventin/internal/app"
	"eventin/internal/dtos"
	"eventin/internal/lib"
	"eventin/internal/lib/apperr"
	"eventin/internal/lib/ticketpdf"
	"eventin/internal/models"
	"eventin/internal/repositories"
)

type seriesHandler struct {
	app *app.Application
}

func (h *seriesHandler) repo() *repositories.EventSeriesRepository {
	return &h.app.Repositories.EventSeries
}

func normalizeSeriesSlug(raw, title string) string {
	source := strings.TrimSpace(raw)
	if source == "" {
		source = title
	}
	return ticketpdf.SafeFilename(source, "seri-kajian")
}

func normalizeEventSeries(body dtos.EventSeriesBody) (models.EventSeries, error) {
	title := strings.TrimSpace(body.Title)
	if title == "" || len(title) > 250 {
		return models.EventSeries{}, apperr.New(apperr.KindBadRequest, "Judul seri kajian wajib diisi (maksimal 250 karakter).")
	}
	desc := strings.TrimSpace(body.Description)
	if len(desc) > 1000 {
		return models.EventSeries{}, apperr.New(apperr.KindBadRequest, "Deskripsi seri maksimal 1000 karakter.")
	}
	threshold := body.CertificateThresholdPercent
	if threshold == 0 {
		threshold = models.DefaultCertificateThresholdPercent
	}
	if threshold < models.MinCertificateThresholdPercent || threshold > models.MaxCertificateThresholdPercent {
		return models.EventSeries{}, apperr.New(apperr.KindBadRequest, "Ambang kehadiran sertifikat harus antara 1 sampai 100 persen.")
	}
	signerName := strings.TrimSpace(body.CertificateSignerName)
	signerTitle := strings.TrimSpace(body.CertificateSignerTitle)
	themeColor := strings.TrimSpace(body.ThemeColor)
	if len(signerName) > 150 || len(signerTitle) > 150 {
		return models.EventSeries{}, apperr.New(apperr.KindBadRequest, "Nama dan jabatan penanda tangan maksimal 150 karakter.")
	}
	if len(themeColor) > 20 {
		return models.EventSeries{}, apperr.New(apperr.KindBadRequest, "Warna tema tidak valid.")
	}
	return models.EventSeries{
		Slug:                        normalizeSeriesSlug(body.Slug, title),
		Title:                       title,
		Description:                 desc,
		CertificateThresholdPercent: threshold,
		CertificateEnabled:          body.CertificateEnabled,
		CertificateSignerName:       signerName,
		CertificateSignerTitle:      signerTitle,
		ThemeColor:                  themeColor,
	}, nil
}

func (h *seriesHandler) List(c fiber.Ctx) error {
	var q dtos.ListQuery
	if err := lib.ValidateRequestQuery(c, &q); err != nil {
		return err
	}
	q.Clamp()

	params := listParams(q)
	items, err := h.repo().List(c.Context(), params)
	if err != nil {
		return err
	}
	total, err := h.repo().Count(c.Context(), params)
	if err != nil {
		return err
	}
	return dtos.List(c, items, dtos.ListMeta(int(total), q.Offset, q.Limit))
}

func (h *seriesHandler) Get(c fiber.Ctx) error {
	id, err := pathID(c, "series")
	if err != nil {
		return err
	}
	item, err := h.repo().Get(c.Context(), id)
	if err != nil {
		return err
	}
	return dtos.Get(c, item)
}

func (h *seriesHandler) Create(c fiber.Ctx) error {
	var body dtos.EventSeriesBody
	if err := lib.ValidateRequestBody(c, &body); err != nil {
		return err
	}
	series, err := normalizeEventSeries(body)
	if err != nil {
		return err
	}
	if series.ID, err = uuid.NewV7(); err != nil {
		return err
	}
	if err := h.repo().Insert(c.Context(), series); err != nil {
		return err
	}
	created, err := h.repo().Get(c.Context(), series.ID)
	if err != nil {
		return err
	}
	return dtos.Created(c, created, "Seri kajian berhasil dibuat.")
}

func (h *seriesHandler) Update(c fiber.Ctx) error {
	id, err := pathID(c, "series")
	if err != nil {
		return err
	}
	var body dtos.EventSeriesBody
	if err := lib.ValidateRequestBody(c, &body); err != nil {
		return err
	}
	series, err := normalizeEventSeries(body)
	if err != nil {
		return err
	}
	series.ID = id
	if err := h.repo().Update(c.Context(), series); err != nil {
		return err
	}
	updated, err := h.repo().Get(c.Context(), id)
	if err != nil {
		return err
	}
	return dtos.OK(c, updated)
}

func (h *seriesHandler) Delete(c fiber.Ctx) error {
	return mutateByID(c, "series", h.repo().Delete, "Seri kajian dihapus.")
}

func validateLinkSeriesEventsBody(body dtos.LinkSeriesEventsBody) error {
	if body.EventIDs == nil {
		return apperr.New(apperr.KindBadRequest, "Daftar acara (event_ids) wajib dikirim.")
	}
	return nil
}

func (h *seriesHandler) ListEventLinks(c fiber.Ctx) error {
	links, err := h.repo().ListEventLinks(c.Context())
	if err != nil {
		return err
	}
	return dtos.Get(c, links)
}

func (h *seriesHandler) SetEvents(c fiber.Ctx) error {
	id, err := pathID(c, "series")
	if err != nil {
		return err
	}
	var body dtos.LinkSeriesEventsBody
	if err := readJSON(c, &body); err != nil {
		return apperr.New(apperr.KindBadRequest, "Daftar acara tidak valid.")
	}
	if err := validateLinkSeriesEventsBody(body); err != nil {
		return err
	}
	items, err := h.repo().SetEvents(c.Context(), id, body.EventIDs)
	if err != nil {
		return err
	}
	return dtos.OK(c, items)
}

func (h *seriesHandler) Attendance(c fiber.Ctx) error {
	id, err := pathID(c, "series")
	if err != nil {
		return err
	}
	summary, err := h.repo().AttendanceSummary(c.Context(), id)
	if err != nil {
		return err
	}
	return dtos.Get(c, summary)
}

func (h *seriesHandler) ListCertificates(c fiber.Ctx) error {
	id, err := pathID(c, "series")
	if err != nil {
		return err
	}
	if _, err := h.repo().Get(c.Context(), id); err != nil {
		return err
	}
	certs, err := h.repo().ListCertificates(c.Context(), id)
	if err != nil {
		return err
	}
	return dtos.Get(c, certs)
}

func (h *seriesHandler) IssueCertificates(c fiber.Ctx) error {
	id, err := pathID(c, "series")
	if err != nil {
		return err
	}
	result, err := h.repo().IssueCertificates(c.Context(), id)
	if err != nil {
		return err
	}
	return dtos.OK(c, result)
}

func (h *seriesHandler) DownloadCertificatePDF(c fiber.Ctx) error {
	seriesID, err := pathID(c, "series")
	if err != nil {
		return err
	}
	certID, err := pathParamID(c, "certificateId", "certificate")
	if err != nil {
		return err
	}
	series, err := h.repo().Get(c.Context(), seriesID)
	if err != nil {
		return err
	}
	cert, err := h.repo().GetCertificate(c.Context(), seriesID, certID)
	if err != nil {
		return err
	}
	org, err := h.app.Repositories.Organizer.Get(c.Context())
	if err != nil {
		return err
	}
	var orgAppName, orgName, orgContact string
	if org != nil {
		orgAppName = org.AppName
		orgName = org.Name
		orgContact = org.Contact
	}
	pdfBytes, err := ticketpdf.RenderCertificate(ticketpdf.CertificateData{
		OrganizerAppName:  orgAppName,
		OrganizerName:     orgName,
		OrganizerContact:  orgContact,
		ThemeColor:        series.ThemeColor,
		SeriesTitle:       series.Title,
		SeriesDescription: series.Description,
		AttendeeName:      cert.AttendeeName,
		AttendeeEmail:     cert.Email,
		AttendedCount:     cert.AttendedCount,
		TotalSessions:     cert.TotalSessions,
		AttendancePercent: cert.AttendancePercent,
		ThresholdPercent:  series.CertificateThresholdPercent,
		CertificateNumber: cert.CertificateNumber,
		IssuedAt:          cert.IssuedAt,
		SignerName:        series.CertificateSignerName,
		SignerTitle:       series.CertificateSignerTitle,
	})
	if err != nil {
		return err
	}
	namePart := ticketpdf.SafeFilename(cert.AttendeeName, "peserta")
	return sendPDF(c, fmt.Sprintf("sertifikat-%s-%s.pdf", series.Slug, namePart), pdfBytes)
}
