package mcpserver_test

import (
	"context"
	"encoding/json"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestPublishAndRollbackTools(t *testing.T) {
	caller := &fakeCaller{
		handle: func(_ context.Context, _, method, path string, _ any) (int, []byte, error) {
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
			Name: "publish_storefront", Arguments: map[string]any{"revision": 8},
		})
		if err != nil || res.IsError {
			t.Fatalf("publish_storefront failed: err=%v res=%+v", err, res)
		}
		want := map[string]any{"live_revision": float64(8), "previous_revision": float64(7), "url": testPublicURL + "/"}
		if got := structuredJSON(t, res); !reflect.DeepEqual(got, want) {
			t.Fatalf("publish output mismatch:\ngot:  %#v\nwant: %#v", got, want)
		}
	})

	t.Run("rollback_storefront_to_revision", func(t *testing.T) {
		res, err := session.CallTool(context.Background(), &mcp.CallToolParams{
			Name: "rollback_storefront", Arguments: map[string]any{"revision": 5, "expected_live_revision": 8},
		})
		if err != nil || res.IsError {
			t.Fatalf("rollback_storefront 5 failed: err=%v res=%+v", err, res)
		}
		want := map[string]any{"live_revision": float64(9), "restored_from": float64(5)}
		if got := structuredJSON(t, res); !reflect.DeepEqual(got, want) {
			t.Fatalf("rollback 5 output mismatch:\ngot:  %#v\nwant: %#v", got, want)
		}
	})

	t.Run("rollback_storefront_to_default", func(t *testing.T) {
		res, err := session.CallTool(context.Background(), &mcp.CallToolParams{
			Name: "rollback_storefront", Arguments: map[string]any{"revision": 0, "expected_live_revision": 9},
		})
		if err != nil || res.IsError {
			t.Fatalf("rollback_storefront 0 failed: err=%v res=%+v", err, res)
		}
		want := map[string]any{"live_revision": float64(9), "restored_from": float64(0)}
		if got := structuredJSON(t, res); !reflect.DeepEqual(got, want) {
			t.Fatalf("rollback 0 output mismatch:\ngot:  %#v\nwant: %#v", got, want)
		}
	})

	assertCallsEqual(t, caller.snapshot(), []recordedCall{
		{key: testAPIKey, method: http.MethodGet, path: "/api/v1/storefront?revision=live"},
		{key: testAPIKey, method: http.MethodPost, path: "/api/v1/storefront/publish", body: map[string]any{"revision": 8}},
		{key: testAPIKey, method: http.MethodPost, path: "/api/v1/storefront/rollback", body: map[string]any{"revision": 5, "expected_live_revision": 8}},
		{key: testAPIKey, method: http.MethodPost, path: "/api/v1/storefront/rollback", body: map[string]any{"revision": 0, "expected_live_revision": 9}},
	})

	t.Run("publish_stops_when_live_lookup_fails", func(t *testing.T) {
		failCaller := &fakeCaller{
			handle: func(_ context.Context, _, method, _ string, _ any) (int, []byte, error) {
				if method == http.MethodPost {
					t.Error("POST /publish must not run when GET live fails")
					return http.StatusInternalServerError, []byte(`{"message":"unexpected post"}`), nil
				}
				return http.StatusForbidden, []byte(`{"message":"forbidden"}`), nil
			},
		}
		s := newStorefrontTestClient(t, failCaller, testAPIKey, true)
		res, err := s.CallTool(context.Background(), &mcp.CallToolParams{Name: "publish_storefront", Arguments: map[string]any{"revision": 8}})
		if err != nil || !res.IsError {
			t.Fatalf("expected isError=true, got err=%v res=%+v", err, res)
		}
		if text := resultText(t, res); !strings.Contains(text, "storefront.edit") {
			t.Fatalf("unexpected error text: %q", text)
		}
		assertCallsEqual(t, failCaller.snapshot(), []recordedCall{
			{key: testAPIKey, method: http.MethodGet, path: "/api/v1/storefront?revision=live"},
		})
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
		res, err := s.CallTool(context.Background(), &mcp.CallToolParams{Name: "publish_storefront", Arguments: map[string]any{"revision": 8}})
		if err != nil || !res.IsError {
			t.Fatalf("expected isError=true, got err=%v res=%+v", err, res)
		}
		if text := resultText(t, res); !strings.Contains(text, "storefront.publish") {
			t.Fatalf("unexpected error text: %q", text)
		}
		assertCallsEqual(t, postFailCaller.snapshot(), []recordedCall{
			{key: testAPIKey, method: http.MethodGet, path: "/api/v1/storefront?revision=live"},
			{key: testAPIKey, method: http.MethodPost, path: "/api/v1/storefront/publish", body: map[string]any{"revision": 8}},
		})
	})
}

func TestTransferToolsExportAndImportReminders(t *testing.T) {
	contrastJSON := `[{"foreground":"primary","background":"background","ratio":6.1,"required":4.5}]`
	docTitle := map[string]any{
		"format": "eventin.storefront", "schema_version": 1, "app_version": "1.2.0", "exported_at": "2027-01-02T03:00:00Z",
		"config": map[string]any{"schema_version": 1, "theme": map[string]any{"primary": "#1d5f8a"}, "seo": map[string]any{"title": "Asal"}},
	}
	docDesc := map[string]any{
		"format": "eventin.storefront", "schema_version": 1, "app_version": "1.2.0", "exported_at": "2027-01-02T03:00:00Z",
		"config": map[string]any{"schema_version": 1, "theme": map[string]any{"primary": "#1d5f8a"}, "seo": map[string]any{"description": "Desk Asal"}},
	}
	docEmpty := map[string]any{
		"format": "eventin.storefront", "schema_version": 1, "app_version": "1.2.0", "exported_at": "2027-01-02T03:00:00Z",
		"config": map[string]any{"schema_version": 1, "theme": map[string]any{"primary": "#1d5f8a"}, "seo": map[string]any{}},
	}
	caller := &fakeCaller{
		handle: func(_ context.Context, _, method, path string, body any) (int, []byte, error) {
			if method == http.MethodGet && path == "/api/v1/storefront/export?revision=live" {
				raw, _ := json.Marshal(map[string]any{"data": docTitle})
				return http.StatusOK, raw, nil
			}
			if method == http.MethodPost && path == "/api/v1/storefront/import" {
				raw, _ := json.Marshal(body)
				if strings.Contains(string(raw), `"title":"Asal"`) {
					return http.StatusOK, []byte(`{"data":{"revision":10,"config":{"schema_version":1,"theme":{"primary":"#1d5f8a"},"seo":{"title":"Asal"}},"resolved_theme":{},"contrast":` + contrastJSON + `,"live_revision":7,"draft_revision":10,"head_revision":10}}`), nil
				}
				if strings.Contains(string(raw), `"description":"Desk Asal"`) {
					return http.StatusOK, []byte(`{"data":{"revision":11,"config":{"schema_version":1,"theme":{"primary":"#1d5f8a"},"seo":{"description":"Desk Asal"}},"resolved_theme":{},"contrast":` + contrastJSON + `,"live_revision":7,"draft_revision":11,"head_revision":11}}`), nil
				}
				return http.StatusOK, []byte(`{"data":{"revision":12,"config":{"schema_version":1,"theme":{"primary":"#1d5f8a"},"seo":{}},"resolved_theme":{},"contrast":` + contrastJSON + `,"live_revision":7,"draft_revision":12,"head_revision":12}}`), nil
			}
			return http.StatusNotFound, []byte(`{"message":"unexpected"}`), nil
		},
	}
	session := newStorefrontTestClient(t, caller, testAPIKey, true)
	wantContrast := []any{map[string]any{"foreground": "primary", "background": "background", "ratio": 6.1, "required": 4.5}}
	const reminder = "Periksa judul dan deskripsi SEO; dokumen mungkin menyebut penyelenggara lain."

	t.Run("export_storefront_default_live", func(t *testing.T) {
		res, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: "export_storefront"})
		if err != nil || res.IsError {
			t.Fatalf("export_storefront failed: err=%v res=%+v", err, res)
		}
		if got := structuredJSON(t, res); !reflect.DeepEqual(got, normalizeJSONValue(t, docTitle)) {
			t.Fatalf("export doc mismatch:\ngot:  %#v\nwant: %#v", got, docTitle)
		}
	})

	for _, tc := range []struct {
		name      string
		doc       map[string]any
		draftRev  float64
		reminders []any
	}{
		{"import_with_title_adds_reminder", docTitle, 10, []any{reminder}},
		{"import_with_description_only_adds_reminder", docDesc, 11, []any{reminder}},
		{"import_without_seo_has_no_reminder", docEmpty, 12, []any{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			res, err := session.CallTool(context.Background(), &mcp.CallToolParams{
				Name: "import_storefront", Arguments: map[string]any{"expected_revision": 7, "document": tc.doc},
			})
			if err != nil || res.IsError {
				t.Fatalf("%s failed: err=%v res=%+v", tc.name, err, res)
			}
			want := map[string]any{"draft_revision": tc.draftRev, "contrast": wantContrast, "reminders": tc.reminders}
			if got := structuredJSON(t, res); !reflect.DeepEqual(got, want) {
				t.Fatalf("%s output mismatch:\ngot:  %#v\nwant: %#v", tc.name, got, want)
			}
		})
	}

	assertCallsEqual(t, caller.snapshot(), []recordedCall{
		{key: testAPIKey, method: http.MethodGet, path: "/api/v1/storefront/export?revision=live"},
		{key: testAPIKey, method: http.MethodPost, path: "/api/v1/storefront/import", body: map[string]any{"expected_revision": 7, "document": docTitle}},
		{key: testAPIKey, method: http.MethodPost, path: "/api/v1/storefront/import", body: map[string]any{"expected_revision": 7, "document": docDesc}},
		{key: testAPIKey, method: http.MethodPost, path: "/api/v1/storefront/import", body: map[string]any{"expected_revision": 7, "document": docEmpty}},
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
			Name: "update_site_identity", Arguments: map[string]any{"name": "Panitia Baru"},
		})
		if err != nil || res.IsError {
			t.Fatalf("update_site_identity failed: err=%v res=%+v", err, res)
		}
		want := map[string]any{"app_name": "Eventin", "name": "Panitia Baru", "description": "Desc", "contact": "a@example.com"}
		if got := structuredJSON(t, res); !reflect.DeepEqual(got, want) {
			t.Fatalf("merged identity mismatch:\ngot:  %#v\nwant: %#v", got, want)
		}
		assertCallsEqual(t, caller.snapshot(), []recordedCall{
			{key: testAPIKey, method: http.MethodGet, path: "/api/v1/organizer"},
			{key: testAPIKey, method: http.MethodPut, path: "/api/v1/organizer", body: want},
		})
	})

	for _, tc := range []struct {
		name string
		args map[string]any
	}{
		{"rejects_missing_app_name_and_name", map[string]any{"description": "Hanya deskripsi"}},
		{"rejects_missing_name_when_app_name_sent", map[string]any{"app_name": "Eventin Baru"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			caller := &fakeCaller{
				handle: func(_ context.Context, _, method, _ string, _ any) (int, []byte, error) {
					if method == http.MethodPut {
						t.Error("PUT must not be called when initial identity lacks app_name or name")
						return http.StatusInternalServerError, []byte(`{"message":"unexpected put"}`), nil
					}
					return http.StatusOK, []byte(`{"data":null}`), nil
				},
			}
			session := newStorefrontTestClient(t, caller, testAPIKey, true)
			res, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: "update_site_identity", Arguments: tc.args})
			if err != nil || !res.IsError {
				t.Fatalf("expected isError=true, got err=%v res=%+v", err, res)
			}
			if text := resultText(t, res); !strings.Contains(text, "app_name") || !strings.Contains(text, "name") {
				t.Fatalf("unexpected error text: %q", text)
			}
			assertCallsEqual(t, caller.snapshot(), []recordedCall{
				{key: testAPIKey, method: http.MethodGet, path: "/api/v1/organizer"},
			})
		})
	}

	t.Run("identity_403_on_put_names_publish_scope", func(t *testing.T) {
		caller := &fakeCaller{
			handle: func(_ context.Context, _, method, _ string, _ any) (int, []byte, error) {
				if method == http.MethodGet {
					return http.StatusOK, []byte(`{"data":{"app_name":"Eventin","name":"Lama","description":"","contact":""}}`), nil
				}
				return http.StatusForbidden, []byte(`{"message":"forbidden"}`), nil
			},
		}
		session := newStorefrontTestClient(t, caller, testAPIKey, true)
		res, err := session.CallTool(context.Background(), &mcp.CallToolParams{
			Name: "update_site_identity", Arguments: map[string]any{"name": "Baru"},
		})
		if err != nil || !res.IsError {
			t.Fatalf("expected isError=true, got err=%v res=%+v", err, res)
		}
		if text := resultText(t, res); !strings.Contains(text, "storefront.publish") {
			t.Fatalf("unexpected 403 text on PUT organizer: %q", text)
		}
		assertCallsEqual(t, caller.snapshot(), []recordedCall{
			{key: testAPIKey, method: http.MethodGet, path: "/api/v1/organizer"},
			{key: testAPIKey, method: http.MethodPut, path: "/api/v1/organizer", body: map[string]any{"app_name": "Eventin", "name": "Baru", "description": "", "contact": ""}},
		})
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
			Name: "update_site_identity", Arguments: map[string]any{"app_name": "Eventin Baru", "name": "Yayasan Uji"},
		})
		if err != nil || res.IsError {
			t.Fatalf("update_site_identity create failed: err=%v res=%+v", err, res)
		}
		want := map[string]any{"app_name": "Eventin Baru", "name": "Yayasan Uji", "description": "", "contact": ""}
		if got := structuredJSON(t, res); !reflect.DeepEqual(got, want) {
			t.Fatalf("created identity mismatch:\ngot:  %#v\nwant: %#v", got, want)
		}
		assertCallsEqual(t, caller.snapshot(), []recordedCall{
			{key: testAPIKey, method: http.MethodGet, path: "/api/v1/organizer"},
			{key: testAPIKey, method: http.MethodPut, path: "/api/v1/organizer", body: want},
		})
	})
}
