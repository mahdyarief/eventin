package handlers

import (
	"io"
	"log/slog"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"

	"eventin/internal/middlewares"
)

func TestReportsRejectsInvalidEventID(t *testing.T) {
	app := fiber.New(fiber.Config{ErrorHandler: middlewares.ErrorHandler(slog.New(slog.NewTextHandler(io.Discard, nil)))})
	h := &EventHandler{}
	app.Get("/api/v1/events/:id/reports", h.Reports)

	req := httptest.NewRequest("GET", "/api/v1/events/not-a-uuid/reports", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test failed: %v", err)
	}
	if resp.StatusCode != fiber.StatusBadRequest {
		t.Fatalf("status = %d, want %d", resp.StatusCode, fiber.StatusBadRequest)
	}
}

func TestReportsRejectsUnauthenticatedCaller(t *testing.T) {
	app := fiber.New(fiber.Config{ErrorHandler: middlewares.ErrorHandler(slog.New(slog.NewTextHandler(io.Discard, nil)))})
	h := &EventHandler{}
	app.Get("/api/v1/events/:id/reports", h.Reports)

	req := httptest.NewRequest("GET", "/api/v1/events/01950f4b-8b7a-7d9c-8a5c-111111111111/reports", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test failed: %v", err)
	}
	if resp.StatusCode != fiber.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", resp.StatusCode, fiber.StatusUnauthorized)
	}
}
