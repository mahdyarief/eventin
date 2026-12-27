package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"

	"eventin/internal/app"
	"eventin/internal/config"
)

func TestMeOptionsExplicitGoogleEnabled(t *testing.T) {
	tests := []struct {
		name       string
		authCfg    config.ConfigAuth
		wantSignup bool
		wantGoogle bool
	}{
		{
			name:       "none configured",
			authCfg:    config.ConfigAuth{},
			wantSignup: false,
			wantGoogle: false,
		},
		{
			name: "only google client id",
			authCfg: config.ConfigAuth{
				GoogleClientID: "client-id",
			},
			wantSignup: false,
			wantGoogle: false,
		},
		{
			name: "only google client secret",
			authCfg: config.ConfigAuth{
				GoogleClientSecret: "client-secret",
			},
			wantSignup: false,
			wantGoogle: false,
		},
		{
			name: "whitespace google creds",
			authCfg: config.ConfigAuth{
				GoogleClientID:     "   ",
				GoogleClientSecret: "client-secret",
			},
			wantSignup: false,
			wantGoogle: false,
		},
		{
			name: "both google creds and resend configured",
			authCfg: config.ConfigAuth{
				ResendAPIKey:       "re_live_123",
				GoogleClientID:     "client-id",
				GoogleClientSecret: "client-secret",
			},
			wantSignup: true,
			wantGoogle: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			h := &meHandler{
				app: &app.Application{
					Config: config.Config{Auth: tc.authCfg},
				},
			}
			srv := fiber.New()
			srv.Get("/api/v1/member-options", h.Options)

			req := httptest.NewRequest(http.MethodGet, "/api/v1/member-options", nil)
			resp, err := srv.Test(req)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			defer resp.Body.Close()

			if resp.StatusCode != http.StatusOK {
				t.Fatalf("expected status 200, got %d", resp.StatusCode)
			}

			var body struct {
				Data map[string]bool `json:"data"`
			}
			if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
				t.Fatalf("decode body: %v", err)
			}

			signup, ok := body.Data["signup_enabled"]
			if !ok {
				t.Fatalf("missing signup_enabled key in response")
			}
			if signup != tc.wantSignup {
				t.Fatalf("signup_enabled = %v, want %v", signup, tc.wantSignup)
			}

			google, ok := body.Data["google_enabled"]
			if !ok {
				t.Fatalf("missing google_enabled key in response")
			}
			if google != tc.wantGoogle {
				t.Fatalf("google_enabled = %v, want %v", google, tc.wantGoogle)
			}
		})
	}
}
