package mcpserver_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"eventin/internal/lib/storefront"
	"eventin/internal/mcpserver"
)

func newStorefrontTestClient(t *testing.T, caller mcpserver.Caller, key string, enableStorefront bool) *mcp.ClientSession {
	t.Helper()
	handler := mcpserver.New(caller, mcpserver.Options{
		Version:    testVersion,
		PublicURL:  testPublicURL,
		Storefront: enableStorefront,
	})
	ts := httptest.NewServer(handler)
	t.Cleanup(ts.Close)

	httpClient := &http.Client{
		Transport: keyRoundTripper{base: ts.Client().Transport, key: key},
	}
	transport := &mcp.StreamableClientTransport{
		Endpoint:             ts.URL,
		HTTPClient:           httpClient,
		DisableStandaloneSSE: true,
	}
	client := mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "0.1.0"}, nil)
	session, err := client.Connect(context.Background(), transport, nil)
	if err != nil {
		t.Fatalf("connect MCP client: %v", err)
	}
	t.Cleanup(func() { _ = session.Close() })
	return session
}

func assertCallsEqual(t *testing.T, got []recordedCall, want []recordedCall) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("got %d REST calls, want %d:\ngot:  %+v\nwant: %+v", len(got), len(want), got, want)
	}
	for i := range want {
		if got[i].key != want[i].key || got[i].method != want[i].method || got[i].path != want[i].path {
			t.Errorf("call[%d] header mismatch:\ngot:  key=%q method=%q path=%q\nwant: key=%q method=%q path=%q",
				i, got[i].key, got[i].method, got[i].path, want[i].key, want[i].method, want[i].path)
		}
		gotBody := normalizeJSONValue(t, got[i].body)
		wantBody := normalizeJSONValue(t, want[i].body)
		if !reflect.DeepEqual(gotBody, wantBody) {
			t.Errorf("call[%d] body mismatch:\ngot:  %#v\nwant: %#v", i, gotBody, wantBody)
		}
	}
}

func normalizeJSONValue(t *testing.T, v any) any {
	t.Helper()
	if v == nil {
		return nil
	}
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("marshal value %#v: %v", v, err)
	}
	var out any
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("unmarshal value %s: %v", raw, err)
	}
	return out
}

func TestStorefrontToolsListCountsHintsAndSafety(t *testing.T) {
	readOnlySession := newStorefrontTestClient(t, &fakeCaller{}, testAPIKey, false)
	readOnlyList, err := readOnlySession.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatalf("tools/list (Storefront=false): %v", err)
	}
	if len(readOnlyList.Tools) != 4 {
		t.Fatalf("got %d tools when Storefront=false, want 4", len(readOnlyList.Tools))
	}

	fullSession := newStorefrontTestClient(t, &fakeCaller{}, testAPIKey, true)
	fullList, err := fullSession.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatalf("tools/list (Storefront=true): %v", err)
	}
	if len(fullList.Tools) != 22 {
		t.Fatalf("got %d tools when Storefront=true, want 22", len(fullList.Tools))
	}

	wantHints := map[string]struct {
		readOnly    bool
		destructive bool
	}{
		"get_installation_info":     {readOnly: true},
		"get_site_identity":         {readOnly: true},
		"list_events":               {readOnly: true},
		"get_event":                 {readOnly: true},
		"get_storefront":            {readOnly: true},
		"list_storefront_revisions": {readOnly: true},
		"export_storefront":         {readOnly: true},
		"update_theme":              {readOnly: false, destructive: false},
		"update_seo":                {readOnly: false, destructive: false},
		"preview_storefront":        {readOnly: false, destructive: false},
		"import_storefront":         {readOnly: false, destructive: false},
		"discard_storefront_draft":  {readOnly: false, destructive: true},
		"publish_storefront":        {readOnly: false, destructive: true},
		"rollback_storefront":       {readOnly: false, destructive: true},
		"update_site_identity":      {readOnly: false, destructive: true},
		"upload_site_image":         {readOnly: false, destructive: true},
		"delete_site_image":         {readOnly: false, destructive: true},
		"set_hero_visibility":       {readOnly: false, destructive: true},
		"create_event":              {readOnly: false, destructive: false},
		"update_event":              {readOnly: false, destructive: true},
		"upload_event_image":        {readOnly: false, destructive: true},
		"delete_event_image":        {readOnly: false, destructive: true},
	}

	seen := make([]string, 0, len(fullList.Tools))
	for _, tool := range fullList.Tools {
		seen = append(seen, tool.Name)
		want, ok := wantHints[tool.Name]
		if !ok {
			t.Errorf("unexpected tool registered: %q", tool.Name)
			continue
		}
		if tool.Annotations == nil {
			t.Errorf("tool %q missing annotations", tool.Name)
			continue
		}
		if tool.Annotations.ReadOnlyHint != want.readOnly {
			t.Errorf("tool %q readOnlyHint = %v, want %v", tool.Name, tool.Annotations.ReadOnlyHint, want.readOnly)
		}
		if !want.readOnly {
			if tool.Annotations.DestructiveHint == nil || *tool.Annotations.DestructiveHint != want.destructive {
				t.Errorf("tool %q destructiveHint = %v, want %v", tool.Name, tool.Annotations.DestructiveHint, want.destructive)
			}
		}
		checkToolDescriptionAndSchema(t, tool)
		for _, forbidden := range []string{"cancel_event", "publish_event", "archive_event", "attendee", "checkin", "user", "role", "api_key"} {
			if strings.Contains(tool.Name, forbidden) {
				t.Errorf("forbidden tool exposed: %q", tool.Name)
			}
		}
		if tool.Name == "delete_event" {
			t.Errorf("forbidden tool exposed: %q", tool.Name)
		}
	}
	slices.Sort(seen)
	if len(seen) != len(wantHints) {
		t.Fatalf("seen %d tools, want %d: %v", len(seen), len(wantHints), seen)
	}
}

func checkToolDescriptionAndSchema(t *testing.T, tool *mcp.Tool) {
	t.Helper()
	switch tool.Name {
	case "publish_storefront", "rollback_storefront":
		if !strings.Contains(tool.Description, "Langsung terlihat pengunjung.") {
			t.Errorf("%s description missing live-impact warning: %q", tool.Name, tool.Description)
		}
	case "update_site_identity":
		desc := strings.ToLower(tool.Description)
		for _, sub := range []string{"email", "langsung tayang", "tidak ikut rollback"} {
			if !strings.Contains(desc, sub) {
				t.Errorf("update_site_identity description missing %q: %q", sub, tool.Description)
			}
		}
	case "update_theme":
		var ssot struct {
			Properties struct {
				Theme struct {
					Properties map[string]any `json:"properties"`
				} `json:"theme"`
			} `json:"properties"`
		}
		if err := json.Unmarshal(storefront.JSONSchema(), &ssot); err != nil {
			t.Fatalf("unmarshal storefront.JSONSchema: %v", err)
		}
		schema := tool.InputSchema.(map[string]any)
		props := schema["properties"].(map[string]any)
		tokensSchema := props["tokens"].(map[string]any)
		tokenProps := tokensSchema["properties"].(map[string]any)
		if len(tokenProps) != len(ssot.Properties.Theme.Properties) {
			t.Fatalf("update_theme tokens count = %d, want %d", len(tokenProps), len(ssot.Properties.Theme.Properties))
		}
		for name := range ssot.Properties.Theme.Properties {
			if _, ok := tokenProps[name]; !ok {
				t.Errorf("update_theme schema missing token %q from storefront.JSONSchema()", name)
			}
		}
	}
}

func TestStorefrontDraftToolsHappyPaths(t *testing.T) {
	revItemJSON := `{"number":9,"schema_version":1,"note":"Uji","state":"draft","restored_from":null,"created_by_name":"Ahmad","api_key_name":"Agent","created_at":"2027-01-02T03:00:00Z","published_at":null,"swatches":{"background":"#faf9f4","primary":"#1d5f8a","accent":"#e9f2ec"}}`
	caller := &fakeCaller{
		handle: func(_ context.Context, _, method, path string, _ any) (int, []byte, error) {
			switch method + " " + path {
			case "GET /api/v1/storefront?revision=draft", "GET /api/v1/storefront?revision=5":
				return http.StatusOK, []byte(`{"data":{
					"revision":8,"config":{"schema_version":1,"theme":{"primary":"#1d5f8a"},"seo":{"title":"Judul"}},
					"resolved_theme":{"background":"#faf9f4","primary":"#1d5f8a"},
					"contrast":[{"foreground":"primary","background":"background","ratio":6.1,"required":4.5}],
					"live_revision":7,"draft_revision":8,"head_revision":8
				}}`), nil
			case "PATCH /api/v1/storefront/draft":
				return http.StatusOK, []byte(`{"data":{
					"revision":9,"config":{"schema_version":1,"theme":{"primary":"#1d5f8a"},"seo":{"title":"Judul Baru"}},
					"resolved_theme":{"background":"#faf9f4","primary":"#1d5f8a"},
					"contrast":[{"foreground":"primary","background":"background","ratio":6.1,"required":4.5}],
					"live_revision":7,"draft_revision":9,"head_revision":9
				}}`), nil
			case "DELETE /api/v1/storefront/draft":
				return http.StatusOK, []byte(`{"data":{
					"revision":7,"config":{"schema_version":1,"theme":{},"seo":{}},
					"resolved_theme":{"background":"#faf9f4"},"contrast":[],
					"live_revision":7,"draft_revision":null,"head_revision":7
				}}`), nil
			case "POST /api/v1/storefront/revisions/9/preview":
				return http.StatusOK, []byte(`{"data":{"url":"https://acara.example.com/?preview=tok","expires_at":"2027-01-02T04:00:00Z"}}`), nil
			case "GET /api/v1/storefront/revisions?limit=5&before=10", "GET /api/v1/storefront/revisions?limit=20":
				return http.StatusOK, []byte(`{"data":[` + revItemJSON + `],"metadata":{"next_before":8}}`), nil
			default:
				return http.StatusNotFound, []byte(`{"message":"unexpected"}`), nil
			}
		},
	}

	session := newStorefrontTestClient(t, caller, testAPIKey, true)
	var wantSchema map[string]any
	_ = json.Unmarshal(storefront.JSONSchema(), &wantSchema)
	wantGetOut := map[string]any{
		"config":         map[string]any{"schema_version": float64(1), "theme": map[string]any{"primary": "#1d5f8a"}, "seo": map[string]any{"title": "Judul"}},
		"resolved_theme": map[string]any{"background": "#faf9f4", "primary": "#1d5f8a"},
		"contrast":       []any{map[string]any{"foreground": "primary", "background": "background", "ratio": 6.1, "required": 4.5}},
		"live_revision":  float64(7),
		"draft_revision": float64(8),
		"head_revision":  float64(8),
		"json_schema":    wantSchema,
		"color_rules": map[string]any{
			"surface":  "background, card: OKLCH L >= 0,94 dan C <= 0,03.",
			"pastel":   "muted, accent: OKLCH L >= 0,90 dan C <= 0,05.",
			"solid":    "primary, primary_deep: OKLCH L 0,20-0,60 dan selalu buram.",
			"contrast": "Ambang kontras WCAG dari tokens.json: 3:1, 4,5:1 (lihat pasangan dan batas tiap elemen di contrast[]; primary_foreground selalu #ffffff).",
			"derived":  "card_foreground, popover_foreground, secondary_foreground = foreground; popover = card; secondary = muted; primary_foreground = #ffffff.",
		},
	}

	t.Run("get_storefront_draft", func(t *testing.T) {
		res, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: "get_storefront", Arguments: map[string]any{"revision": "draft"}})
		if err != nil || res.IsError {
			t.Fatalf("get_storefront draft failed: err=%v res=%+v", err, res)
		}
		if got := structuredJSON(t, res); !reflect.DeepEqual(got, wantGetOut) {
			t.Fatalf("get_storefront output mismatch:\ngot:  %#v\nwant: %#v", got, wantGetOut)
		}
	})

	t.Run("get_storefront_numbered", func(t *testing.T) {
		res, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: "get_storefront", Arguments: map[string]any{"revision": 5}})
		if err != nil || res.IsError {
			t.Fatalf("get_storefront 5 failed: err=%v res=%+v", err, res)
		}
		if got := structuredJSON(t, res); !reflect.DeepEqual(got, wantGetOut) {
			t.Fatalf("get_storefront numbered output mismatch:\ngot:  %#v\nwant: %#v", got, wantGetOut)
		}
	})

	t.Run("update_theme_full_contract", func(t *testing.T) {
		res, err := session.CallTool(context.Background(), &mcp.CallToolParams{
			Name: "update_theme",
			Arguments: map[string]any{
				"expected_revision": 8,
				"tokens":            map[string]any{"primary": "#1d5f8a", "accent": nil},
				"note":              "Palet biru",
			},
		})
		if err != nil || res.IsError {
			t.Fatalf("update_theme failed: err=%v res=%+v", err, res)
		}
		want := map[string]any{
			"draft_revision": float64(9),
			"resolved_theme": map[string]any{"background": "#faf9f4", "primary": "#1d5f8a"},
			"contrast":       []any{map[string]any{"foreground": "primary", "background": "background", "ratio": 6.1, "required": 4.5}},
		}
		if got := structuredJSON(t, res); !reflect.DeepEqual(got, want) {
			t.Fatalf("update_theme output mismatch:\ngot:  %#v\nwant: %#v", got, want)
		}
	})

	t.Run("update_seo_full_contract", func(t *testing.T) {
		res, err := session.CallTool(context.Background(), &mcp.CallToolParams{
			Name:      "update_seo",
			Arguments: map[string]any{"expected_revision": 8, "title": "Judul Baru", "description": nil},
		})
		if err != nil || res.IsError {
			t.Fatalf("update_seo failed: err=%v res=%+v", err, res)
		}
		want := map[string]any{"draft_revision": float64(9), "seo": map[string]any{"title": "Judul Baru"}}
		if got := structuredJSON(t, res); !reflect.DeepEqual(got, want) {
			t.Fatalf("update_seo output mismatch:\ngot:  %#v\nwant: %#v", got, want)
		}
	})

	t.Run("discard_storefront_draft", func(t *testing.T) {
		res, err := session.CallTool(context.Background(), &mcp.CallToolParams{
			Name: "discard_storefront_draft", Arguments: map[string]any{"expected_revision": 9},
		})
		if err != nil || res.IsError {
			t.Fatalf("discard_storefront_draft failed: err=%v res=%+v", err, res)
		}
		if got := structuredJSON(t, res); !reflect.DeepEqual(got, map[string]any{"live_revision": float64(7)}) {
			t.Fatalf("discard output mismatch: %#v", got)
		}
	})

	t.Run("preview_storefront", func(t *testing.T) {
		res, err := session.CallTool(context.Background(), &mcp.CallToolParams{
			Name: "preview_storefront", Arguments: map[string]any{"revision": 9},
		})
		if err != nil || res.IsError {
			t.Fatalf("preview_storefront failed: err=%v res=%+v", err, res)
		}
		want := map[string]any{"url": "https://acara.example.com/?preview=tok", "expires_at": "2027-01-02T04:00:00Z"}
		if got := structuredJSON(t, res); !reflect.DeepEqual(got, want) {
			t.Fatalf("preview output mismatch: %#v", got)
		}
	})

	t.Run("list_storefront_revisions_with_params", func(t *testing.T) {
		res, err := session.CallTool(context.Background(), &mcp.CallToolParams{
			Name: "list_storefront_revisions", Arguments: map[string]any{"limit": 5, "before": 10},
		})
		if err != nil || res.IsError {
			t.Fatalf("list_storefront_revisions failed: err=%v res=%+v", err, res)
		}
		var item map[string]any
		_ = json.Unmarshal([]byte(revItemJSON), &item)
		want := map[string]any{"revisions": []any{item}, "next_before": float64(8)}
		if got := structuredJSON(t, res); !reflect.DeepEqual(got, want) {
			t.Fatalf("list_storefront_revisions mismatch:\ngot:  %#v\nwant: %#v", got, want)
		}
	})

	t.Run("list_storefront_revisions_default_limit", func(t *testing.T) {
		res, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: "list_storefront_revisions"})
		if err != nil || res.IsError {
			t.Fatalf("list_storefront_revisions default failed: err=%v res=%+v", err, res)
		}
	})

	assertCallsEqual(t, caller.snapshot(), []recordedCall{
		{key: testAPIKey, method: http.MethodGet, path: "/api/v1/storefront?revision=draft"},
		{key: testAPIKey, method: http.MethodGet, path: "/api/v1/storefront?revision=5"},
		{key: testAPIKey, method: http.MethodPatch, path: "/api/v1/storefront/draft", body: map[string]any{
			"expected_revision": 8, "theme": map[string]any{"primary": "#1d5f8a", "accent": nil}, "note": "Palet biru",
		}},
		{key: testAPIKey, method: http.MethodPatch, path: "/api/v1/storefront/draft", body: map[string]any{
			"expected_revision": 8, "seo": map[string]any{"title": "Judul Baru", "description": nil},
		}},
		{key: testAPIKey, method: http.MethodDelete, path: "/api/v1/storefront/draft", body: map[string]any{"expected_revision": 9}},
		{key: testAPIKey, method: http.MethodPost, path: "/api/v1/storefront/revisions/9/preview"},
		{key: testAPIKey, method: http.MethodGet, path: "/api/v1/storefront/revisions?limit=5&before=10"},
		{key: testAPIKey, method: http.MethodGet, path: "/api/v1/storefront/revisions?limit=20"},
	})
}

func TestStorefrontRejectsEmptyPatches(t *testing.T) {
	caller := &fakeCaller{}
	session := newStorefrontTestClient(t, caller, testAPIKey, true)

	for _, tc := range []struct {
		name string
		tool string
		args map[string]any
	}{
		{name: "empty_tokens", tool: "update_theme", args: map[string]any{"expected_revision": 1, "tokens": map[string]any{}}},
		{name: "empty_seo", tool: "update_seo", args: map[string]any{"expected_revision": 1}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			res, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: tc.tool, Arguments: tc.args})
			if err != nil {
				t.Fatalf("expected tool error, got protocol error: %v", err)
			}
			if !res.IsError {
				t.Fatalf("expected isError=true for %s", tc.name)
			}
		})
	}
	assertCallsEqual(t, caller.snapshot(), nil)
}
