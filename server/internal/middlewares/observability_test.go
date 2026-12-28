package middlewares

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/requestid"

	"eventin/internal/lib"
	"eventin/internal/lib/apperr"
)

func TestRequestIDCorrelation(t *testing.T) {
	app := fiber.New()
	app.Use(requestid.New())
	app.Get("/ping", func(c fiber.Ctx) error {
		return c.SendString(lib.RequestID(c))
	})

	// Preserves incoming X-Request-ID.
	req := httptest.NewRequest(http.MethodGet, "/ping", nil)
	req.Header.Set(HeaderRequestID, "req-client-123")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test failed: %v", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if string(body) != "req-client-123" {
		t.Fatalf("expected correlated body req-client-123, got %q", string(body))
	}
	if got := resp.Header.Get(HeaderRequestID); got != "req-client-123" {
		t.Fatalf("expected response header req-client-123, got %q", got)
	}

	// Generates an X-Request-ID when missing.
	req2 := httptest.NewRequest(http.MethodGet, "/ping", nil)
	resp2, err := app.Test(req2)
	if err != nil {
		t.Fatalf("app.Test failed: %v", err)
	}
	defer resp2.Body.Close()

	body2, _ := io.ReadAll(resp2.Body)
	if len(body2) == 0 {
		t.Fatal("expected generated request ID, got empty body")
	}
	if got := resp2.Header.Get(HeaderRequestID); got != string(body2) {
		t.Fatalf("response header %q != body %q", got, string(body2))
	}
}

func TestRouteMetricsRecordsCountsConflictsAndLatency(t *testing.T) {
	metrics := NewRouteMetrics()
	app := fiber.New(fiber.Config{
		ErrorHandler: ErrorHandler(slog.New(slog.NewTextHandler(io.Discard, nil))),
	})
	app.Use(metrics.Middleware())

	app.Get("/api/v1/events/:id/monitor", func(c fiber.Ctx) error {
		time.Sleep(2 * time.Millisecond)
		return c.SendStatus(fiber.StatusOK)
	})
	app.Post("/api/v1/events/:slug/registrations", func(c fiber.Ctx) error {
		return apperr.New(apperr.KindConflict, "quota full")
	})
	app.Get("/api/v1/boom", func(c fiber.Ctx) error {
		return errors.New("unexpected db error")
	})
	app.Get("/internal/metrics", metrics.Handler())

	mustTest := func(method, target string, wantStatus int) {
		t.Helper()
		req := httptest.NewRequest(method, target, nil)
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("%s %s failed: %v", method, target, err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != wantStatus {
			t.Fatalf("%s %s status = %d, want %d", method, target, resp.StatusCode, wantStatus)
		}
	}

	mustTest(http.MethodGet, "/api/v1/events/evt-1/monitor", http.StatusOK)
	mustTest(http.MethodGet, "/api/v1/events/evt-2/monitor", http.StatusOK)
	mustTest(http.MethodPost, "/api/v1/events/kajian-a/registrations", http.StatusConflict)
	mustTest(http.MethodGet, "/api/v1/boom", http.StatusInternalServerError)
	mustTest(http.MethodGet, "/api/v1/does-not-exist", http.StatusNotFound)

	req := httptest.NewRequest(http.MethodGet, "/internal/metrics", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("GET /internal/metrics failed: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /internal/metrics status = %d, want 200", resp.StatusCode)
	}

	var snap MetricsSnapshot
	if err := json.NewDecoder(resp.Body).Decode(&snap); err != nil {
		t.Fatalf("decode snapshot: %v", err)
	}
	if snap.GeneratedAt.IsZero() {
		t.Fatal("expected generated_at to be set")
	}

	byKey := make(map[string]RouteStat, len(snap.Routes))
	for _, stat := range snap.Routes {
		byKey[stat.Method+" "+stat.Route] = stat
	}

	monitor, ok := byKey["GET /api/v1/events/:id/monitor"]
	if !ok {
		t.Fatalf("missing monitor route stat in %+v", snap.Routes)
	}
	if monitor.Total != 2 || monitor.Errors5xx != 0 || monitor.Conflicts409 != 0 {
		t.Fatalf("unexpected monitor stat: %+v", monitor)
	}
	if monitor.TotalLatencyMs < 2 || monitor.MaxLatencyMs < 2 || monitor.AvgLatencyMs < 1 {
		t.Fatalf("expected recorded latency for monitor route, got %+v", monitor)
	}

	reg, ok := byKey["POST /api/v1/events/:slug/registrations"]
	if !ok {
		t.Fatalf("missing registrations route stat in %+v", snap.Routes)
	}
	if reg.Total != 1 || reg.Conflicts409 != 1 || reg.Errors5xx != 0 {
		t.Fatalf("unexpected registrations stat: %+v", reg)
	}

	boom, ok := byKey["GET /api/v1/boom"]
	if !ok {
		t.Fatalf("missing boom route stat in %+v", snap.Routes)
	}
	if boom.Total != 1 || boom.Errors5xx != 1 || boom.Conflicts409 != 0 {
		t.Fatalf("unexpected boom stat: %+v", boom)
	}

	if _, ok := byKey["GET unmatched"]; !ok {
		t.Fatalf("expected 404 route to bucket under unmatched, got %+v", snap.Routes)
	}
}
