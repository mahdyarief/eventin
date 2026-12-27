package handlers

import (
	"io"
	"log/slog"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"

	"eventin/internal/middlewares"
	"eventin/internal/repositories"
)

func TestParseMealRedeemBody(t *testing.T) {
	t.Run("accepts normalized manual code", func(t *testing.T) {
		var s repositories.Scan
		note, err := parseMealRedeemBody(mealRedeemBody{
			Code: " abcd-1234 efgh ",
			Note: "  Titip meja depan  ",
		}, &s)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if s.Code != "ABCD1234EFGH" {
			t.Fatalf("code = %q, want ABCD1234EFGH", s.Code)
		}
		if note != "Titip meja depan" {
			t.Fatalf("note = %q, want trimmed value", note)
		}
	})

	t.Run("accepts qr token", func(t *testing.T) {
		var s repositories.Scan
		_, err := parseMealRedeemBody(mealRedeemBody{Token: "qr-token-123"}, &s)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if s.Token != "qr-token-123" {
			t.Fatalf("token = %q, want qr-token-123", s.Token)
		}
	})

	t.Run("rejects multiple or empty credentials", func(t *testing.T) {
		var s repositories.Scan
		if _, err := parseMealRedeemBody(mealRedeemBody{}, &s); err == nil {
			t.Fatal("expected error for empty credential")
		}
		if _, err := parseMealRedeemBody(mealRedeemBody{Code: "ABCD", Token: "tok"}, &s); err == nil {
			t.Fatal("expected error for multiple credentials")
		}
	})

	t.Run("rejects long note", func(t *testing.T) {
		var s repositories.Scan
		_, err := parseMealRedeemBody(mealRedeemBody{
			Token: "qr-token-123",
			Note:  strings.Repeat("x", 301),
		}, &s)
		if err == nil {
			t.Fatal("expected error for note > 300 chars")
		}
	})
}

func TestParseMealRedemptionPagination(t *testing.T) {
	limit, offset, err := parseMealRedemptionPagination("", "")
	if err != nil || limit != 25 || offset != 0 {
		t.Fatalf("defaults = (%d, %d, %v), want (25, 0, nil)", limit, offset, err)
	}
	limit, offset, err = parseMealRedemptionPagination("50", "10")
	if err != nil || limit != 50 || offset != 10 {
		t.Fatalf("valid = (%d, %d, %v), want (50, 10, nil)", limit, offset, err)
	}
	if _, _, err := parseMealRedemptionPagination("101", "0"); err == nil {
		t.Fatal("expected error for limit > 100")
	}
	if _, _, err := parseMealRedemptionPagination("10", "-1"); err == nil {
		t.Fatal("expected error for negative offset")
	}
}

func TestMealRedemptionEndpointsRejectInvalidOrUnauth(t *testing.T) {
	app := fiber.New(fiber.Config{ErrorHandler: middlewares.ErrorHandler(slog.New(slog.NewTextHandler(io.Discard, nil)))})
	h := &EventHandler{}
	app.Post("/api/v1/events/:id/consumption/redeem", h.RedeemMeal)
	app.Get("/api/v1/events/:id/consumption/redemptions", h.MealRedemptions)

	tests := []struct {
		method string
		path   string
		want   int
	}{
		{"POST", "/api/v1/events/not-a-uuid/consumption/redeem", fiber.StatusBadRequest},
		{"POST", "/api/v1/events/01950f4b-8b7a-7d9c-8a5c-111111111111/consumption/redeem", fiber.StatusUnauthorized},
		{"GET", "/api/v1/events/not-a-uuid/consumption/redemptions", fiber.StatusBadRequest},
		{"GET", "/api/v1/events/01950f4b-8b7a-7d9c-8a5c-111111111111/consumption/redemptions", fiber.StatusUnauthorized},
	}

	for _, tc := range tests {
		req := httptest.NewRequest(tc.method, tc.path, nil)
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("%s %s failed: %v", tc.method, tc.path, err)
		}
		if resp.StatusCode != tc.want {
			t.Fatalf("%s %s status = %d, want %d", tc.method, tc.path, resp.StatusCode, tc.want)
		}
	}
}
