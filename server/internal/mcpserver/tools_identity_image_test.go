package mcpserver_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"net/http"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"eventin/internal/mcpserver"
)

func TestSiteImageTools(t *testing.T) {
	const logoURL = "/api/v1/media/site/123e4567-e89b-12d3-a456-426614174000.png"
	image := []byte("\x89PNG uji")
	encoded := base64.StdEncoding.EncodeToString(image)

	for _, tc := range []struct {
		name, tool string
		args       map[string]any
		status     int
		response   string
		wantMethod string
		wantPath   string
		wantError  string
	}{
		{"upload logo", "upload_site_image", map[string]any{"kind": "logo", "image_base64": encoded}, http.StatusOK,
			`{"data":{"app_name":"A","name":"B","logo_url":"` + logoURL + `"}}`, http.MethodPost, "/api/v1/organizer/logo", ""},
		{"delete icon", "delete_site_image", map[string]any{"kind": "icon"}, http.StatusOK,
			`{"data":{"app_name":"A","name":"B","logo_url":"` + logoURL + `"}}`, http.MethodDelete, "/api/v1/organizer/icon", ""},
		{"upload hero", "upload_site_image", map[string]any{"kind": "hero", "image_base64": encoded}, http.StatusOK,
			`{"data":{"app_name":"A","name":"B","logo_url":"` + logoURL + `"}}`, http.MethodPost, "/api/v1/organizer/hero", ""},
		{"hide hero", "set_hero_visibility", map[string]any{"hidden": true}, http.StatusOK,
			`{"data":{"app_name":"A","name":"B","logo_url":"` + logoURL + `","hero_hidden":true}}`, http.MethodPut, "/api/v1/organizer/hero", ""},
		{"hero visibility without a value", "set_hero_visibility", map[string]any{}, 0, "", "", "", "hidden"},
		{"missing permission", "upload_site_image", map[string]any{"kind": "logo", "image_base64": encoded}, http.StatusForbidden,
			`{"message":"forbidden"}`, http.MethodPost, "/api/v1/organizer/logo", "storefront.publish"},
		{"rejected image", "upload_site_image", map[string]any{"kind": "icon", "image_base64": encoded}, http.StatusBadRequest,
			`{"message":"Format gambar tidak didukung."}`, http.MethodPost, "/api/v1/organizer/icon", "400: Format gambar tidak didukung."},
		{"data URL", "upload_site_image", map[string]any{"kind": "logo", "image_base64": "data:image/png;base64," + encoded},
			0, "", "", "", "base64 standar"},
		{"unknown kind", "upload_site_image", map[string]any{"kind": "../events", "image_base64": encoded}, 0, "", "", "", "kind"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var sent any
			caller := &fakeCaller{handle: func(_ context.Context, _, _, _ string, body any) (int, []byte, error) {
				sent = body
				return tc.status, []byte(tc.response), nil
			}}
			session := newStorefrontTestClient(t, caller, testAPIKey, true)
			res, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: tc.tool, Arguments: tc.args})
			if err != nil {
				t.Fatal(err)
			}
			calls := caller.snapshot()
			if tc.wantPath == "" && len(calls) != 0 {
				t.Fatalf("invalid input reached REST: %+v", calls)
			}
			if tc.wantPath != "" && (len(calls) != 1 || calls[0].method != tc.wantMethod || calls[0].path != tc.wantPath) {
				t.Fatalf("calls = %+v, want %s %s", calls, tc.wantMethod, tc.wantPath)
			}
			if tc.wantMethod == http.MethodPost {
				if file, ok := sent.(mcpserver.FileUpload); !ok || !bytes.Equal(file, image) {
					t.Fatalf("sent body = %T %v, want the decoded file", sent, sent)
				}
			}
			if tc.wantError != "" {
				if text := resultText(t, res); !res.IsError || !strings.Contains(text, tc.wantError) {
					t.Fatalf("isError=%v text=%q, want %q", res.IsError, text, tc.wantError)
				}
				return
			}
			if res.IsError || structuredJSON(t, res)["logo_url"] != logoURL {
				t.Fatalf("result = %+v", res)
			}
		})
	}
}
