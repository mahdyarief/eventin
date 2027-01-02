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
	if len(fullList.Tools) != 15 {
		t.Fatalf("got %d tools when Storefront=true, want 15", len(fullList.Tools))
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
		for _, forbidden := range []string{"delete_event", "cancel_event", "attendee", "checkin", "user", "role", "api_key"} {
			if strings.Contains(tool.Name, forbidden) {
				t.Errorf("forbidden tool exposed: %q", tool.Name)
			}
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
	caller := &fakeCaller{
		handle: func(_ context.Context, _, method, path string, body any) (int, []byte, error) {
			switch method + " " + path {
			case "GET /api/v1/storefront?revision=draft":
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
			case "GET /api/v1/storefront/revisions?limit=5&before=10":
				return http.StatusOK, []byte(`{"data":[{
					"number":9,"schema_version":1,"note":"Uji","state":"draft","restored_from":null,
					"created_by_name":"Ahmad","api_key_name":"Agent","created_at":"2027-01-02T03:00:00Z",
					"published_at":null,"swatches":{"background":"#faf9f4","primary":"#1d5f8a","accent":"#e9f2ec"}
				}],"metadata":{"next_before":8}}`), nil
			default:
				return http.StatusNotFound, []byte(`{"message":"unexpected"}`), nil
			}
		},
	}

	session := newStorefrontTestClient(t, caller, testAPIKey, true)

	t.Run("get_storefront", func(t *testing.T) {
		res, err := session.CallTool(context.Background(), &mcp.CallToolParams{
			Name:      "get_storefront",
			Arguments: map[string]any{"revision": "draft"},
		})
		if err != nil || res.IsError {
			t.Fatalf("get_storefront failed: err=%v res=%+v", err, res)
		}
		got := structuredJSON(t, res)
		if got["live_revision"] != float64(7) || got["draft_revision"] != float64(8) || got["head_revision"] != float64(8) {
			t.Fatalf("unexpected revisions: %#v", got)
		}
		var wantSchema map[string]any
		_ = json.Unmarshal(storefront.JSONSchema(), &wantSchema)
		if !reflect.DeepEqual(got["json_schema"], wantSchema) {
			t.Fatalf("json_schema does not match storefront.JSONSchema()")
		}
		if _, ok := got["color_rules"].(map[string]any); !ok {
			t.Fatalf("missing color_rules in get_storefront output: %#v", got)
		}
	})

	t.Run("update_theme_preserves_null_and_omits_unsent", func(t *testing.T) {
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
		got := structuredJSON(t, res)
		if got["draft_revision"] != float64(9) {
			t.Fatalf("draft_revision = %v, want 9", got["draft_revision"])
		}
	})

	t.Run("update_seo_preserves_null_and_omits_unsent", func(t *testing.T) {
		res, err := session.CallTool(context.Background(), &mcp.CallToolParams{
			Name: "update_seo",
			Arguments: map[string]any{
				"expected_revision": 8,
				"title":             "Judul Baru",
				"description":       nil,
			},
		})
		if err != nil || res.IsError {
			t.Fatalf("update_seo failed: err=%v res=%+v", err, res)
		}
		got := structuredJSON(t, res)
		if got["draft_revision"] != float64(9) {
			t.Fatalf("draft_revision = %v, want 9", got["draft_revision"])
		}
	})

	t.Run("discard_storefront_draft", func(t *testing.T) {
		res, err := session.CallTool(context.Background(), &mcp.CallToolParams{
			Name:      "discard_storefront_draft",
			Arguments: map[string]any{"expected_revision": 9},
		})
		if err != nil || res.IsError {
			t.Fatalf("discard_storefront_draft failed: err=%v res=%+v", err, res)
		}
		got := structuredJSON(t, res)
		if got["live_revision"] != float64(7) {
			t.Fatalf("live_revision = %v, want 7", got["live_revision"])
		}
	})

	t.Run("preview_storefront", func(t *testing.T) {
		res, err := session.CallTool(context.Background(), &mcp.CallToolParams{
			Name:      "preview_storefront",
			Arguments: map[string]any{"revision": 9},
		})
		if err != nil || res.IsError {
			t.Fatalf("preview_storefront failed: err=%v res=%+v", err, res)
		}
		got := structuredJSON(t, res)
		if got["url"] != "https://acara.example.com/?preview=tok" || got["expires_at"] != "2027-01-02T04:00:00Z" {
			t.Fatalf("unexpected preview output: %#v", got)
		}
	})

	t.Run("list_storefront_revisions", func(t *testing.T) {
		res, err := session.CallTool(context.Background(), &mcp.CallToolParams{
			Name:      "list_storefront_revisions",
			Arguments: map[string]any{"limit": 5, "before": 10},
		})
		if err != nil || res.IsError {
			t.Fatalf("list_storefront_revisions failed: err=%v res=%+v", err, res)
		}
		got := structuredJSON(t, res)
		if got["next_before"] != float64(8) {
			t.Fatalf("next_before = %v, want 8", got["next_before"])
		}
		revs := got["revisions"].([]any)
		if len(revs) != 1 {
			t.Fatalf("revisions len = %d, want 1", len(revs))
		}
	})

	calls := caller.snapshot()
	if len(calls) != 6 {
		t.Fatalf("got %d REST calls, want 6: %+v", len(calls), calls)
	}
	themeBody, _ := json.Marshal(calls[1].body)
	if !strings.Contains(string(themeBody), `"accent":null`) || !strings.Contains(string(themeBody), `"primary":"#1d5f8a"`) || strings.Contains(string(themeBody), `"muted"`) {
		t.Fatalf("update_theme body did not preserve null / omit unsent keys: %s", themeBody)
	}
	seoBody, _ := json.Marshal(calls[2].body)
	if !strings.Contains(string(seoBody), `"description":null`) || !strings.Contains(string(seoBody), `"title":"Judul Baru"`) {
		t.Fatalf("update_seo body did not preserve null: %s", seoBody)
	}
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
	if calls := caller.snapshot(); len(calls) != 0 {
		t.Fatalf("expected 0 caller invocations, got %+v", calls)
	}
}
