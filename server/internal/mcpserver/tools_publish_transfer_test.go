package mcpserver_test

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestPublishAndRollbackTools(t *testing.T) {
	caller := &fakeCaller{
		handle: func(_ context.Context, _, method, path string, body any) (int, []byte, error) {
			switch method + " " + path {
			case "GET /api/v1/storefront?revision=live":
				return http.StatusOK, []byte(`{"data":{"revision":7,"config":{"schema_version":1,"theme":{},"seo":{}},"resolved_theme":{},"contrast":[],"live_revision":7,"draft_revision":8,"head_revision":8}}`), nil
			case "POST /api/v1/storefront/publish":
				return http.StatusOK, []byte(`{"data":{"revision":8,"config":{"schema_version":1,"theme":{},"seo":{}},"resolved_theme":{},"contrast":[],"live_revision":8,"draft_revision":null,"head_revision":8}}`), nil
			case "POST /api/v1/storefront/rollback":
				return http.StatusOK, []byte(`{"data":{"revision":9,"config":{"schema_version":1,"theme":{},"seo":{}},"resolved_theme":{},"contrast":[],"live_revision":9,"draft_revision":null,"head_revision":9}}`), nil
			default:
				return http.StatusNotFound, []byte(`{"message":"unexpected"}`), nil
			}
		},
	}
	session := newStorefrontTestClient(t, caller, testAPIKey, true)

	t.Run("publish_storefront", func(t *testing.T) {
		res, err := session.CallTool(context.Background(), &mcp.CallToolParams{
			Name:      "publish_storefront",
			Arguments: map[string]any{"revision": 8},
		})
		if err != nil || res.IsError {
			t.Fatalf("publish_storefront failed: err=%v res=%+v", err, res)
		}
		got := structuredJSON(t, res)
		if got["live_revision"] != float64(8) || got["previous_revision"] != float64(7) || got["url"] != testPublicURL+"/" {
			t.Fatalf("unexpected publish output: %#v", got)
		}
	})

	t.Run("rollback_storefront_to_default", func(t *testing.T) {
		res, err := session.CallTool(context.Background(), &mcp.CallToolParams{
			Name:      "rollback_storefront",
			Arguments: map[string]any{"revision": 0, "expected_live_revision": 8},
		})
		if err != nil || res.IsError {
			t.Fatalf("rollback_storefront failed: err=%v res=%+v", err, res)
		}
		got := structuredJSON(t, res)
		if got["live_revision"] != float64(9) || got["restored_from"] != float64(0) {
			t.Fatalf("unexpected rollback output: %#v", got)
		}
	})

	t.Run("publish_stops_when_live_lookup_fails", func(t *testing.T) {
		failCaller := &fakeCaller{
			handle: func(_ context.Context, _, method, _ string, _ any) (int, []byte, error) {
				if method == http.MethodPost {
					t.Fatal("POST /publish must not run when GET live fails")
				}
				return http.StatusForbidden, []byte(`{"message":"forbidden"}`), nil
			},
		}
		s := newStorefrontTestClient(t, failCaller, testAPIKey, true)
		res, err := s.CallTool(context.Background(), &mcp.CallToolParams{
			Name:      "publish_storefront",
			Arguments: map[string]any{"revision": 8},
		})
		if err != nil || !res.IsError {
			t.Fatalf("expected isError=true, got err=%v res=%+v", err, res)
		}
		if text := resultText(t, res); !strings.Contains(text, "storefront.edit") {
			t.Fatalf("unexpected error text: %q", text)
		}
	})

	t.Run("publish_403_on_post_names_publish_scope", func(t *testing.T) {
		postFailCaller := &fakeCaller{
			handle: func(_ context.Context, _, method, _ string, _ any) (int, []byte, error) {
				if method == http.MethodGet {
					return http.StatusOK, []byte(`{"data":{"revision":7,"config":{"schema_version":1,"theme":{},"seo":{}},"resolved_theme":{},"contrast":[],"live_revision":7,"draft_revision":8,"head_revision":8}}`), nil
				}
				return http.StatusForbidden, []byte(`{"message":"forbidden"}`), nil
			},
		}
		s := newStorefrontTestClient(t, postFailCaller, testAPIKey, true)
		res, err := s.CallTool(context.Background(), &mcp.CallToolParams{
			Name:      "publish_storefront",
			Arguments: map[string]any{"revision": 8},
		})
		if err != nil || !res.IsError {
			t.Fatalf("expected isError=true, got err=%v res=%+v", err, res)
		}
		if text := resultText(t, res); !strings.Contains(text, "storefront.publish") {
			t.Fatalf("unexpected error text: %q", text)
		}
	})

	calls := caller.snapshot()
	if len(calls) != 3 {
		t.Fatalf("got %d calls, want 3: %+v", len(calls), calls)
	}
	if calls[0].method != http.MethodGet || calls[0].path != "/api/v1/storefront?revision=live" {
		t.Errorf("call[0] = %+v", calls[0])
	}
	if calls[1].method != http.MethodPost || calls[1].path != "/api/v1/storefront/publish" {
		t.Errorf("call[1] = %+v", calls[1])
	}
	if calls[2].method != http.MethodPost || calls[2].path != "/api/v1/storefront/rollback" {
		t.Errorf("call[2] = %+v", calls[2])
	}
}

func TestTransferToolsExportAndImportReminders(t *testing.T) {
	caller := &fakeCaller{
		handle: func(_ context.Context, _, method, path string, body any) (int, []byte, error) {
			switch method + " " + path {
			case "GET /api/v1/storefront/export?revision=live":
				return http.StatusOK, []byte(`{"data":{
					"format":"eventin.storefront","schema_version":1,"app_version":"1.2.0",
					"exported_at":"2027-01-02T03:00:00Z",
					"config":{"schema_version":1,"theme":{"primary":"#1d5f8a"},"seo":{"title":"Asal"}}
				}}`), nil
			case "POST /api/v1/storefront/import":
				raw, _ := json.Marshal(body)
				if strings.Contains(string(raw), `"title":"Asal"`) {
					return http.StatusOK, []byte(`{"data":{
						"revision":10,"config":{"schema_version":1,"theme":{"primary":"#1d5f8a"},"seo":{"title":"Asal"}},
						"resolved_theme":{},"contrast":[{"foreground":"primary","background":"background","ratio":6.1,"required":4.5}],
						"live_revision":7,"draft_revision":10,"head_revision":10
					}}`), nil
				}
				return http.StatusOK, []byte(`{"data":{
					"revision":11,"config":{"schema_version":1,"theme":{"primary":"#1d5f8a"},"seo":{}},
					"resolved_theme":{},"contrast":[],"live_revision":7,"draft_revision":11,"head_revision":11
				}}`), nil
			default:
				return http.StatusNotFound, []byte(`{"message":"unexpected"}`), nil
			}
		},
	}
	session := newStorefrontTestClient(t, caller, testAPIKey, true)

	t.Run("export_storefront_default_live", func(t *testing.T) {
		res, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: "export_storefront"})
		if err != nil || res.IsError {
			t.Fatalf("export_storefront failed: err=%v res=%+v", err, res)
		}
		got := structuredJSON(t, res)
		if got["format"] != "eventin.storefront" || got["schema_version"] != float64(1) {
			t.Fatalf("unexpected export doc: %#v", got)
		}
	})

	t.Run("import_with_seo_adds_reminder", func(t *testing.T) {
		res, err := session.CallTool(context.Background(), &mcp.CallToolParams{
			Name: "import_storefront",
			Arguments: map[string]any{
				"expected_revision": 7,
				"document": map[string]any{
					"format":         "eventin.storefront",
					"schema_version": 1,
					"config":         map[string]any{"schema_version": 1, "theme": map[string]any{}, "seo": map[string]any{"title": "Asal"}},
				},
			},
		})
		if err != nil || res.IsError {
			t.Fatalf("import_storefront failed: err=%v res=%+v", err, res)
		}
		got := structuredJSON(t, res)
		reminders := got["reminders"].([]any)
		if len(reminders) != 1 || reminders[0] != "Periksa judul dan deskripsi SEO; dokumen mungkin menyebut penyelenggara lain." {
			t.Fatalf("unexpected reminders: %#v", reminders)
		}
	})

	t.Run("import_without_seo_has_no_reminder", func(t *testing.T) {
		res, err := session.CallTool(context.Background(), &mcp.CallToolParams{
			Name: "import_storefront",
			Arguments: map[string]any{
				"expected_revision": 7,
				"document": map[string]any{
					"format":         "eventin.storefront",
					"schema_version": 1,
					"config":         map[string]any{"schema_version": 1, "theme": map[string]any{}, "seo": map[string]any{}},
				},
			},
		})
		if err != nil || res.IsError {
			t.Fatalf("import_storefront failed: err=%v res=%+v", err, res)
		}
		got := structuredJSON(t, res)
		reminders := got["reminders"].([]any)
		if len(reminders) != 0 {
			t.Fatalf("expected empty reminders without SEO, got %#v", reminders)
		}
	})
}

func TestUpdateSiteIdentityMergeAndMissingValidation(t *testing.T) {
	t.Run("merges_existing_identity", func(t *testing.T) {
		caller := &fakeCaller{
			handle: func(_ context.Context, _, method, path string, body any) (int, []byte, error) {
				if method == http.MethodGet && path == "/api/v1/organizer" {
					return http.StatusOK, []byte(`{"data":{"app_name":"Eventin","name":"Panitia Lama","description":"Desc","contact":"a@example.com"}}`), nil
				}
				if method == http.MethodPut && path == "/api/v1/organizer" {
					raw, _ := json.Marshal(body)
					return http.StatusOK, []byte(`{"data":` + string(raw) + `}`), nil
				}
				return http.StatusNotFound, []byte(`{"message":"unexpected"}`), nil
			},
		}
		session := newStorefrontTestClient(t, caller, testAPIKey, true)
		res, err := session.CallTool(context.Background(), &mcp.CallToolParams{
			Name:      "update_site_identity",
			Arguments: map[string]any{"name": "Panitia Baru"},
		})
		if err != nil || res.IsError {
			t.Fatalf("update_site_identity failed: err=%v res=%+v", err, res)
		}
		got := structuredJSON(t, res)
		if got["app_name"] != "Eventin" || got["name"] != "Panitia Baru" || got["description"] != "Desc" || got["contact"] != "a@example.com" {
			t.Fatalf("unexpected merged identity: %#v", got)
		}
	})

	t.Run("rejects_missing_required_fields_without_put", func(t *testing.T) {
		caller := &fakeCaller{
			handle: func(_ context.Context, _, method, _ string, _ any) (int, []byte, error) {
				if method == http.MethodPut {
					t.Fatal("PUT must not be called when initial identity lacks app_name or name")
				}
				return http.StatusOK, []byte(`{"data":null}`), nil
			},
		}
		session := newStorefrontTestClient(t, caller, testAPIKey, true)
		res, err := session.CallTool(context.Background(), &mcp.CallToolParams{
			Name:      "update_site_identity",
			Arguments: map[string]any{"description": "Hanya deskripsi"},
		})
		if err != nil || !res.IsError {
			t.Fatalf("expected isError=true, got err=%v res=%+v", err, res)
		}
		if text := resultText(t, res); !strings.Contains(text, "app_name") || !strings.Contains(text, "name") {
			t.Fatalf("unexpected error text: %q", text)
		}
		if calls := caller.snapshot(); len(calls) != 1 {
			t.Fatalf("expected only GET call, got %+v", calls)
		}
	})

	t.Run("creates_initial_identity_when_required_fields_sent", func(t *testing.T) {
		caller := &fakeCaller{
			handle: func(_ context.Context, _, method, _ string, body any) (int, []byte, error) {
				if method == http.MethodGet {
					return http.StatusOK, []byte(`{"data":null}`), nil
				}
				raw, _ := json.Marshal(body)
				return http.StatusOK, []byte(`{"data":` + string(raw) + `}`), nil
			},
		}
		session := newStorefrontTestClient(t, caller, testAPIKey, true)
		res, err := session.CallTool(context.Background(), &mcp.CallToolParams{
			Name:      "update_site_identity",
			Arguments: map[string]any{"app_name": "Eventin Baru", "name": "Yayasan Uji"},
		})
		if err != nil || res.IsError {
			t.Fatalf("update_site_identity create failed: err=%v res=%+v", err, res)
		}
		got := structuredJSON(t, res)
		if got["app_name"] != "Eventin Baru" || got["name"] != "Yayasan Uji" {
			t.Fatalf("unexpected created identity: %#v", got)
		}
	})
}

func TestStorefrontContractErrors(t *testing.T) {
	cases := []struct {
		name         string
		tool         string
		args         map[string]any
		status       int
		body         string
		wantContains []string
	}{
		{
			name:         "403_forbidden_names_scope",
			tool:         "publish_storefront",
			args:         map[string]any{"revision": 8},
			status:       http.StatusForbidden,
			body:         `{"message":"forbidden"}`,
			wantContains: []string{"403:", "storefront.edit"},
		},
		{
			name:         "403_rollback_names_publish_scope",
			tool:         "rollback_storefront",
			args:         map[string]any{"revision": 0, "expected_live_revision": 7},
			status:       http.StatusForbidden,
			body:         `{"message":"forbidden"}`,
			wantContains: []string{"403:", "storefront.publish"},
		},
		{
			name:         "409_conflict_instructs_get_storefront",
			tool:         "update_theme",
			args:         map[string]any{"expected_revision": 7, "tokens": map[string]any{"primary": "#1d5f8a"}},
			status:       http.StatusConflict,
			body:         `{"message":"Tampilan sudah berubah. Revisi terbaru 8; muat ulang, lalu coba lagi."}`,
			wantContains: []string{"409:", "Revisi terbaru 8", "get_storefront"},
		},
		{
			name:   "422_two_issues_with_measured_and_required",
			tool:   "update_theme",
			args:   map[string]any{"expected_revision": 7, "tokens": map[string]any{"primary": "#eeeeaa", "accent": "#ff0000"}},
			status: http.StatusUnprocessableEntity,
			body: `{
				"message":"Tema belum bisa disimpan. Perbaiki 2 masalah.",
				"errors":[
					{"path":"theme.primary","code":"contrast","against":"primary_foreground","measured":1.97,"required":4.5,"message":"Teks putih di atas primary hanya 1,97:1. Minimal 4,5:1; pilih warna lebih gelap."},
					{"path":"theme.accent","code":"not_pastel","message":"accent harus pastel: terang minimal 0,90 dan kepekatan maksimal 0,05."}
				]
			}`,
			wantContains: []string{"422:", "theme.primary", "1.97", "4.5", "contrast", "theme.accent", "not_pastel"},
		},
		{
			name:         "401_unauthorized_generic",
			tool:         "get_storefront",
			args:         map[string]any{},
			status:       http.StatusUnauthorized,
			body:         `{"message":"unauthorized"}`,
			wantContains: []string{"401:", "Kunci API tidak valid, kedaluwarsa, atau dicabut."},
		},
		{
			name:         "429_rate_limited_with_retry_after",
			tool:         "get_storefront",
			args:         map[string]any{},
			status:       http.StatusTooManyRequests,
			body:         `{"message":"too many requests","retry_after":12}`,
			wantContains: []string{"429:", "Terlalu banyak permintaan. Coba lagi dalam 12 detik."},
		},
		{
			name:         "429_rate_limited_without_retry_after",
			tool:         "get_storefront",
			args:         map[string]any{},
			status:       http.StatusTooManyRequests,
			body:         `{"message":"too many requests"}`,
			wantContains: []string{"429:", "Terlalu banyak permintaan. Coba lagi"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			caller := &fakeCaller{
				handle: func(_ context.Context, _, _, _ string, _ any) (int, []byte, error) {
					return tc.status, []byte(tc.body), nil
				},
			}
			session := newStorefrontTestClient(t, caller, testAPIKey, true)
			res, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: tc.tool, Arguments: tc.args})
			if err != nil {
				t.Fatalf("expected tool error, got protocol error: %v", err)
			}
			if !res.IsError {
				t.Fatalf("expected isError=true for %s", tc.name)
			}
			text := resultText(t, res)
			for _, sub := range tc.wantContains {
				if !strings.Contains(text, sub) {
					t.Errorf("error text %q missing %q", text, sub)
				}
			}
		})
	}
}
