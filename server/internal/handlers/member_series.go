package handlers

import (
	"context"
	"fmt"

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

// MemberSeriesCertificateData groups the snapshot fields needed to render a member PDF.
type MemberSeriesCertificateData struct {
	SeriesTitle            string
	SeriesSlug             string
	SeriesDescription      string
	ThemeColor             string
	ThresholdPercent       int
	CertificateSignerName  string
	CertificateSignerTitle string
	Certificate            models.SeriesCertificate
}

// MemberSeriesStore abstracts member series reads, material access logging, and certificate checks.
type MemberSeriesStore interface {
	ListMemberSeries(ctx context.Context, email string) ([]models.MemberSeriesCard, error)
	GetMemberSeriesDetail(ctx context.Context, seriesID, personRef uuid.UUID, email string) (models.MemberSeriesDetail, error)
	OpenMemberMaterial(ctx context.Context, seriesID, personRef, materialID uuid.UUID, email string) (models.MaterialOpenResult, error)
	GetMemberCertificate(ctx context.Context, seriesID, personRef, certID uuid.UUID, email string) (MemberSeriesCertificateData, error)
}

// VerifiedEmailResolver looks up the caller's verified email from Authula.
type VerifiedEmailResolver func(ctx context.Context, uid uuid.UUID) (string, error)

// OrganizerLookup fetches organizer branding for certificate PDFs.
type OrganizerLookup func(ctx context.Context) (*models.Organizer, error)

type memberSeriesRepoAdapter struct {
	member   repositories.MemberSeriesRepository
	material repositories.MaterialAccessRepository
}

func (a memberSeriesRepoAdapter) ListMemberSeries(ctx context.Context, email string) ([]models.MemberSeriesCard, error) {
	return a.member.ListMemberSeries(ctx, email)
}

func (a memberSeriesRepoAdapter) GetMemberSeriesDetail(ctx context.Context, seriesID, personRef uuid.UUID, email string) (models.MemberSeriesDetail, error) {
	return a.member.GetMemberSeriesDetail(ctx, seriesID, personRef, email)
}

func (a memberSeriesRepoAdapter) OpenMemberMaterial(ctx context.Context, seriesID, personRef, materialID uuid.UUID, email string) (models.MaterialOpenResult, error) {
	return a.material.OpenMemberMaterial(ctx, seriesID, personRef, materialID, email)
}

func (a memberSeriesRepoAdapter) GetMemberCertificate(ctx context.Context, seriesID, personRef, certID uuid.UUID, email string) (MemberSeriesCertificateData, error) {
	series, cert, err := a.member.ResolveMemberCertificate(ctx, seriesID, personRef, certID, email)
	if err != nil {
		return MemberSeriesCertificateData{}, err
	}
	return MemberSeriesCertificateData{
		SeriesTitle:            series.Title,
		SeriesSlug:             series.Slug,
		SeriesDescription:      series.Description,
		ThemeColor:             series.ThemeColor,
		ThresholdPercent:       series.CertificateThreshold,
		CertificateSignerName:  series.CertificateSignerName,
		CertificateSignerTitle: series.CertificateSignerTitle,
		Certificate:            cert,
	}, nil
}

// MemberSeriesHandler handles verified-member series portal endpoints.
type MemberSeriesHandler struct {
	store         MemberSeriesStore
	verifiedEmail VerifiedEmailResolver
	organizer     OrganizerLookup
	uploadDir     string
}

// NewMemberSeriesHandler constructs a handler wired to the application repositories.
func NewMemberSeriesHandler(application *app.Application) *MemberSeriesHandler {
	base := repositories.BaseRepository{DB: application.DB}
	return &MemberSeriesHandler{
		store: memberSeriesRepoAdapter{
			member:   repositories.MemberSeriesRepository{BaseRepository: base},
			material: repositories.MaterialAccessRepository{BaseRepository: base},
		},
		verifiedEmail: application.Repositories.User.VerifiedEmail,
		organizer:     application.Repositories.Organizer.Get,
		uploadDir:     application.Config.App.UploadDir,
	}
}

func (h *MemberSeriesHandler) callerEmail(c fiber.Ctx) (string, error) {
	c.Set("Cache-Control", "no-store")
	uid, err := lib.ContextGetUID(c)
	if err != nil || uid == uuid.Nil {
		return "", apperr.ErrUnauthorized
	}
	return h.verifiedEmail(c.Context(), uid)
}

// List serves GET /api/v1/me/series.
func (h *MemberSeriesHandler) List(c fiber.Ctx) error {
	email, err := h.callerEmail(c)
	if err != nil {
		return err
	}
	cards, err := h.store.ListMemberSeries(c.Context(), email)
	if err != nil {
		return err
	}
	return dtos.OK(c, cards)
}

// Detail serves GET /api/v1/me/series/:id/people/:person_ref.
func (h *MemberSeriesHandler) Detail(c fiber.Ctx) error {
	email, err := h.callerEmail(c)
	if err != nil {
		return err
	}
	seriesID, err := parsePortalUUID(c.Params("id"), "seri")
	if err != nil {
		return err
	}
	personRef, err := parsePortalUUID(c.Params("person_ref"), "peserta")
	if err != nil {
		return err
	}
	detail, err := h.store.GetMemberSeriesDetail(c.Context(), seriesID, personRef, email)
	if err != nil {
		return err
	}
	return dtos.OK(c, detail)
}

// OpenMaterial serves POST /api/v1/me/series/:id/people/:person_ref/materials/:material_id/open.
func (h *MemberSeriesHandler) OpenMaterial(c fiber.Ctx) error {
	email, err := h.callerEmail(c)
	if err != nil {
		return err
	}
	seriesID, err := parsePortalUUID(c.Params("id"), "seri")
	if err != nil {
		return err
	}
	personRef, err := parsePortalUUID(c.Params("person_ref"), "peserta")
	if err != nil {
		return err
	}
	materialID, err := parsePortalUUID(c.Params("material_id"), "materi")
	if err != nil {
		return err
	}
	res, err := h.store.OpenMemberMaterial(c.Context(), seriesID, personRef, materialID, email)
	if err != nil {
		return err
	}
	return streamSeriesMaterial(c, h.uploadDir, res)
}

// DownloadCertificatePDF serves GET /api/v1/me/series/:id/people/:person_ref/certificates/:certificate_id/pdf.
func (h *MemberSeriesHandler) DownloadCertificatePDF(c fiber.Ctx) error {
	email, err := h.callerEmail(c)
	if err != nil {
		return err
	}
	seriesID, err := parsePortalUUID(c.Params("id"), "seri")
	if err != nil {
		return err
	}
	personRef, err := parsePortalUUID(c.Params("person_ref"), "peserta")
	if err != nil {
		return err
	}
	certID, err := parsePortalUUID(c.Params("certificate_id"), "sertifikat")
	if err != nil {
		return err
	}
	data, err := h.store.GetMemberCertificate(c.Context(), seriesID, personRef, certID, email)
	if err != nil {
		return err
	}
	org, err := h.organizer(c.Context())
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
		ThemeColor:        data.ThemeColor,
		SeriesTitle:       data.SeriesTitle,
		SeriesDescription: data.SeriesDescription,
		AttendeeName:      data.Certificate.AttendeeName,
		AttendeeEmail:     data.Certificate.Email,
		AttendedCount:     data.Certificate.AttendedCount,
		TotalSessions:     data.Certificate.TotalSessions,
		AttendancePercent: data.Certificate.AttendancePercent,
		ThresholdPercent:  data.ThresholdPercent,
		CertificateNumber: data.Certificate.CertificateNumber,
		IssuedAt:          data.Certificate.IssuedAt,
		SignerName:        data.CertificateSignerName,
		SignerTitle:       data.CertificateSignerTitle,
	})
	if err != nil {
		return err
	}
	namePart := ticketpdf.SafeFilename(data.Certificate.AttendeeName, "peserta")
	return sendPDF(c, fmt.Sprintf("sertifikat-%s-%s.pdf", data.SeriesSlug, namePart), pdfBytes)
}
