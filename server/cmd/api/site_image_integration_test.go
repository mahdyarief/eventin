package main

import (
	"bytes"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"image"
	"image/png"
	"io"
	"mime/multipart"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"eventin/internal/app"
	"eventin/internal/lib/permission"
	"eventin/internal/lib/siteimage"
	"eventin/internal/middlewares"
)

const siteLogoPath = "/api/v1/organizer/logo"

// testSiteImages covers the logo and icon from upload to the public head, over
// REST and MCP, against a server with its own upload directory.
func testSiteImages(t *testing.T, application *app.Application, db *sql.DB, superToken, userToken string) {
	t.Helper()
	isolated := *application
	isolated.Config.App.UploadDir = t.TempDir()
	server, err := newServer(&isolated)
	if err != nil {
		t.Fatal(err)
	}
	env := &apiKeyTestEnv{t: t, application: &isolated, db: db, server: server, superToken: superToken}
	super := []string{"Authorization", "Bearer " + superToken}
	logo := testLogoPNG(t)

	if _, err := db.ExecContext(t.Context(), `DELETE FROM organizer`); err != nil {
		t.Fatal(err)
	}
	if status, out := uploadSiteImage(t, server, siteLogoPath, logo, super...); status != http.StatusConflict {
		t.Fatalf("logo before the identity: %d %v, want 409", status, out)
	}
	identity := map[string]any{"app_name": "Kajian Uji", "name": "Panitia Uji", "description": "", "contact": ""}
	if status, out := env.call(server, http.MethodPut, "/api/v1/organizer", identity, super...); status != http.StatusOK {
		t.Fatalf("save identity: %d %v", status, out)
	}
	htmlWithoutLogo := fetchRootHTML(t, server)

	assertSiteImageAccess(t, env, logo, userToken)
	assertSiteImageRejections(t, server, super)
	if left := uploadedSiteFiles(t, &isolated); len(left) != 0 {
		t.Fatalf("rejected uploads left files: %v", left)
	}

	status, out := uploadSiteImage(t, server, siteLogoPath, logo, super...)
	if status != http.StatusOK {
		t.Fatalf("upload logo: %d %v", status, out)
	}
	logoURL := out["data"].(map[string]any)["logo_url"].(string)
	assertSiteImageServed(t, server, logoURL, logo)
	assertSiteImageServed(t, server, siteimage.CurrentLogoURL, logo)
	html := fetchRootHTML(t, server)
	iconURL := strings.TrimSuffix(logoURL, ".png") + "-192.png"
	for _, tag := range []string{`name="site-logo" content="` + logoURL, `rel="icon" href="` + iconURL, `rel="apple-touch-icon" href="` + iconURL} {
		if !strings.Contains(html, tag) {
			t.Errorf("head misses %q", tag)
		}
	}

	// Saving the text keeps the logo, whatever URL the client sends back.
	identity["logo_url"] = "https://evil.example/x.png"
	if _, out := env.call(server, http.MethodPut, "/api/v1/organizer", identity, super...); out["data"].(map[string]any)["logo_url"] != logoURL {
		t.Fatalf("text save changed the logo: %v", out)
	}
	assertSiteImageAudit(t, db, logoURL)

	assertSiteHero(t, env, super)
	assertSiteImageTools(t, env, logo, logoURL)
	if left := uploadedSiteFiles(t, &isolated); len(left) != 0 {
		t.Fatalf("removed images left files: %v", left)
	}
	if status, _ := env.call(server, http.MethodGet, siteimage.CurrentLogoURL, nil); status != http.StatusNotFound {
		t.Errorf("current logo without a logo: %d, want 404", status)
	}
	if got := fetchRootHTML(t, server); got != htmlWithoutLogo {
		t.Fatal("public HTML differs after the logo was removed")
	}
}

func assertSiteImageAccess(t *testing.T, env *apiKeyTestEnv, logo []byte, userToken string) {
	t.Helper()
	var superID uuid.UUID
	if err := env.db.QueryRowContext(t.Context(), `SELECT id FROM users WHERE role_id = $1`, permission.RoleSuperUserID).Scan(&superID); err != nil {
		t.Fatal(err)
	}
	editKey := insertMCPTestKey(t, env.db, "site-image-edit", []string{permission.StorefrontEdit}, nil, superID)
	for _, tc := range []struct {
		name    string
		headers []string
		want    int
	}{
		{"anonymous", nil, http.StatusUnauthorized},
		{"member", []string{"Authorization", "Bearer " + userToken}, http.StatusForbidden},
		{"edit-only key", []string{middlewares.HeaderAPIKey, editKey}, http.StatusForbidden},
	} {
		if status, out := uploadSiteImage(t, env.server, siteLogoPath, logo, tc.headers...); status != tc.want {
			t.Errorf("upload as %s: %d %v, want %d", tc.name, status, out, tc.want)
		}
		if status, out := env.call(env.server, http.MethodDelete, siteLogoPath, nil, tc.headers...); status != tc.want {
			t.Errorf("delete as %s: %d %v, want %d", tc.name, status, out, tc.want)
		}
	}
}

func assertSiteImageRejections(t *testing.T, server *fiber.App, headers []string) {
	t.Helper()
	for name, raw := range map[string][]byte{
		"svg":       []byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`),
		"fake png":  []byte("\x89PNG\r\n\x1a\n<script>alert(1)</script>"),
		"webp":      []byte("RIFF\x16\x00\x00\x00WEBPVP8X\x0a\x00\x00\x00\x00\x00\x00\x00\x3f\x00\x00\x27\x00\x00"),
		"text":      []byte("bukan gambar"),
		"empty":     {},
		"too large": append(testLogoPNG(t), make([]byte, 2*1024*1024)...),
	} {
		status, out := uploadSiteImage(t, server, siteLogoPath, raw, headers...)
		if message, _ := out["message"].(string); status != http.StatusBadRequest || !strings.Contains(strings.ToLower(message), "gambar") {
			t.Errorf("upload %s: %d %v, want 400 with an Indonesian message", name, status, out)
		}
	}
}

func assertSiteImageServed(t *testing.T, server *fiber.App, url string, want []byte) {
	t.Helper()
	resp, err := server.Test(httptest.NewRequest(http.MethodGet, url, nil), fiber.TestConfig{Timeout: 10 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK || !bytes.Equal(body, want) ||
		resp.Header.Get("Content-Type") != "image/png" || resp.Header.Get("X-Content-Type-Options") != "nosniff" ||
		resp.Header.Get("Cross-Origin-Resource-Policy") != "cross-origin" {
		t.Fatalf("GET %s: %d %v", url, resp.StatusCode, resp.Header)
	}
}

func assertSiteImageAudit(t *testing.T, db *sql.DB, logoURL string) {
	t.Helper()
	var uploads int
	if err := db.QueryRowContext(t.Context(), `
		SELECT count(*) FROM access_audit_logs
		WHERE action = 'organizer.update' AND before->>'logo_url' = '' AND after->>'logo_url' = $1`, logoURL).Scan(&uploads); err != nil {
		t.Fatal(err)
	}
	if uploads != 1 {
		t.Fatalf("logo upload audited %d times, want 1", uploads)
	}
}

// assertSiteImageTools drives both images through MCP with a publish-only key
// and leaves the site without images.
func assertSiteImageTools(t *testing.T, env *apiKeyTestEnv, logo []byte, oldLogoURL string) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go func() { _ = env.server.Listener(ln, fiber.ListenConfig{DisableStartupMessage: true}) }()
	t.Cleanup(func() { _ = env.server.Shutdown() })

	var superID uuid.UUID
	if err := env.db.QueryRowContext(t.Context(), `SELECT id FROM users WHERE role_id = $1`, permission.RoleSuperUserID).Scan(&superID); err != nil {
		t.Fatal(err)
	}
	key := insertMCPTestKey(t, env.db, "site-image-publish", []string{permission.StorefrontPublish}, nil, superID)
	agent := connectMCPClient(t, "http://"+ln.Addr().String()+"/mcp", key)
	encoded := base64.StdEncoding.EncodeToString(logo)

	replaced := callMCPToolOK(t, agent, "upload_site_image", map[string]any{"kind": "logo", "image_base64": encoded})
	if url := replaced["logo_url"]; url == nil || url == oldLogoURL {
		t.Fatalf("upload_site_image logo_url = %v", url)
	}
	if status, _ := env.call(env.server, http.MethodGet, oldLogoURL, nil); status != http.StatusNotFound {
		t.Errorf("replaced logo still served: %d", status)
	}
	withIcon := callMCPToolOK(t, agent, "upload_site_image", map[string]any{"kind": "icon", "image_base64": encoded})
	if current := callMCPToolOK(t, agent, "get_site_identity", map[string]any{}); current["icon_url"] != withIcon["icon_url"] || current["logo_url"] != replaced["logo_url"] {
		t.Fatalf("get_site_identity = %v", current)
	}
	svg := base64.StdEncoding.EncodeToString([]byte(`<svg xmlns="http://www.w3.org/2000/svg"/>`))
	res, err := agent.CallTool(t.Context(), &mcp.CallToolParams{Name: "upload_site_image", Arguments: map[string]any{"kind": "logo", "image_base64": svg}})
	if err != nil || !res.IsError || !strings.Contains(mcpText(res), "tidak didukung") {
		t.Fatalf("SVG over MCP: err=%v text=%q", err, mcpText(res))
	}
	for _, kind := range []string{"logo", "icon"} {
		if out := callMCPToolOK(t, agent, "delete_site_image", map[string]any{"kind": kind}); out[kind+"_url"] != nil {
			t.Fatalf("delete %s = %v", kind, out)
		}
	}
}

func testLogoPNG(t *testing.T) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewNRGBA(image.Rect(0, 0, 120, 60))); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func uploadSiteImage(t *testing.T, server *fiber.App, path string, raw []byte, headers ...string) (int, map[string]any) {
	t.Helper()
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	part, err := form.CreateFormFile("file", "../../logo.png")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write(raw); err != nil {
		t.Fatal(err)
	}
	if err := form.Close(); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, path, &body)
	req.Header.Set("Content-Type", form.FormDataContentType())
	req.Header.Set("X-Forwarded-For", "127.0.0.1")
	for i := 0; i+1 < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}
	resp, err := server.Test(req, fiber.TestConfig{Timeout: 10 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var out map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&out)
	return resp.StatusCode, out
}

func uploadedSiteFiles(t *testing.T, application *app.Application) []string {
	t.Helper()
	entries, err := os.ReadDir(application.Config.App.UploadDir + "/site")
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	return names
}
