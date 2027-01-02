package middlewares

import (
	"database/sql"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/gofiber/fiber/v3"

	"eventin/internal/app"
	"eventin/internal/lib/apikey"
	"eventin/internal/lib/apperr"
	"eventin/internal/lib/permission"
	"eventin/internal/repositories"
)

func TestAPIKeyLookupDBErrorReturns500(t *testing.T) {
	// Open a handle with no real driver connection, then close it so every
	// query fails immediately with a database error (not sql.ErrNoRows).
	db, err := sql.Open("postgres", "postgres://invalid/invalid?sslmode=disable")
	if err != nil {
		t.Fatal(err)
	}
	_ = db.Close()

	application := &app.Application{
		Repositories: repositories.New(db, nil),
	}
	m := New(application)
	server := fiber.New(fiber.Config{ErrorHandler: ErrorHandler(slog.Default())})
	server.Get("/guarded", m.AuthorizationOrKey(permission.EventsView), func(c fiber.Ctx) error {
		return c.SendStatus(fiber.StatusOK)
	})

	generated, err := apikey.Generate()
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodGet, "/guarded", nil)
	req.Header.Set(HeaderAPIKey, generated.Raw)
	resp, err := server.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != fiber.StatusInternalServerError {
		t.Fatalf("DB failure during key lookup returned %d, want 500", resp.StatusCode)
	}
}

func TestMapAPIKeyLookupErr(t *testing.T) {
	if got := mapAPIKeyLookupErr(apperr.ErrNotFound); !errors.Is(got, errInvalidAPIKey) {
		t.Fatalf("not found mapped to %v, want errInvalidAPIKey", got)
	}
	boom := errors.New("connection reset")
	if got := mapAPIKeyLookupErr(boom); !errors.Is(got, boom) {
		t.Fatalf("DB error mapped to %v, want original error", got)
	}
}

func TestEmptyAPIKeyHeaderDoesNotFallBack(t *testing.T) {
	m := New(&app.Application{})
	server := fiber.New(fiber.Config{ErrorHandler: ErrorHandler(slog.Default())})
	server.Get("/guarded", m.AuthorizationOrKey(permission.EventsView), func(c fiber.Ctx) error {
		return c.SendStatus(fiber.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/guarded", nil)
	req.Header.Set(HeaderAPIKey, "")
	resp, err := server.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != fiber.StatusUnauthorized {
		t.Fatalf("empty X-API-Key returned %d, want 401", resp.StatusCode)
	}
}

func TestAllowedKeyScopesDropsDisallowed(t *testing.T) {
	got := allowedKeyScopes([]string{permission.EventsView, permission.SettingsManage, permission.EventsDelete, "unknown.scope"})
	want := []string{permission.EventsView}
	if !slices.Equal(got, want) {
		t.Fatalf("allowedKeyScopes() = %v, want %v", got, want)
	}
}

func TestRequireAPIKeyRejectsMissingAndSessionCredentials(t *testing.T) {
	m := New(&app.Application{})
	server := fiber.New(fiber.Config{ErrorHandler: ErrorHandler(slog.Default())})
	server.Get("/mcp", m.RequireAPIKey(), func(c fiber.Ctx) error {
		return c.SendStatus(fiber.StatusOK)
	})

	cases := []struct {
		name    string
		headers map[string]string
	}{
		{"anonymous", nil},
		{"bearer token only", map[string]string{"Authorization": "Bearer fake-session-token"}},
		{"session cookie only", map[string]string{"Cookie": "eventin_session=fake"}},
		{"empty api key header", map[string]string{HeaderAPIKey: ""}},
		{"malformed api key header", map[string]string{HeaderAPIKey: "not-a-key"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/mcp", nil)
			for k, v := range tc.headers {
				req.Header.Set(k, v)
			}
			resp, err := server.Test(req)
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()
			if resp.StatusCode != fiber.StatusUnauthorized {
				t.Fatalf("%s: got %d, want 401", tc.name, resp.StatusCode)
			}
		})
	}
}
