package middlewares

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"eventin/internal/lib"
)

func TestTicketRecoveryRateLimit(t *testing.T) {
	app := fiber.New(fiber.Config{
		ProxyHeader:  fiber.HeaderXForwardedFor,
		ErrorHandler: ErrorHandler(slog.Default()),
	})
	app.Post("/api/v1/events/:slug/ticket-requests",
		TicketRecoveryRateLimit(false, []string{"10.0.0.99"}),
		func(c fiber.Ctx) error {
			return c.SendStatus(fiber.StatusAccepted)
		},
	)

	send := func(slug, xff string) int {
		t.Helper()
		req := httptest.NewRequest(http.MethodPost, "/api/v1/events/"+slug+"/ticket-requests", nil)
		if xff != "" {
			req.Header.Set("X-Forwarded-For", xff)
		}
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("app.Test failed: %v", err)
		}
		return resp.StatusCode
	}

	for i := range 5 {
		if code := send("kajian-a", "203.0.113.10"); code != fiber.StatusAccepted {
			t.Fatalf("request %d: expected 202, got %d", i+1, code)
		}
	}
	if code := send("kajian-a", "203.0.113.10"); code != fiber.StatusTooManyRequests {
		t.Fatalf("6th request for same IP+slug: expected 429, got %d", code)
	}
	// Different slug gets its own bucket.
	if code := send("kajian-b", "203.0.113.10"); code != fiber.StatusAccepted {
		t.Fatalf("different slug: expected 202, got %d", code)
	}
}

func TestAPIKeyRateLimit(t *testing.T) {
	app := fiber.New(fiber.Config{ErrorHandler: ErrorHandler(slog.Default())})
	app.Get("/limited", func(c fiber.Ctx) error {
		if raw := c.Get("X-Test-Key"); raw != "" {
			lib.ContextSetAPIKeyID(c, uuid.MustParse(raw))
		}
		return c.Next()
	}, APIKeyRateLimit(2, time.Minute), func(c fiber.Ctx) error {
		return c.SendStatus(fiber.StatusOK)
	})

	send := func(key string) int {
		t.Helper()
		req := httptest.NewRequest(http.MethodGet, "/limited", nil)
		if key != "" {
			req.Header.Set("X-Test-Key", key)
		}
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("app.Test failed: %v", err)
		}
		return resp.StatusCode
	}

	keyA, keyB := uuid.NewString(), uuid.NewString()
	// Requests without an API key bypass the key budget.
	for i := range 5 {
		if code := send(""); code != fiber.StatusOK {
			t.Fatalf("session request %d: expected 200, got %d", i+1, code)
		}
	}
	for i := range 2 {
		if code := send(keyA); code != fiber.StatusOK {
			t.Fatalf("keyA request %d: expected 200, got %d", i+1, code)
		}
	}
	if code := send(keyA); code != fiber.StatusTooManyRequests {
		t.Fatalf("keyA 3rd request: expected 429, got %d", code)
	}
	// Another key has its own independent budget.
	if code := send(keyB); code != fiber.StatusOK {
		t.Fatalf("keyB 1st request: expected 200, got %d", code)
	}
}
