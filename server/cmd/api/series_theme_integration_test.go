package main

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"

	"eventin/internal/app"
	"eventin/internal/config"
	"eventin/internal/lib/eventcustom"
	"eventin/internal/lib/ticketcrypto"
	"eventin/internal/repositories"
	"eventin/internal/seeders"
)

func TestIntegrationSeriesTheme(t *testing.T) {
	dsn := os.Getenv("TEST_DB_DSN")
	if dsn == "" && os.Getenv("REQUIRE_INTEGRATION") == "1" {
		t.Fatalf("TEST_DB_DSN must be set when REQUIRE_INTEGRATION=1")
	}
	if dsn == "" {
		t.Skip("TEST_DB_DSN not set")
	}

	const (
		adminEmail = "series-theme-admin@example.com"
		adminPass  = "series-theme-password-123"
	)

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	cfg := config.Config{
		App: config.ConfigApp{
			Env:            config.EnvDevelopment,
			Port:           8080,
			Name:           "eventin-series-theme-test",
			Secret:         "0123456789abcdef0123456789abcdef",
			TrustedProxies: "0.0.0.0",
		},
		DB: config.ConfigDB{DSN: dsn, MaxOpenConns: 5, MaxIdleConns: 5},
		Auth: config.ConfigAuth{
			BaseURL:      "http://localhost:8080",
			EmailFrom:    "noreply@example.com",
			ResendAPIKey: "re_test",
		},
	}

	if err := migrateUp(&cfg.DB, logger); err != nil {
		t.Fatalf("migrate up: %v", err)
	}
	db, err := connectDB(&cfg.DB)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	ticketCipher, err := ticketcrypto.NewFromStrings(cfg.App.TicketEncryptionKey, cfg.App.Secret)
	if err != nil {
		t.Fatalf("init ticket cipher: %v", err)
	}
	repos := repositories.New(db, ticketCipher)
	mirror := mirrorUser(&repos.User)
	auth := newAuth(cfg, mirror, newAuthMailer(cfg, &repos.Organizer, logger), logger)
	defer auth.CloseSystems()
	defer auth.ClosePlugins()

	superUser := seeders.SuperUserSeeder{
		DB:       db,
		Auth:     auth.CoreServices(),
		Promote:  promoteSuperUser(&repos.Access, mirror),
		Email:    adminEmail,
		Password: adminPass,
	}
	if err := seedAll(db, superUser, logger); err != nil {
		t.Fatalf("seed: %v", err)
	}

	application := &app.Application{Config: cfg, Logger: logger, DB: db, Repositories: repos, Auth: auth}
	server, err := newServer(application)
	if err != nil {
		t.Fatal(err)
	}

	call := func(method, path, token string, body any) (int, map[string]any) {
		t.Helper()
		var payload io.Reader
		if body != nil {
			raw, _ := json.Marshal(body)
			payload = bytes.NewReader(raw)
		}
		req := httptest.NewRequest(method, path, payload)
		req.Header.Set("Content-Type", "application/json")
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		resp, err := server.Test(req, fiber.TestConfig{Timeout: 30 * time.Second})
		if err != nil {
			t.Fatalf("%s %s: %v", method, path, err)
		}
		defer resp.Body.Close()
		var out map[string]any
		_ = json.NewDecoder(resp.Body).Decode(&out)
		return resp.StatusCode, out
	}

	status, login := call(http.MethodPost, "/api/v1/auth/email-password/sign-in", "", map[string]string{
		"email":    adminEmail,
		"password": adminPass,
	})
	if status != http.StatusOK {
		t.Fatalf("sign in: %d %v", status, login)
	}
	token := login["access_token"].(string)

	var createdIDs []string
	t.Cleanup(func() {
		for _, id := range createdIDs {
			_, _ = db.Exec(`DELETE FROM event_series WHERE id = $1`, id)
		}
	})

	createSeries := func(title, color string) (int, map[string]any) {
		t.Helper()
		return call(http.MethodPost, "/api/v1/series", token, map[string]any{
			"title":       title,
			"theme_color": color,
		})
	}

	t.Run("create rejects invalid colors and normalizes valid or empty colors", func(t *testing.T) {
		if status, out := createSeries("Seri Red", "red"); status != http.StatusBadRequest || out["message"] != eventcustom.ErrInvalidThemeColor.Error()+"." {
			t.Fatalf("POST red = %d %v", status, out)
		}
		if status, out := createSeries("Seri Yellow", "#f5c542"); status != http.StatusBadRequest || out["message"] != eventcustom.ErrThemeColorTooLight.Error()+"." {
			t.Fatalf("POST #f5c542 = %d %v", status, out)
		}

		status, hexOut := createSeries("Seri Hex", " #0F5F73 ")
		if status != http.StatusCreated {
			t.Fatalf("POST hex = %d %v", status, hexOut)
		}
		hexData := hexOut["data"].(map[string]any)
		createdIDs = append(createdIDs, hexData["id"].(string))
		if hexData["theme_color"] != "#0f5f73" {
			t.Fatalf("POST hex theme_color = %v, want #0f5f73", hexData["theme_color"])
		}

		status, emptyOut := createSeries("Seri Empty", "")
		if status != http.StatusCreated {
			t.Fatalf("POST empty = %d %v", status, emptyOut)
		}
		emptyData := emptyOut["data"].(map[string]any)
		createdIDs = append(createdIDs, emptyData["id"].(string))
		if emptyData["theme_color"] != "" {
			t.Fatalf("POST empty theme_color = %v, want empty", emptyData["theme_color"])
		}
	})

	t.Run("syllabus rules apply on create and update", func(t *testing.T) {
		status, created := createSeries("Seri Silabus", "")
		if status != http.StatusCreated {
			t.Fatalf("setup create = %d %v", status, created)
		}
		id := created["data"].(map[string]any)["id"].(string)
		createdIDs = append(createdIDs, id)

		for name, syllabus := range map[string]string{"NUL byte": "a\x00b", "too long": strings.Repeat("a", 10001)} {
			body := map[string]any{"title": "Seri Silabus", "syllabus": syllabus}
			if status, out := call(http.MethodPost, "/api/v1/series", token, body); status != http.StatusUnprocessableEntity {
				t.Fatalf("POST syllabus with %s = %d %v, want 422", name, status, out)
			}
			if status, out := call(http.MethodPut, "/api/v1/series/"+id, token, body); status != http.StatusUnprocessableEntity {
				t.Fatalf("PUT syllabus with %s = %d %v, want 422", name, status, out)
			}
		}
	})

	legacyCases := []struct {
		name      string
		legacy    string
		otherBad  string
		wantError string
	}{
		{name: "unreadable yellow", legacy: "#f5c542", otherBad: "red", wantError: eventcustom.ErrInvalidThemeColor.Error() + "."},
		{name: "named color", legacy: "red", otherBad: "#f5c542", wantError: eventcustom.ErrThemeColorTooLight.Error() + "."},
	}

	for _, tc := range legacyCases {
		t.Run("legacy series "+tc.name, func(t *testing.T) {
			status, created := createSeries("Seri Lama "+tc.name, "")
			if status != http.StatusCreated {
				t.Fatalf("setup create = %d %v", status, created)
			}
			id := created["data"].(map[string]any)["id"].(string)
			createdIDs = append(createdIDs, id)

			if _, err := db.Exec(`UPDATE event_series SET theme_color = $1 WHERE id = $2`, tc.legacy, id); err != nil {
				t.Fatalf("force legacy color: %v", err)
			}

			// Reading detail and list must succeed even with legacy invalid colors.
			status, got := call(http.MethodGet, "/api/v1/series/"+id, token, nil)
			if status != http.StatusOK || got["data"].(map[string]any)["theme_color"] != tc.legacy {
				t.Fatalf("GET detail = %d %v", status, got)
			}
			status, list := call(http.MethodGet, "/api/v1/series", token, nil)
			if status != http.StatusOK || !seriesListContainsColor(list["data"], id, tc.legacy) {
				t.Fatalf("GET list = %d %v", status, list)
			}

			// Saving syllabus without changing the legacy color must keep 200 and preserve it.
			status, saved := call(http.MethodPut, "/api/v1/series/"+id, token, map[string]any{
				"title":       "Seri Lama " + tc.name,
				"syllabus":    "Silabus baru",
				"theme_color": tc.legacy,
			})
			if status != http.StatusOK {
				t.Fatalf("PUT unchanged legacy color = %d %v", status, saved)
			}
			savedData := saved["data"].(map[string]any)
			if savedData["theme_color"] != tc.legacy || savedData["syllabus"] != "Silabus baru" {
				t.Fatalf("PUT unchanged legacy color data = %v", savedData)
			}

			// Changing to a different invalid color must be rejected with 400.
			status, rejected := call(http.MethodPut, "/api/v1/series/"+id, token, map[string]any{
				"title":       "Seri Lama " + tc.name,
				"theme_color": tc.otherBad,
			})
			if status != http.StatusBadRequest || rejected["message"] != tc.wantError {
				t.Fatalf("PUT changed invalid color = %d %v", status, rejected)
			}

			// Replacing the legacy color with a valid color succeeds and normalizes it.
			status, replaced := call(http.MethodPut, "/api/v1/series/"+id, token, map[string]any{
				"title":       "Seri Lama " + tc.name,
				"theme_color": " #0F5F73 ",
			})
			if status != http.StatusOK || replaced["data"].(map[string]any)["theme_color"] != "#0f5f73" {
				t.Fatalf("PUT valid replacement = %d %v", status, replaced)
			}
		})
	}
}

func seriesListContainsColor(raw any, id, wantColor string) bool {
	items, ok := raw.([]any)
	if !ok {
		return false
	}
	for _, entry := range items {
		item, ok := entry.(map[string]any)
		if ok && item["id"] == id && item["theme_color"] == wantColor {
			return true
		}
	}
	return false
}
