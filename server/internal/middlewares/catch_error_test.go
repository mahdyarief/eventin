package middlewares

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/jackc/pgx/v5/pgconn"

	"eventin/internal/lib"
	"eventin/internal/lib/apperr"
	"eventin/internal/lib/storefront"
	"eventin/internal/lib/validator"
)

func TestErrorHandler(t *testing.T) {
	measured := 1.97
	required := 4.5

	tests := []struct {
		name       string
		err        error
		wantStatus int
		check      func(t *testing.T, body map[string]any)
	}{
		{
			name: "storefront validation error with issues",
			err: &storefront.ValidationError{
				Message: "Tema belum bisa disimpan. Perbaiki 2 masalah.",
				Issues: []storefront.Issue{
					{
						Path:     "theme.primary",
						Code:     storefront.CodeContrast,
						Against:  "primary_foreground",
						Measured: &measured,
						Required: &required,
						Message:  "Teks putih di atas primary hanya 1,97:1. Minimal 4,5:1; pilih warna lebih gelap.",
					},
					{
						Path:    "theme.accent",
						Code:    storefront.CodeNotPastel,
						Message: "accent harus pastel: terang minimal 0,90 dan kepekatan maksimal 0,05.",
					},
				},
			},
			wantStatus: http.StatusUnprocessableEntity,
			check: func(t *testing.T, body map[string]any) {
				if body["message"] != "Tema belum bisa disimpan. Perbaiki 2 masalah." {
					t.Fatalf("unexpected message: %v", body["message"])
				}
				errs, ok := body["errors"].([]any)
				if !ok || len(errs) != 2 {
					t.Fatalf("expected 2 errors, got %T %v", body["errors"], body["errors"])
				}
				first := errs[0].(map[string]any)
				if first["path"] != "theme.primary" || first["code"] != storefront.CodeContrast {
					t.Fatalf("unexpected first issue: %v", first)
				}
				if first["against"] != "primary_foreground" || first["measured"] != 1.97 || first["required"] != 4.5 {
					t.Fatalf("unexpected contrast fields: %v", first)
				}
				second := errs[1].(map[string]any)
				if second["path"] != "theme.accent" || second["code"] != storefront.CodeNotPastel {
					t.Fatalf("unexpected second issue: %v", second)
				}
				if _, hasAgainst := second["against"]; hasAgainst {
					t.Fatalf("expected empty against to be omitted, got %v", second)
				}
			},
		},
		{
			name: "wrapped storefront validation error with nil issues serializes empty slice",
			err: fmt.Errorf("apply failed: %w", &storefront.ValidationError{
				Message: "Tema tidak valid.",
				Issues:  nil,
			}),
			wantStatus: http.StatusUnprocessableEntity,
			check: func(t *testing.T, body map[string]any) {
				if body["message"] != "Tema tidak valid." {
					t.Fatalf("unexpected message: %v", body["message"])
				}
				errs, ok := body["errors"].([]any)
				if !ok || len(errs) != 0 {
					t.Fatalf("expected empty errors array, got %T %v", body["errors"], body["errors"])
				}
			},
		},
		{
			name: "standard validation error shape unchanged",
			err: &lib.ErrValidationFailed{
				MessageRecord: validator.MessageRecord{"name": {"is required"}},
			},
			wantStatus: http.StatusUnprocessableEntity,
			check: func(t *testing.T, body map[string]any) {
				if body["message"] != "validation failed" {
					t.Fatalf("unexpected message: %v", body["message"])
				}
				errs := body["errors"].([]any)
				first := errs[0].(map[string]any)
				if first["code"] != "validation" || first["field"] != "name" || first["param"] != "name" {
					t.Fatalf("unexpected standard validation issue: %v", first)
				}
			},
		},
		{
			name:       "fiber error shape unchanged",
			err:        fiber.NewError(http.StatusNotFound, "not found"),
			wantStatus: http.StatusNotFound,
			check: func(t *testing.T, body map[string]any) {
				if body["message"] != "not found" || len(body) != 1 {
					t.Fatalf("unexpected fiber error body: %v", body)
				}
			},
		},
		{
			name:       "apperr conflict shape unchanged",
			err:        apperr.New(apperr.KindConflict, "Tampilan sudah berubah."),
			wantStatus: http.StatusConflict,
			check: func(t *testing.T, body map[string]any) {
				if body["message"] != "Tampilan sudah berubah." || len(body) != 1 {
					t.Fatalf("unexpected apperr body: %v", body)
				}
			},
		},
		{
			name:       "text PostgreSQL cannot store is a client error",
			err:        fmt.Errorf("insert registration: %w", &pgconn.PgError{Code: "22021", Message: "secret db detail"}),
			wantStatus: http.StatusBadRequest,
			check: func(t *testing.T, body map[string]any) {
				if body["message"] != "Masukan memuat karakter yang tidak didukung." || len(body) != 1 {
					t.Fatalf("unexpected unsupported text body: %v", body)
				}
			},
		},
		{
			name:       "other PostgreSQL errors stay a generic 500",
			err:        &pgconn.PgError{Code: "22P02", Message: "secret db detail"},
			wantStatus: http.StatusInternalServerError,
			check: func(t *testing.T, body map[string]any) {
				if body["message"] != apperr.ErrInternal.Message || len(body) != 1 {
					t.Fatalf("unexpected PostgreSQL error body: %v", body)
				}
			},
		},
		{
			name:       "unknown error degrades to generic 500",
			err:        errors.New("secret db detail"),
			wantStatus: http.StatusInternalServerError,
			check: func(t *testing.T, body map[string]any) {
				if body["message"] != apperr.ErrInternal.Message || len(body) != 1 {
					t.Fatalf("unexpected unknown error body: %v", body)
				}
			},
		},
	}

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			app := fiber.New(fiber.Config{ErrorHandler: ErrorHandler(logger)})
			app.Get("/test", func(c fiber.Ctx) error { return tc.err })

			req := httptest.NewRequest(http.MethodGet, "/test", nil)
			resp, err := app.Test(req)
			if err != nil {
				t.Fatalf("request failed: %v", err)
			}
			defer resp.Body.Close()

			if resp.StatusCode != tc.wantStatus {
				t.Fatalf("status = %d, want %d", resp.StatusCode, tc.wantStatus)
			}
			var body map[string]any
			if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
				t.Fatalf("decode response: %v", err)
			}
			tc.check(t, body)
		})
	}
}
