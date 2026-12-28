package handlers

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"

	"eventin/internal/app"
	"eventin/internal/middlewares"
)

// The database is never reached here: both requests fail before it.
func TestDeleteAccountRefusesBeforeTouchingData(t *testing.T) {
	h := &privacyHandler{app: &app.Application{}}
	srv := fiber.New(fiber.Config{ErrorHandler: middlewares.ErrorHandler(slog.New(slog.NewTextHandler(io.Discard, nil)))})
	srv.Post("/me/delete-account", h.DeleteAccount)

	cases := []struct {
		name, body string
		want       int
	}{
		{"missing confirm_email", `{}`, http.StatusUnprocessableEntity},
		{"no signed-in caller", `{"confirm_email":"jamaah@example.com"}`, http.StatusForbidden},
	}
	for _, c := range cases {
		req := httptest.NewRequest(http.MethodPost, "/me/delete-account", strings.NewReader(c.body))
		req.Header.Set("Content-Type", "application/json")
		res, err := srv.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode != c.want {
			t.Errorf("%s: status %d, want %d", c.name, res.StatusCode, c.want)
		}
	}
}
