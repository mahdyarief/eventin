package mcpserver_test

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestStorefrontContractErrorsAndLegacyReadErrors(t *testing.T) {
	storefrontCases := []struct {
		name         string
		tool         string
		args         map[string]any
		status       int
		body         string
		wantContains []string
	}{
		{"401_unauthorized_generic", "get_storefront", map[string]any{}, http.StatusUnauthorized, `{"message":"unauthorized"}`, []string{"401:", "Kunci API tidak valid, kedaluwarsa, atau dicabut."}},
		{"403_publish_names_publish_scope", "publish_storefront", map[string]any{"revision": 8}, http.StatusForbidden, `{"message":"forbidden"}`, []string{"403:", "storefront.publish"}},
		{"403_rollback_names_publish_scope", "rollback_storefront", map[string]any{"revision": 0, "expected_live_revision": 7}, http.StatusForbidden, `{"message":"forbidden"}`, []string{"403:", "storefront.publish"}},
		{"404_revision_not_found", "get_storefront", map[string]any{"revision": 12}, http.StatusNotFound, `{"message":"Revisi 12 tidak ditemukan."}`, []string{"404:", "Revisi 12 tidak ditemukan."}},
		{"409_conflict_instructs_get_storefront", "update_theme", map[string]any{"expected_revision": 7, "tokens": map[string]any{"primary": "#1d5f8a"}}, http.StatusConflict, `{"message":"Tampilan sudah berubah. Revisi terbaru 8; muat ulang, lalu coba lagi."}`, []string{"409:", "Revisi terbaru 8", "baca `get_storefront`"}},
		{"429_rate_limited_real_server_body", "get_storefront", map[string]any{}, http.StatusTooManyRequests, `{"message":"too many requests"}`, []string{"429:", "Terlalu banyak permintaan. Coba lagi beberapa saat lagi."}},
	}
	for _, tc := range storefrontCases {
		t.Run(tc.name, func(t *testing.T) {
			caller := &fakeCaller{handle: func(_ context.Context, _, _, _ string, _ any) (int, []byte, error) {
				return tc.status, []byte(tc.body), nil
			}}
			session := newStorefrontTestClient(t, caller, testAPIKey, true)
			res, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: tc.tool, Arguments: tc.args})
			if err != nil || !res.IsError {
				t.Fatalf("expected isError=true for %s, got err=%v res=%+v", tc.name, err, res)
			}
			text := resultText(t, res)
			for _, sub := range tc.wantContains {
				if !strings.Contains(text, sub) {
					t.Errorf("error text %q missing %q", text, sub)
				}
			}
		})
	}

	t.Run("422_two_issues_exact_message", func(t *testing.T) {
		body := `{"message":"Tema belum bisa disimpan. Perbaiki 2 masalah.","errors":[{"path":"theme.primary","code":"contrast","against":"primary_foreground","measured":1.97,"required":4.5,"message":"Teks putih di atas primary hanya 1,97:1. Minimal 4,5:1; pilih warna lebih gelap."},{"path":"theme.accent","code":"not_pastel","message":"accent harus pastel: terang minimal 0,90 dan kepekatan maksimal 0,05."}]}`
		caller := &fakeCaller{handle: func(_ context.Context, _, _, _ string, _ any) (int, []byte, error) {
			return http.StatusUnprocessableEntity, []byte(body), nil
		}}
		session := newStorefrontTestClient(t, caller, testAPIKey, true)
		res, err := session.CallTool(context.Background(), &mcp.CallToolParams{
			Name:      "update_theme",
			Arguments: map[string]any{"expected_revision": 7, "tokens": map[string]any{"primary": "#eeeeaa", "accent": "#ff0000"}},
		})
		if err != nil || !res.IsError {
			t.Fatalf("expected isError=true for 422, got err=%v res=%+v", err, res)
		}
		want := "422: Tema belum bisa disimpan. Perbaiki 2 masalah.\n" +
			"- theme.primary: Teks putih di atas primary hanya 1,97:1. Minimal 4,5:1; pilih warna lebih gelap. [contrast, terhadap primary_foreground, terukur 1.97, minimal 4.5]\n" +
			"- theme.accent: accent harus pastel: terang minimal 0,90 dan kepekatan maksimal 0,05. [not_pastel]"
		if got := resultText(t, res); got != want {
			t.Fatalf("422 error text mismatch:\ngot:  %q\nwant: %q", got, want)
		}
	})

	legacyCases := []struct {
		name   string
		status int
		body   string
		want   string
	}{
		{"legacy_401_exact", http.StatusUnauthorized, `{"message":"unauthorized"}`, "401: unauthorized"},
		{"legacy_403_exact", http.StatusForbidden, `{"message":"forbidden"}`, "403: forbidden"},
		{"legacy_409_exact", http.StatusConflict, `{"message":"Tampilan sudah berubah. muat ulang, lalu coba lagi."}`, "409: Tampilan sudah berubah. muat ulang, lalu coba lagi."},
		{"legacy_422_no_code_detail", http.StatusUnprocessableEntity, `{"message":"Validasi gagal.","errors":[{"path":"limit","code":"validation","message":"m"}]}`, "422: Validasi gagal.\n- limit: m"},
		{"legacy_429_exact", http.StatusTooManyRequests, `{"message":"too many requests"}`, "429: too many requests"},
	}
	for _, tc := range legacyCases {
		t.Run(tc.name, func(t *testing.T) {
			caller := &fakeCaller{handle: func(_ context.Context, _, _, _ string, _ any) (int, []byte, error) {
				return tc.status, []byte(tc.body), nil
			}}
			session := newStorefrontTestClient(t, caller, testAPIKey, false)
			res, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: "list_events"})
			if err != nil || !res.IsError {
				t.Fatalf("expected isError=true for %s, got err=%v res=%+v", tc.name, err, res)
			}
			if got := resultText(t, res); got != tc.want {
				t.Fatalf("legacy read tool error changed:\ngot:  %q\nwant: %q", got, tc.want)
			}
		})
	}

	t.Run("429_retry_after_forwarded_for_storefront_only", func(t *testing.T) {
		retryCases := []struct {
			name       string
			retryAfter string
			want       string
		}{
			{"integer_seconds", "45", "429: Terlalu banyak permintaan. Coba lagi dalam 45 detik."},
			{"trimmed_seconds", " 120 ", "429: Terlalu banyak permintaan. Coba lagi dalam 120 detik."},
			{"zero_seconds_falls_back", "0", "429: Terlalu banyak permintaan. Coba lagi beberapa saat lagi."},
			{"negative_seconds_falls_back", "-5", "429: Terlalu banyak permintaan. Coba lagi beberapa saat lagi."},
			{"invalid_header_falls_back", "soon", "429: Terlalu banyak permintaan. Coba lagi beberapa saat lagi."},
			{"empty_header_falls_back", "", "429: Terlalu banyak permintaan. Coba lagi beberapa saat lagi."},
		}
		for _, tc := range retryCases {
			t.Run(tc.name, func(t *testing.T) {
				caller := &fakeCaller{
					retryAfter: tc.retryAfter,
					handle: func(_ context.Context, _, _, _ string, _ any) (int, []byte, error) {
						return http.StatusTooManyRequests, []byte(`{"message":"too many requests"}`), nil
					},
				}
				session := newStorefrontTestClient(t, caller, testAPIKey, true)
				res, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: "get_storefront", Arguments: map[string]any{}})
				if err != nil || !res.IsError {
					t.Fatalf("expected isError=true, got err=%v res=%+v", err, res)
				}
				if got := resultText(t, res); got != tc.want {
					t.Fatalf("429 text = %q, want %q", got, tc.want)
				}
			})
		}

		t.Run("http_date_header", func(t *testing.T) {
			future := time.Now().UTC().Add(30 * time.Second).Format(http.TimeFormat)
			caller := &fakeCaller{
				retryAfter: future,
				handle: func(_ context.Context, _, _, _ string, _ any) (int, []byte, error) {
					return http.StatusTooManyRequests, []byte(`{"message":"too many requests"}`), nil
				},
			}
			session := newStorefrontTestClient(t, caller, testAPIKey, true)
			res, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: "get_storefront", Arguments: map[string]any{}})
			if err != nil || !res.IsError {
				t.Fatalf("expected isError=true, got err=%v res=%+v", err, res)
			}
			got := resultText(t, res)
			if !strings.HasPrefix(got, "429: Terlalu banyak permintaan. Coba lagi dalam ") || !strings.HasSuffix(got, " detik.") {
				t.Fatalf("unexpected http-date 429 text: %q", got)
			}
		})

		t.Run("legacy_read_tool_ignores_retry_after", func(t *testing.T) {
			caller := &fakeCaller{
				retryAfter: "45",
				handle: func(_ context.Context, _, _, _ string, _ any) (int, []byte, error) {
					return http.StatusTooManyRequests, []byte(`{"message":"too many requests"}`), nil
				},
			}
			session := newStorefrontTestClient(t, caller, testAPIKey, false)
			res, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: "list_events"})
			if err != nil || !res.IsError {
				t.Fatalf("expected isError=true, got err=%v res=%+v", err, res)
			}
			if got := resultText(t, res); got != "429: too many requests" {
				t.Fatalf("legacy 429 changed: %q, want %q", got, "429: too many requests")
			}
		})
	})
}
