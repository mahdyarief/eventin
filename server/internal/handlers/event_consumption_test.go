package handlers

import (
	"io"
	"log/slog"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"

	"eventin/internal/middlewares"
	"eventin/internal/models"
)

func TestNormalizeConsumptionSettings(t *testing.T) {
	t.Run("defaults portions to 1 and trims strings", func(t *testing.T) {
		e := models.Event{
			ConsumptionFieldKey: "  perlu_konsumsi  ",
			ConsumptionNote:     "  Nasi box  ",
		}
		if err := normalizeConsumptionSettings(&e); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if e.ConsumptionPortionsPerPerson != 1 {
			t.Fatalf("portions = %d, want 1", e.ConsumptionPortionsPerPerson)
		}
		if e.ConsumptionFieldKey != "perlu_konsumsi" || e.ConsumptionNote != "Nasi box" {
			t.Fatalf("trimmed = (%q, %q)", e.ConsumptionFieldKey, e.ConsumptionNote)
		}
	})

	t.Run("rejects invalid portion range", func(t *testing.T) {
		e := models.Event{ConsumptionPortionsPerPerson: 21}
		if err := normalizeConsumptionSettings(&e); err == nil {
			t.Fatal("expected error for portions > 20")
		}
		e = models.Event{ConsumptionPortionsPerPerson: -1}
		if err := normalizeConsumptionSettings(&e); err == nil {
			t.Fatal("expected error for negative portions")
		}
	})

	t.Run("rejects invalid field key", func(t *testing.T) {
		e := models.Event{ConsumptionPortionsPerPerson: 1, ConsumptionFieldKey: "Perlu Konsumsi!"}
		if err := normalizeConsumptionSettings(&e); err == nil {
			t.Fatal("expected error for invalid field key")
		}
	})

	t.Run("rejects note over 300 chars", func(t *testing.T) {
		e := models.Event{ConsumptionPortionsPerPerson: 1, ConsumptionNote: strings.Repeat("a", 301)}
		if err := normalizeConsumptionSettings(&e); err == nil {
			t.Fatal("expected error for long note")
		}
	})
}

func TestConsumptionRejectsInvalidEventID(t *testing.T) {
	app := fiber.New(fiber.Config{ErrorHandler: middlewares.ErrorHandler(slog.New(slog.NewTextHandler(io.Discard, nil)))})
	h := &EventHandler{}
	app.Get("/api/v1/events/:id/consumption", h.Consumption)

	req := httptest.NewRequest("GET", "/api/v1/events/not-a-uuid/consumption", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test failed: %v", err)
	}
	if resp.StatusCode != fiber.StatusBadRequest {
		t.Fatalf("status = %d, want %d", resp.StatusCode, fiber.StatusBadRequest)
	}
}

func TestConsumptionRejectsUnauthenticatedCaller(t *testing.T) {
	app := fiber.New(fiber.Config{ErrorHandler: middlewares.ErrorHandler(slog.New(slog.NewTextHandler(io.Discard, nil)))})
	h := &EventHandler{}
	app.Get("/api/v1/events/:id/consumption", h.Consumption)

	req := httptest.NewRequest("GET", "/api/v1/events/01950f4b-8b7a-7d9c-8a5c-111111111111/consumption", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test failed: %v", err)
	}
	if resp.StatusCode != fiber.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", resp.StatusCode, fiber.StatusUnauthorized)
	}
}
