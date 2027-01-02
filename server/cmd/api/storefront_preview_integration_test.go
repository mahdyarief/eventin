package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"eventin/internal/app"
	"eventin/internal/lib/permission"
	"eventin/internal/lib/storefront"
)

func testStorefrontPreviewFlow(t *testing.T, application *app.Application, db *sql.DB, server *fiber.App, superToken, userToken, userEmail string) {
	t.Helper()

	doReq := func(method, path, bodyRaw string, headers ...string) (int, http.Header, []byte) {
		t.Helper()
		var r io.Reader
		if bodyRaw != "" {
			r = bytes.NewBufferString(bodyRaw)
		}
		req := httptest.NewRequest(method, path, r)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Forwarded-For", "127.0.0.1")
		for i := 0; i+1 < len(headers); i += 2 {
			req.Header.Set(headers[i], headers[i+1])
		}
		resp, err := server.Test(req, fiber.TestConfig{Timeout: 30 * time.Second})
		if err != nil {
			t.Fatalf("%s %s: %v", method, path, err)
		}
		defer resp.Body.Close()
		raw, err := io.ReadAll(resp.Body)
		if err != nil {
			t.Fatal(err)
		}
		return resp.StatusCode, resp.Header.Clone(), raw
	}

	callJSON := func(method, path, token string, body any) (int, http.Header, map[string]any, string) {
		t.Helper()
		var rawBody string
		if body != nil {
			b, err := json.Marshal(body)
			if err != nil {
				t.Fatal(err)
			}
			rawBody = string(b)
		}
		var headers []string
		if token != "" {
			headers = append(headers, "Authorization", "Bearer "+token)
		}
		status, hdr, raw := doReq(method, path, rawBody, headers...)
		var out map[string]any
		_ = json.Unmarshal(raw, &out)
		return status, hdr, out, string(raw)
	}

	rawHTML := func(path string) string {
		t.Helper()
		status, _, raw := doReq(http.MethodGet, path, "")
		if status != http.StatusOK {
			t.Fatalf("GET %s: status %d", path, status)
		}
		return string(raw)
	}

	// Reset storefront tables to a clean live baseline (revision 0).
	if _, err := db.Exec(`DELETE FROM access_audit_logs WHERE target_type = 'storefront'`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE storefront_state SET live_number = NULL, draft_number = NULL`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`DELETE FROM storefront_revisions`); err != nil {
		t.Fatal(err)
	}

	htmlBaseline := rawHTML("/")

	// Create draft revision 1 with distinctive theme, SEO, and private note.
	const (
		draftNote  = "Catatan internal rahasia draf"
		draftTitle = "Judul Draf Pratinjau"
		draftDesc  = "Deskripsi draf pratinjau rahasia"
	)
	draftTheme := map[string]any{
		"primary":      "#1d5f8a",
		"primary_deep": "#123f5c",
		"accent":       "#e8f2f9",
	}
	draftSEO := map[string]any{
		"title":       draftTitle,
		"description": draftDesc,
	}
	st, _, draftOut, _ := callJSON(http.MethodPatch, "/api/v1/storefront/draft", superToken, map[string]any{
		"expected_revision": 0,
		"theme":             draftTheme,
		"seo":               draftSEO,
		"note":              draftNote,
	})
	if st != http.StatusOK {
		t.Fatalf("create draft: %d %v", st, draftOut)
	}
	draftRev := int(draftOut["data"].(map[string]any)["revision"].(float64))
	wantCSS := storefront.CSS(storefront.Config{
		SchemaVersion: storefront.SchemaVersion,
		Theme:         map[string]string{"primary": "#1d5f8a", "primary_deep": "#123f5c", "accent": "#e8f2f9"},
		SEO:           storefront.SEO{Title: draftTitle, Description: draftDesc},
	})

	// 1. Auth and param checks on POST /storefront/revisions/:number/preview.
	if st, _, _, _ := callJSON(http.MethodPost, fmt.Sprintf("/api/v1/storefront/revisions/%d/preview", draftRev), "", nil); st != http.StatusUnauthorized {
		t.Fatalf("unauthenticated create preview: %d, want 401", st)
	}
	if st, _, _, _ := callJSON(http.MethodPost, fmt.Sprintf("/api/v1/storefront/revisions/%d/preview", draftRev), userToken, nil); st != http.StatusForbidden {
		t.Fatalf("plain user create preview: %d, want 403", st)
	}
	if st, _, out, _ := callJSON(http.MethodPost, "/api/v1/storefront/revisions/999/preview", superToken, nil); st != http.StatusNotFound || !strings.Contains(fmt.Sprint(out["message"]), "999") {
		t.Fatalf("missing rev preview: %d %v, want 404", st, out)
	}
	for _, badNum := range []string{"abc", "-1"} {
		if st, _, _, _ := callJSON(http.MethodPost, "/api/v1/storefront/revisions/"+badNum+"/preview", superToken, nil); st != http.StatusBadRequest {
			t.Fatalf("invalid rev param %q: %d, want 400", badNum, st)
		}
	}

	// Editor role (storefront.edit only) can mint preview links.
	roleSt, _, roleOut, _ := callJSON(http.MethodPost, "/api/v1/admin/roles", superToken, map[string]any{
		"key":         "sf_preview_editor",
		"name":        "Storefront Preview Editor",
		"permissions": []string{permission.StorefrontEdit},
	})
	if roleSt != http.StatusCreated {
		t.Fatalf("create sf_preview_editor role: %d %v", roleSt, roleOut)
	}
	editorRoleID := uuid.MustParse(roleOut["data"].(map[string]any)["id"].(string))
	var userID uuid.UUID
	if err := db.QueryRow(`SELECT id FROM users WHERE email = $1`, userEmail).Scan(&userID); err != nil {
		t.Fatal(err)
	}
	if err := application.Repositories.Access.SetRole(t.Context(), userID, editorRoleID); err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = application.Repositories.Access.SetRole(t.Context(), userID, permission.RoleMemberID)
		_, _ = db.Exec(`DELETE FROM roles WHERE id = $1`, editorRoleID)
	}()

	// 2. Mint preview link and verify exact envelope + URL format + TTL + no-store.
	beforeMint := time.Now().UTC()
	st, hdr, linkOut, _ := callJSON(http.MethodPost, fmt.Sprintf("/api/v1/storefront/revisions/%d/preview", draftRev), userToken, nil)
	afterMint := time.Now().UTC()
	if st != http.StatusOK {
		t.Fatalf("editor create preview: %d %v", st, linkOut)
	}
	if gotCC := hdr.Get("Cache-Control"); gotCC != "no-store" {
		t.Fatalf("create preview Cache-Control = %q, want %q", gotCC, "no-store")
	}
	linkData := linkOut["data"].(map[string]any)
	assertExactKeys(t, linkData, "url", "expires_at")
	previewURL, _ := linkData["url"].(string)
	wantPrefix := strings.TrimRight(application.Config.TicketOrigin(), "/") + "/#preview="
	if !strings.HasPrefix(previewURL, wantPrefix) {
		t.Fatalf("preview url = %q, want prefix %q", previewURL, wantPrefix)
	}
	previewToken := strings.TrimPrefix(previewURL, wantPrefix)
	if previewToken == "" {
		t.Fatal("preview token in URL is empty")
	}
	expiresAt, err := time.Parse(time.RFC3339Nano, linkData["expires_at"].(string))
	if err != nil {
		t.Fatalf("parse expires_at: %v", err)
	}
	minExp := beforeMint.Add(storefront.PreviewTokenTTL - time.Second)
	maxExp := afterMint.Add(storefront.PreviewTokenTTL + time.Second)
	if expiresAt.Before(minExp) || expiresAt.After(maxExp) {
		t.Fatalf("expires_at = %v, want between %v and %v", expiresAt, minExp, maxExp)
	}

	// 3. Resolve valid token publicly without auth; verify full payload and zero metadata leak.
	st, hdr, prevOut, prevRaw := callJSON(http.MethodPost, "/api/v1/storefront/preview", "", map[string]any{"token": previewToken})
	if st != http.StatusOK {
		t.Fatalf("resolve valid preview: %d %v", st, prevOut)
	}
	if gotCC := hdr.Get("Cache-Control"); gotCC != "no-store" {
		t.Fatalf("preview Cache-Control = %q, want %q", gotCC, "no-store")
	}
	assertExactKeys(t, prevOut, "data")
	prevData := prevOut["data"].(map[string]any)
	assertExactKeys(t, prevData, "revision", "css", "seo")
	wantData := map[string]any{
		"revision": float64(draftRev),
		"css":      wantCSS,
		"seo": map[string]any{
			"title":       draftTitle,
			"description": draftDesc,
		},
	}
	if !reflect.DeepEqual(prevData, wantData) {
		t.Fatalf("preview data mismatch:\ngot:  %#v\nwant: %#v", prevData, wantData)
	}
	for _, forbidden := range []string{draftNote, "admin@example.com", userEmail, "created_by", "api_key", "note", "restored_from"} {
		if strings.Contains(prevRaw, forbidden) {
			t.Fatalf("preview response leaked %q in %s", forbidden, prevRaw)
		}
	}

	// 4. Draft never leaks onto public HTML with or without ?preview=.
	for _, path := range []string{"/", "/?preview=" + previewToken} {
		gotHTML := rawHTML(path)
		if gotHTML != htmlBaseline {
			t.Fatalf("draft leaked into %s", path)
		}
		if strings.Contains(gotHTML, draftTitle) || strings.Contains(gotHTML, "#1d5f8a") {
			t.Fatalf("draft content found in public HTML for %s", path)
		}
	}

	// 5. Preview token cannot authenticate any other route.
	authChecks := []struct {
		name    string
		method  string
		path    string
		headers []string
	}{
		{"storefront bearer", http.MethodGet, "/api/v1/storefront", []string{"Authorization", "Bearer " + previewToken}},
		{"storefront draft bearer", http.MethodGet, "/api/v1/storefront?revision=draft", []string{"Authorization", "Bearer " + previewToken}},
		{"storefront x-api-key", http.MethodGet, "/api/v1/storefront", []string{"X-API-Key", previewToken}},
		{"storefront cookie", http.MethodGet, "/api/v1/storefront", []string{"Cookie", "authula.session_token=" + previewToken}},
		{"publish bearer", http.MethodPost, "/api/v1/storefront/publish", []string{"Authorization", "Bearer " + previewToken}},
		{"me bearer", http.MethodGet, "/api/v1/me", []string{"Authorization", "Bearer " + previewToken}},
		{"mint bearer", http.MethodPost, fmt.Sprintf("/api/v1/storefront/revisions/%d/preview", draftRev), []string{"Authorization", "Bearer " + previewToken}},
	}
	for _, tc := range authChecks {
		status, _, raw := doReq(tc.method, tc.path, "", tc.headers...)
		if status != http.StatusUnauthorized {
			t.Fatalf("%s: got %d (%s), want 401", tc.name, status, string(raw))
		}
	}

	// 6. All invalid preview tokens return exact 404 message with Cache-Control: no-store.
	assertRejected := func(name, rawBody string) {
		t.Helper()
		status, hdr, raw := doReq(http.MethodPost, "/api/v1/storefront/preview", rawBody)
		if status != http.StatusNotFound {
			t.Fatalf("%s: got %d (%s), want 404", name, status, string(raw))
		}
		if gotCC := hdr.Get("Cache-Control"); gotCC != "no-store" {
			t.Fatalf("%s: Cache-Control = %q, want %q", name, gotCC, "no-store")
		}
		var out map[string]any
		if err := json.Unmarshal(raw, &out); err != nil {
			t.Fatalf("%s: invalid JSON %q: %v", name, string(raw), err)
		}
		want := map[string]any{"message": storefront.ErrInvalidPreviewToken.Error()}
		if !reflect.DeepEqual(out, want) {
			t.Fatalf("%s: got %#v, want %#v", name, out, want)
		}
		if strings.Contains(string(raw), draftTitle) || strings.Contains(string(raw), "#1d5f8a") {
			t.Fatalf("%s: draft leaked on rejected preview response %s", name, string(raw))
		}
	}

	tampered := []byte(previewToken)
	if tampered[len(tampered)-1] == 'A' {
		tampered[len(tampered)-1] = 'B'
	} else {
		tampered[len(tampered)-1] = 'A'
	}
	expiredTok := storefront.NewPreviewToken(application.Config.App.Secret, draftRev, time.Now().UTC().Add(-time.Second))
	wrongSecretTok := storefront.NewPreviewToken("different-secret-value-for-test", draftRev, time.Now().UTC().Add(storefront.PreviewTokenTTL))
	missingRevTok := storefront.NewPreviewToken(application.Config.App.Secret, 999999, time.Now().UTC().Add(storefront.PreviewTokenTTL))

	assertRejected("no body", "")
	assertRejected("empty json", "{}")
	assertRejected("malformed json", "{bad")
	assertRejected("empty token", `{"token":""}`)
	assertRejected("tampered token", fmt.Sprintf(`{"token":%q}`, string(tampered)))
	assertRejected("expired token", fmt.Sprintf(`{"token":%q}`, expiredTok))
	assertRejected("wrong secret", fmt.Sprintf(`{"token":%q}`, wrongSecretTok))
	assertRejected("missing revision", fmt.Sprintf(`{"token":%q}`, missingRevTok))

	// 7. Deleted revision invalidates an otherwise valid signed preview token.
	if _, err := db.Exec(`UPDATE storefront_state SET draft_number = NULL`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`DELETE FROM storefront_revisions WHERE number = $1`, draftRev); err != nil {
		t.Fatal(err)
	}
	assertRejected("deleted revision", fmt.Sprintf(`{"token":%q}`, previewToken))

	// 8. Empty revision 0 returns empty css and empty seo object.
	st, hdr, zeroOut, _ := callJSON(http.MethodPost, "/api/v1/storefront/preview", "", map[string]any{
		"token": storefront.NewPreviewToken(application.Config.App.Secret, 0, time.Now().UTC().Add(storefront.PreviewTokenTTL)),
	})
	if st != http.StatusOK || hdr.Get("Cache-Control") != "no-store" {
		t.Fatalf("revision 0 preview: status=%d cache-control=%q body=%v", st, hdr.Get("Cache-Control"), zeroOut)
	}
	wantZero := map[string]any{"revision": float64(0), "css": "", "seo": map[string]any{}}
	if !reflect.DeepEqual(zeroOut["data"], wantZero) {
		t.Fatalf("revision 0 preview mismatch: got %#v, want %#v", zeroOut["data"], wantZero)
	}
}

func assertExactKeys(t *testing.T, m map[string]any, want ...string) {
	t.Helper()
	if len(m) != len(want) {
		t.Fatalf("object keys = %v, want exactly %v", m, want)
	}
	for _, k := range want {
		if _, ok := m[k]; !ok {
			t.Fatalf("missing required key %q in %v", k, m)
		}
	}
}
