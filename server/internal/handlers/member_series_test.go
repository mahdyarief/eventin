package handlers

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"eventin/internal/lib"
	"eventin/internal/lib/apperr"
	"eventin/internal/models"
)

type stubMemberSeriesStore struct {
	cards     []models.MemberSeriesCard
	cardsErr  error
	detail    models.MemberSeriesDetail
	detailErr error
	openRes   models.MaterialOpenResult
	openErr   error
	certData  MemberSeriesCertificateData
	certErr   error
	lastEmail string
}

func (s *stubMemberSeriesStore) ListMemberSeries(_ context.Context, email string) ([]models.MemberSeriesCard, error) {
	s.lastEmail = email
	return s.cards, s.cardsErr
}

func (s *stubMemberSeriesStore) GetMemberSeriesDetail(_ context.Context, _, _ uuid.UUID, email string) (models.MemberSeriesDetail, error) {
	s.lastEmail = email
	return s.detail, s.detailErr
}

func (s *stubMemberSeriesStore) OpenMemberMaterial(_ context.Context, _, _, _ uuid.UUID, email string) (models.MaterialOpenResult, error) {
	s.lastEmail = email
	return s.openRes, s.openErr
}

func (s *stubMemberSeriesStore) GetMemberCertificate(_ context.Context, _, _, _ uuid.UUID, email string) (MemberSeriesCertificateData, error) {
	s.lastEmail = email
	return s.certData, s.certErr
}

func withTestUID(uid uuid.UUID) fiber.Handler {
	return func(c fiber.Ctx) error {
		if uid != uuid.Nil {
			lib.ContextSetUID(c, uid)
		}
		return c.Next()
	}
}

func TestMemberSeriesAuthAndHeaders(t *testing.T) {
	t.Run("missing UID returns 401 with no-store", func(t *testing.T) {
		app := newPortalTestApp()
		h := &MemberSeriesHandler{
			store:         &stubMemberSeriesStore{},
			verifiedEmail: func(_ context.Context, _ uuid.UUID) (string, error) { return "a@example.com", nil },
		}
		app.Get("/api/v1/me/series", withTestUID(uuid.Nil), h.List)

		resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/api/v1/me/series", nil))
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != http.StatusUnauthorized {
			t.Fatalf("status = %d, want 401", resp.StatusCode)
		}
		if resp.Header.Get("Cache-Control") != "no-store" {
			t.Fatalf("expected Cache-Control no-store")
		}
	})

	t.Run("unverified email returns 403", func(t *testing.T) {
		app := newPortalTestApp()
		h := &MemberSeriesHandler{
			store: &stubMemberSeriesStore{},
			verifiedEmail: func(_ context.Context, _ uuid.UUID) (string, error) {
				return "", apperr.New(apperr.KindForbidden, "Gunakan akun dengan alamat email yang sudah diverifikasi.")
			},
		}
		app.Get("/api/v1/me/series", withTestUID(uuid.New()), h.List)

		resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/api/v1/me/series", nil))
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != http.StatusForbidden {
			t.Fatalf("status = %d, want 403", resp.StatusCode)
		}
	})

	t.Run("uses verified email and ignores query email spoofing", func(t *testing.T) {
		app := newPortalTestApp()
		store := &stubMemberSeriesStore{cards: []models.MemberSeriesCard{}}
		h := &MemberSeriesHandler{
			store:         store,
			verifiedEmail: func(_ context.Context, _ uuid.UUID) (string, error) { return "real@example.com", nil },
		}
		app.Get("/api/v1/me/series", withTestUID(uuid.New()), h.List)

		resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/api/v1/me/series?email=victim@example.com", nil))
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("status = %d, want 200", resp.StatusCode)
		}
		if store.lastEmail != "real@example.com" {
			t.Fatalf("email = %q, want real@example.com", store.lastEmail)
		}
	})
}

func TestMemberSeriesOpenMaterialAndCertificatePDF(t *testing.T) {
	uid := uuid.New()
	seriesID, personRef, matID, certID := uuid.New(), uuid.New(), uuid.New(), uuid.New()

	t.Run("open material returns recording url", func(t *testing.T) {
		app := newPortalTestApp()
		store := &stubMemberSeriesStore{
			openRes: models.MaterialOpenResult{
				MaterialID:   matID,
				Title:        "Rekaman wudu",
				MaterialType: models.MaterialTypeRecording,
				ExternalURL:  "https://video.example.com/wudu",
			},
		}
		h := &MemberSeriesHandler{
			store:         store,
			verifiedEmail: func(_ context.Context, _ uuid.UUID) (string, error) { return "keluarga@example.com", nil },
		}
		app.Post("/api/v1/me/series/:id/people/:person_ref/materials/:material_id/open", withTestUID(uid), h.OpenMaterial)

		url := "/api/v1/me/series/" + seriesID.String() + "/people/" + personRef.String() + "/materials/" + matID.String() + "/open"
		resp, err := app.Test(httptest.NewRequest(http.MethodPost, url, nil))
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("status = %d, want 200", resp.StatusCode)
		}
	})

	t.Run("identity conflict returns 409", func(t *testing.T) {
		app := newPortalTestApp()
		store := &stubMemberSeriesStore{
			openErr: apperr.New(apperr.KindConflict, "Terdeteksi konflik identitas ganda."),
		}
		h := &MemberSeriesHandler{
			store:         store,
			verifiedEmail: func(_ context.Context, _ uuid.UUID) (string, error) { return "keluarga@example.com", nil },
		}
		app.Post("/api/v1/me/series/:id/people/:person_ref/materials/:material_id/open", withTestUID(uid), h.OpenMaterial)

		url := "/api/v1/me/series/" + seriesID.String() + "/people/" + personRef.String() + "/materials/" + matID.String() + "/open"
		resp, err := app.Test(httptest.NewRequest(http.MethodPost, url, nil))
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != http.StatusConflict {
			t.Fatalf("status = %d, want 409", resp.StatusCode)
		}
	})

	t.Run("download certificate renders PDF with no-store", func(t *testing.T) {
		app := newPortalTestApp()
		store := &stubMemberSeriesStore{
			certData: MemberSeriesCertificateData{
				SeriesTitle:       "Fiqih Dasar",
				SeriesSlug:        "fiqih-dasar",
				SeriesDescription: "Kajian empat pekan",
				ThresholdPercent:  75,
				Certificate: models.SeriesCertificate{
					ID:                certID,
					SeriesID:          seriesID,
					Email:             "keluarga@example.com",
					AttendeeName:      "Aisyah",
					AttendedCount:     3,
					TotalSessions:     4,
					AttendancePercent: 75,
					CertificateNumber: "SRT-FIQIH-2026-0001",
					IssuedAt:          time.Date(2026, 12, 28, 10, 0, 0, 0, time.UTC),
				},
			},
		}
		h := &MemberSeriesHandler{
			store:         store,
			verifiedEmail: func(_ context.Context, _ uuid.UUID) (string, error) { return "keluarga@example.com", nil },
			organizer: func(_ context.Context) (*models.Organizer, error) {
				return &models.Organizer{AppName: "Eventin", Name: "Masjid Al-Ikhlas"}, nil
			},
		}
		app.Get("/api/v1/me/series/:id/people/:person_ref/certificates/:certificate_id/pdf", withTestUID(uid), h.DownloadCertificatePDF)

		url := "/api/v1/me/series/" + seriesID.String() + "/people/" + personRef.String() + "/certificates/" + certID.String() + "/pdf"
		resp, err := app.Test(httptest.NewRequest(http.MethodGet, url, nil))
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("status = %d, want 200", resp.StatusCode)
		}
		if resp.Header.Get("Content-Type") != "application/pdf" {
			t.Fatalf("content-type = %q, want application/pdf", resp.Header.Get("Content-Type"))
		}
		if resp.Header.Get("Cache-Control") != "no-store" {
			t.Fatalf("expected Cache-Control no-store")
		}
		pdfBytes, err := io.ReadAll(resp.Body)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.HasPrefix(pdfBytes, []byte("%PDF-")) {
			t.Fatalf("expected valid PDF header")
		}
	})
}
