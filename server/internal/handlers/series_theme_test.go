package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"eventin/internal/dtos"
	"eventin/internal/lib/apperr"
	"eventin/internal/lib/eventcustom"
	"eventin/internal/models"
)

func TestNormalizeEventSeriesThemeColorAccepted(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{name: "empty", input: "", want: ""},
		{name: "whitespace only", input: "   ", want: ""},
		{name: "trimmed uppercase hex", input: " #0F5F73 ", want: "#0f5f73"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := normalizeEventSeries(dtos.EventSeriesBody{
				Title:      "Kajian Tematik",
				ThemeColor: tc.input,
			}, nil)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got.ThemeColor != tc.want {
				t.Fatalf("ThemeColor = %q, want %q", got.ThemeColor, tc.want)
			}
		})
	}
}

func TestNormalizeEventSeriesThemeColorRejected(t *testing.T) {
	cases := []struct {
		name    string
		input   string
		wantErr string
	}{
		{name: "named color", input: "red", wantErr: eventcustom.ErrInvalidThemeColor.Error() + "."},
		{name: "unreadable yellow", input: "#f5c542", wantErr: eventcustom.ErrThemeColorTooLight.Error() + "."},
		{name: "just too light", input: "#777777", wantErr: eventcustom.ErrThemeColorTooLight.Error() + "."},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := normalizeEventSeries(dtos.EventSeriesBody{
				Title:      "Kajian Tematik",
				ThemeColor: tc.input,
			}, nil)
			if err == nil {
				t.Fatalf("expected error %q, got nil", tc.wantErr)
			}
			status, msg := apperr.From(err)
			if status != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400", status)
			}
			if msg != tc.wantErr {
				t.Fatalf("message = %q, want %q", msg, tc.wantErr)
			}
		})
	}
}

func TestNormalizeEventSeriesReplacesInvalidExistingThemeColor(t *testing.T) {
	existing := &models.EventSeries{
		Title:      "Kajian Lama",
		ThemeColor: "red",
	}

	updated, err := normalizeEventSeries(dtos.EventSeriesBody{
		Title:      "Kajian Lama",
		ThemeColor: " #0F5F73 ",
	}, existing)
	if err != nil {
		t.Fatalf("unexpected error updating with valid color: %v", err)
	}
	if updated.ThemeColor != "#0f5f73" {
		t.Fatalf("ThemeColor = %q, want #0f5f73", updated.ThemeColor)
	}

	cleared, err := normalizeEventSeries(dtos.EventSeriesBody{
		Title:      "Kajian Lama",
		ThemeColor: "",
	}, existing)
	if err != nil {
		t.Fatalf("unexpected error clearing invalid color: %v", err)
	}
	if cleared.ThemeColor != "" {
		t.Fatalf("ThemeColor = %q, want empty", cleared.ThemeColor)
	}
}

func TestSeriesCreateRejectsInvalidThemeColorHTTP(t *testing.T) {
	app := newPortalTestApp()
	h := &seriesHandler{}
	app.Post("/api/v1/series", h.Create)

	cases := []struct {
		name    string
		color   string
		wantMsg string
	}{
		{name: "named color", color: "red", wantMsg: eventcustom.ErrInvalidThemeColor.Error() + "."},
		{name: "too light", color: "#f5c542", wantMsg: eventcustom.ErrThemeColorTooLight.Error() + "."},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			payload, err := json.Marshal(map[string]any{
				"title":       "Seri Uji",
				"theme_color": tc.color,
			})
			if err != nil {
				t.Fatal(err)
			}
			req := httptest.NewRequest(http.MethodPost, "/api/v1/series", bytes.NewReader(payload))
			req.Header.Set("Content-Type", "application/json")
			resp, err := app.Test(req)
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()

			if resp.StatusCode != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400", resp.StatusCode)
			}
			var body struct {
				Message string `json:"message"`
			}
			if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
				t.Fatal(err)
			}
			if body.Message != tc.wantMsg {
				t.Fatalf("message = %q, want %q", body.Message, tc.wantMsg)
			}
		})
	}
}
