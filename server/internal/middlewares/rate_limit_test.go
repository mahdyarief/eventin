package middlewares

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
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
