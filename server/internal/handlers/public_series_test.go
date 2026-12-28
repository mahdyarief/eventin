package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"eventin/internal/lib/apperr"
	"eventin/internal/models"
)

type stubPublicSeriesStore struct {
	detail    models.PublicSeriesDetail
	detailErr error
	openRes   models.MaterialOpenResult
	openErr   error
}

func (s *stubPublicSeriesStore) GetPublicBySlug(_ context.Context, _ string) (models.PublicSeriesDetail, error) {
	return s.detail, s.detailErr
}

func (s *stubPublicSeriesStore) GetPublicMaterialForOpen(_ context.Context, _ string, _ uuid.UUID) (models.MaterialOpenResult, error) {
	return s.openRes, s.openErr
}

func newPortalTestApp() *fiber.App {
	return fiber.New(fiber.Config{
		ErrorHandler: func(c fiber.Ctx, err error) error {
			status, msg := apperr.From(err)
			return c.Status(status).JSON(fiber.Map{"message": msg})
		},
	})
}

func TestPublicSeriesDetail(t *testing.T) {
	app := newPortalTestApp()
	store := &stubPublicSeriesStore{
		detail: models.PublicSeriesDetail{
			ID:                 uuid.New(),
			Title:              "Fiqih Dasar",
			Slug:               "fiqih-dasar",
			CertificateEnabled: true,
			ThresholdPercent:   75,
			Meetings:           []models.PublicSeriesMeeting{},
		},
	}
	h := &PublicSeriesHandler{store: store}
	app.Get("/api/v1/public/series/:slug", h.Detail)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/public/series/fiqih-dasar", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	var env struct {
		Data models.PublicSeriesDetail `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&env); err != nil {
		t.Fatal(err)
	}
	if env.Data.Slug != "fiqih-dasar" {
		t.Fatalf("slug = %q, want fiqih-dasar", env.Data.Slug)
	}

	// Hidden or draft series returns 404.
	store.detailErr = apperr.New(apperr.KindNotFound, "Seri kajian tidak ditemukan.")
	resp404, err := app.Test(httptest.NewRequest(http.MethodGet, "/api/v1/public/series/hidden", nil))
	if err != nil {
		t.Fatal(err)
	}
	if resp404.StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", resp404.StatusCode)
	}
}

func TestPublicSeriesOpenMaterial(t *testing.T) {
	t.Run("rejects invalid UUID", func(t *testing.T) {
		app := newPortalTestApp()
		h := &PublicSeriesHandler{store: &stubPublicSeriesStore{}}
		app.Get("/api/v1/public/series/:slug/materials/:material_id/open", h.OpenMaterial)

		resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/api/v1/public/series/fiqih/materials/not-a-uuid/open", nil))
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400", resp.StatusCode)
		}
	})

	t.Run("returns HTTPS URL JSON with no-store", func(t *testing.T) {
		app := newPortalTestApp()
		matID := uuid.New()
		h := &PublicSeriesHandler{
			store: &stubPublicSeriesStore{
				openRes: models.MaterialOpenResult{
					MaterialID:   matID,
					Title:        "Rekaman",
					MaterialType: models.MaterialTypeRecording,
					ExternalURL:  "https://example.com/rec",
				},
			},
		}
		app.Get("/api/v1/public/series/:slug/materials/:material_id/open", h.OpenMaterial)

		resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/api/v1/public/series/fiqih/materials/"+matID.String()+"/open", nil))
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("status = %d, want 200", resp.StatusCode)
		}
		if resp.Header.Get("Cache-Control") != "no-store" {
			t.Fatalf("expected Cache-Control no-store, got %q", resp.Header.Get("Cache-Control"))
		}
		var env struct {
			Data struct {
				URL string `json:"url"`
			} `json:"data"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&env); err != nil {
			t.Fatal(err)
		}
		if env.Data.URL != "https://example.com/rec" {
			t.Fatalf("url = %q, want https://example.com/rec", env.Data.URL)
		}
	})

	t.Run("streams PDF file", func(t *testing.T) {
		dir := t.TempDir()
		matDir := filepath.Join(dir, "materials")
		if err := os.MkdirAll(matDir, 0o755); err != nil {
			t.Fatal(err)
		}
		fileName := uuid.NewString() + ".pdf"
		want := []byte("%PDF-1.4\n%%EOF\n")
		if err := os.WriteFile(filepath.Join(matDir, fileName), want, 0o644); err != nil {
			t.Fatal(err)
		}

		app := newPortalTestApp()
		matID := uuid.New()
		h := &PublicSeriesHandler{
			uploadDir: dir,
			store: &stubPublicSeriesStore{
				openRes: models.MaterialOpenResult{
					MaterialID:   matID,
					Title:        "Modul",
					MaterialType: models.MaterialTypePDF,
					FileName:     fileName,
					OriginalName: "modul-fiqih.pdf",
				},
			},
		}
		app.Get("/api/v1/public/series/:slug/materials/:material_id/open", h.OpenMaterial)

		resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/api/v1/public/series/fiqih/materials/"+matID.String()+"/open", nil))
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("status = %d, want 200", resp.StatusCode)
		}
		if resp.Header.Get("Content-Type") != "application/pdf" {
			t.Fatalf("content-type = %q, want application/pdf", resp.Header.Get("Content-Type"))
		}
		got, err := io.ReadAll(resp.Body)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(got, want) {
			t.Fatalf("pdf body mismatch: got %q", got)
		}
	})

	t.Run("forbidden non-public material", func(t *testing.T) {
		app := newPortalTestApp()
		matID := uuid.New()
		h := &PublicSeriesHandler{
			store: &stubPublicSeriesStore{
				openErr: apperr.New(apperr.KindForbidden, "Materi ini tidak tersedia untuk akses publik."),
			},
		}
		app.Get("/api/v1/public/series/:slug/materials/:material_id/open", h.OpenMaterial)

		resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/api/v1/public/series/fiqih/materials/"+matID.String()+"/open", nil))
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != http.StatusForbidden {
			t.Fatalf("status = %d, want 403", resp.StatusCode)
		}
	})
}
