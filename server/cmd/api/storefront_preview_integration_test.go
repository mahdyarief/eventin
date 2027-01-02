package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"golang.org/x/sys/unix"

	"eventin/internal/app"
	"eventin/internal/lib/permission"
	"eventin/internal/lib/storefront"
	"eventin/internal/models"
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

	mintToken := func(rev int, authToken string) (string, http.Header, map[string]any) {
		t.Helper()
		st, hdr, out, _ := callJSON(http.MethodPost, fmt.Sprintf("/api/v1/storefront/revisions/%d/preview", rev), authToken, nil)
		if st != http.StatusOK {
			t.Fatalf("mint preview rev %d: %d %v", rev, st, out)
		}
		linkData := out["data"].(map[string]any)
		prefix := strings.TrimRight(application.Config.TicketOrigin(), "/") + "/#preview="
		urlStr, _ := linkData["url"].(string)
		if !strings.HasPrefix(urlStr, prefix) {
			t.Fatalf("preview url = %q, want prefix %q", urlStr, prefix)
		}
		return strings.TrimPrefix(urlStr, prefix), hdr, linkData
	}

	assertPreview := func(name, tok string, wantRev int, wantState, wantCSS string, wantSEO map[string]any) string {
		t.Helper()
		st, hdr, out, raw := callJSON(http.MethodPost, "/api/v1/storefront/preview", "", map[string]any{"token": tok})
		if st != http.StatusOK {
			t.Fatalf("%s: got %d %v, want 200", name, st, out)
		}
		if gotCC := hdr.Get("Cache-Control"); gotCC != "no-store" {
			t.Fatalf("%s: Cache-Control = %q, want no-store", name, gotCC)
		}
		assertExactKeys(t, out, "data")
		data := out["data"].(map[string]any)
		assertExactKeys(t, data, "revision", "state", "css", "seo")
		want := map[string]any{
			"revision": float64(wantRev),
			"state":    wantState,
			"css":      wantCSS,
			"seo":      wantSEO,
		}
		if !reflect.DeepEqual(data, want) {
			t.Fatalf("%s: mismatch\ngot:  %#v\nwant: %#v", name, data, want)
		}
		return raw
	}

	assertRejected := func(name, rawBody string) {
		t.Helper()
		status, hdr, raw := doReq(http.MethodPost, "/api/v1/storefront/preview", rawBody)
		if status != http.StatusNotFound {
			t.Fatalf("%s: got %d (%s), want 404", name, status, string(raw))
		}
		if gotCC := hdr.Get("Cache-Control"); gotCC != "no-store" {
			t.Fatalf("%s: Cache-Control = %q, want no-store", name, gotCC)
		}
		var out map[string]any
		if err := json.Unmarshal(raw, &out); err != nil {
			t.Fatalf("%s: invalid JSON %q: %v", name, string(raw), err)
		}
		want := map[string]any{"message": storefront.ErrInvalidPreviewToken.Error()}
		if !reflect.DeepEqual(out, want) {
			t.Fatalf("%s: got %#v, want %#v", name, out, want)
		}
	}

	resetStorefrontTables(t, db)
	htmlBaseline := rawHTML("/")
	defaultCSS := storefront.CSS(storefront.Config{
		SchemaVersion: storefront.SchemaVersion,
		Theme:         storefront.Resolve(storefront.Default()),
	})

	// Capture application.Logger, default slog, and process stdout/stderr to prove tokens are never logged.
	var logBuf bytes.Buffer
	origLogger := application.Logger
	origDefaultLogger := slog.Default()
	origLogWriter, origLogFlags := log.Writer(), log.Flags()
	testLogger := slog.New(slog.NewTextHandler(&logBuf, nil))
	application.Logger = testLogger
	slog.SetDefault(testLogger)
	defer func() {
		application.Logger = origLogger
		slog.SetDefault(origDefaultLogger)
		// slog.SetDefault also rewired package log and does not undo that here.
		log.SetOutput(origLogWriter)
		log.SetFlags(origLogFlags)
	}()

	captureStd := captureProcessOutput(t)

	// Create draft rev 1.
	const (
		draftNote  = "Catatan internal rahasia draf"
		draftTitle = "Judul Draf Pratinjau"
		draftDesc  = "Deskripsi draf pratinjau rahasia"
	)
	blueCfg := storefront.Config{
		SchemaVersion: storefront.SchemaVersion,
		Theme:         map[string]string{"primary": "#1d5f8a", "primary_deep": "#123f5c", "accent": "#e8f2f9"},
		SEO:           storefront.SEO{Title: draftTitle, Description: draftDesc},
	}
	blueCSS := storefront.CSS(blueCfg)
	blueSEO := map[string]any{"title": draftTitle, "description": draftDesc}
	patchDraft := func(expected int, theme, seo map[string]any, note string) int {
		t.Helper()
		st, _, out, _ := callJSON(http.MethodPatch, "/api/v1/storefront/draft", superToken, map[string]any{
			"expected_revision": expected, "theme": theme, "seo": seo, "note": note,
		})
		if st != http.StatusOK {
			t.Fatalf("patch draft (expected %d): %d %v", expected, st, out)
		}
		return int(out["data"].(map[string]any)["revision"].(float64))
	}

	rev1 := patchDraft(0, map[string]any{"primary": "#1d5f8a", "primary_deep": "#123f5c", "accent": "#e8f2f9"}, blueSEO, draftNote)

	// 1. Auth and param checks on mint route (including int4 overflow).
	if st, _, _, _ := callJSON(http.MethodPost, fmt.Sprintf("/api/v1/storefront/revisions/%d/preview", rev1), "", nil); st != http.StatusUnauthorized {
		t.Fatalf("unauthenticated create preview: %d, want 401", st)
	}
	if st, _, _, _ := callJSON(http.MethodPost, fmt.Sprintf("/api/v1/storefront/revisions/%d/preview", rev1), userToken, nil); st != http.StatusForbidden {
		t.Fatalf("plain user create preview: %d, want 403", st)
	}
	if st, _, out, _ := callJSON(http.MethodPost, "/api/v1/storefront/revisions/999/preview", superToken, nil); st != http.StatusNotFound || !strings.Contains(fmt.Sprint(out["message"]), "999") {
		t.Fatalf("missing rev preview: %d %v, want 404", st, out)
	}
	for _, badNum := range []string{"abc", "-1", "2147483648"} {
		if st, _, _, _ := callJSON(http.MethodPost, "/api/v1/storefront/revisions/"+badNum+"/preview", superToken, nil); st != http.StatusBadRequest {
			t.Fatalf("invalid rev param %q: %d, want 400", badNum, st)
		}
	}

	// Editor role (storefront.edit only) can mint preview links.
	cleanupRole := grantStorefrontEditRole(t, application, db, userEmail)
	defer cleanupRole()

	beforeMint := time.Now().UTC()
	tok1, mintHdr, linkData := mintToken(rev1, userToken)
	afterMint := time.Now().UTC()
	if gotCC := mintHdr.Get("Cache-Control"); gotCC != "no-store" {
		t.Fatalf("create preview Cache-Control = %q, want no-store", gotCC)
	}
	assertExactKeys(t, linkData, "url", "expires_at")
	expiresAt, err := time.Parse(time.RFC3339Nano, linkData["expires_at"].(string))
	if err != nil {
		t.Fatalf("parse expires_at: %v", err)
	}
	if expiresAt.Before(beforeMint.Add(storefront.PreviewTokenTTL-time.Second)) || expiresAt.After(afterMint.Add(storefront.PreviewTokenTTL+time.Second)) {
		t.Fatalf("expires_at = %v out of expected TTL window", expiresAt)
	}

	// 2. Valid draft preview exposes only revision, state, css, seo (zero note/actor leak).
	rawPrev1 := assertPreview("draft rev1", tok1, rev1, models.StorefrontStateDraft, blueCSS, blueSEO)
	for _, forbidden := range []string{draftNote, "admin@example.com", userEmail, "created_by", "api_key", "note", "restored_from"} {
		if strings.Contains(rawPrev1, forbidden) {
			t.Fatalf("preview response leaked %q in %s", forbidden, rawPrev1)
		}
	}
	for _, path := range []string{"/", "/?preview=" + tok1} {
		if rawHTML(path) != htmlBaseline {
			t.Fatalf("draft leaked into %s", path)
		}
	}

	// 3. Token cannot authenticate any other route.
	for _, tc := range []struct {
		name, method, path string
		headers            []string
	}{
		{"storefront bearer", http.MethodGet, "/api/v1/storefront", []string{"Authorization", "Bearer " + tok1}},
		{"storefront draft bearer", http.MethodGet, "/api/v1/storefront?revision=draft", []string{"Authorization", "Bearer " + tok1}},
		{"storefront x-api-key", http.MethodGet, "/api/v1/storefront", []string{"X-API-Key", tok1}},
		{"storefront cookie", http.MethodGet, "/api/v1/storefront", []string{"Cookie", "authula.session_token=" + tok1}},
		{"publish bearer", http.MethodPost, "/api/v1/storefront/publish", []string{"Authorization", "Bearer " + tok1}},
		{"me bearer", http.MethodGet, "/api/v1/me", []string{"Authorization", "Bearer " + tok1}},
		{"mint bearer", http.MethodPost, fmt.Sprintf("/api/v1/storefront/revisions/%d/preview", rev1), []string{"Authorization", "Bearer " + tok1}},
	} {
		if st, _, raw := doReq(tc.method, tc.path, "", tc.headers...); st != http.StatusUnauthorized {
			t.Fatalf("%s: got %d (%s), want 401", tc.name, st, string(raw))
		}
	}

	// 4. API-reachable lifecycle: replaced, published, discarded, rolled back.
	// Replace rev1 draft with rev2 (crimson only; clear inherited keys from rev1).
	crimsonCfg := storefront.Config{
		SchemaVersion: storefront.SchemaVersion,
		Theme:         map[string]string{"primary": "#8a1d3c"},
	}
	rev2 := patchDraft(rev1, map[string]any{"primary": "#8a1d3c", "primary_deep": nil, "accent": nil}, map[string]any{"title": nil, "description": nil}, "Draf merah")
	tok2, _, _ := mintToken(rev2, userToken)
	assertPreview("rev1 replaced -> history", tok1, rev1, models.StorefrontStateHistory, blueCSS, blueSEO)
	assertPreview("rev2 active draft", tok2, rev2, models.StorefrontStateDraft, storefront.CSS(crimsonCfg), map[string]any{})

	// Publish rev2 -> tok2 becomes "live", tok1 stays "history".
	if st, _, out, _ := callJSON(http.MethodPost, "/api/v1/storefront/publish", superToken, map[string]any{"revision": rev2}); st != http.StatusOK {
		t.Fatalf("publish rev2: %d %v", st, out)
	}
	assertPreview("rev2 published -> live", tok2, rev2, models.StorefrontStateLive, storefront.CSS(crimsonCfg), map[string]any{})
	assertPreview("rev1 after publish -> history", tok1, rev1, models.StorefrontStateHistory, blueCSS, blueSEO)

	// Draft rev3 resets primary to default (null) -> server returns FULL default CSS so live #8a1d3c is overridden!
	rev3 := patchDraft(rev2, map[string]any{"primary": nil}, nil, "Kembali ke bawaan")
	tok3, _, _ := mintToken(rev3, userToken)
	assertPreview("default draft rev3 returns full CSS", tok3, rev3, models.StorefrontStateDraft, defaultCSS, map[string]any{})

	// Discard rev3 -> tok3 stays valid as "history" until TTL expires.
	if st, _, out, _ := callJSON(http.MethodDelete, "/api/v1/storefront/draft", superToken, map[string]any{"expected_revision": rev3}); st != http.StatusOK {
		t.Fatalf("discard rev3: %d %v", st, out)
	}
	assertPreview("rev3 discarded -> history", tok3, rev3, models.StorefrontStateHistory, defaultCSS, map[string]any{})

	// Draft rev4 discarded by rollback to rev1 (creates live rev5).
	rev4 := patchDraft(rev2, map[string]any{"primary": "#1d5f8a"}, nil, "Draf sebelum rollback")
	tok4, _, _ := mintToken(rev4, userToken)
	st, _, rbOut, _ := callJSON(http.MethodPost, "/api/v1/storefront/rollback", superToken, map[string]any{"revision": rev1, "expected_live_revision": rev2})
	if st != http.StatusOK {
		t.Fatalf("rollback to rev1: %d %v", st, rbOut)
	}
	rev5 := int(rbOut["data"].(map[string]any)["revision"].(float64))
	tok5, _, _ := mintToken(rev5, userToken)
	assertPreview("rev4 discarded by rollback -> history", tok4, rev4, models.StorefrontStateHistory, storefront.CSS(storefront.Config{SchemaVersion: 1, Theme: map[string]string{"primary": "#1d5f8a"}}), map[string]any{})
	assertPreview("rev5 rollback live", tok5, rev5, models.StorefrontStateLive, blueCSS, blueSEO)

	// 5. Invalid/tampered/expired/wrong-secret/missing/corrupt tokens return uniform 404.
	tampered := []byte(tok1)
	if tampered[len(tampered)-1] == 'A' {
		tampered[len(tampered)-1] = 'B'
	} else {
		tampered[len(tampered)-1] = 'A'
	}
	assertRejected("no body", "")
	assertRejected("empty json", "{}")
	assertRejected("malformed json", "{bad")
	assertRejected("empty token", `{"token":""}`)
	assertRejected("tampered token", fmt.Sprintf(`{"token":%q}`, string(tampered)))
	assertRejected("expired token", fmt.Sprintf(`{"token":%q}`, storefront.NewPreviewToken(application.Config.App.Secret, rev1, time.Now().UTC().Add(-time.Second))))
	assertRejected("wrong secret", fmt.Sprintf(`{"token":%q}`, storefront.NewPreviewToken("different-secret-value-for-test", rev1, time.Now().UTC().Add(storefront.PreviewTokenTTL))))
	assertRejected("missing revision", fmt.Sprintf(`{"token":%q}`, storefront.NewPreviewToken(application.Config.App.Secret, 999999, time.Now().UTC().Add(storefront.PreviewTokenTTL))))

	// Corrupt DB row with valid signed token returns uniform 404 (not 422).
	if _, err := db.Exec(`INSERT INTO storefront_revisions (number, schema_version, config, note) VALUES (900, 1, '{"schema_version":1,"theme":{"primary":"not-hex"},"seo":{}}'::jsonb, 'corrupt')`); err != nil {
		t.Fatal(err)
	}
	corruptTok := storefront.NewPreviewToken(application.Config.App.Secret, 900, time.Now().UTC().Add(storefront.PreviewTokenTTL))
	assertRejected("corrupt db revision", fmt.Sprintf(`{"token":%q}`, corruptTok))

	// Revision 0 returns full default CSS and "history" when live is rev5.
	tok0 := storefront.NewPreviewToken(application.Config.App.Secret, 0, time.Now().UTC().Add(storefront.PreviewTokenTTL))
	assertPreview("revision 0 history", tok0, 0, models.StorefrontStateHistory, defaultCSS, map[string]any{})

	// 6. Verify preview tokens never appeared in process stdout, stderr, or application logger.
	combinedLogs := captureStd() + "\n" + logBuf.String()
	for _, secretTok := range []string{tok1, tok2, tok3, tok4, tok5, corruptTok} {
		if strings.Contains(combinedLogs, secretTok) {
			t.Fatalf("preview token leaked into server logs or stdout/stderr")
		}
	}
}

func resetStorefrontTables(t *testing.T, db *sql.DB) {
	t.Helper()
	for _, q := range []string{
		`DELETE FROM access_audit_logs WHERE target_type = 'storefront'`,
		`UPDATE storefront_state SET live_number = NULL, draft_number = NULL`,
		`DELETE FROM storefront_revisions`,
	} {
		if _, err := db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
}

func grantStorefrontEditRole(t *testing.T, application *app.Application, db *sql.DB, userEmail string) func() {
	t.Helper()
	var userID uuid.UUID
	if err := db.QueryRow(`SELECT id FROM users WHERE email = $1`, userEmail).Scan(&userID); err != nil {
		t.Fatal(err)
	}
	roleID := uuid.New()
	if _, err := db.Exec(`INSERT INTO roles (id, key, name) VALUES ($1, $2, $3)`, roleID, "sf_preview_editor", "Storefront Preview Editor"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO role_permissions (role_id, permission_key) VALUES ($1, $2)`, roleID, permission.StorefrontEdit); err != nil {
		t.Fatal(err)
	}
	if err := application.Repositories.Access.SetRole(t.Context(), userID, roleID); err != nil {
		t.Fatal(err)
	}
	return func() {
		_ = application.Repositories.Access.SetRole(t.Context(), userID, permission.RoleMemberID)
		_, _ = db.Exec(`DELETE FROM roles WHERE id = $1`, roleID)
	}
}

// captureProcessOutput redirects OS file descriptors 1 and 2 as well as os.Stdout/os.Stderr
// so Go runtime builtin println/print writes are captured alongside fmt and slog output.
func captureProcessOutput(t *testing.T) func() string {
	t.Helper()
	origOut, origErr := os.Stdout, os.Stderr
	outFD, errFD := int(os.Stdout.Fd()), int(os.Stderr.Fd())
	savedOut, err := unix.Dup(outFD)
	if err != nil {
		t.Fatal(err)
	}
	savedErr, err := unix.Dup(errFD)
	if err != nil {
		_ = unix.Close(savedOut)
		t.Fatal(err)
	}
	r, w, err := os.Pipe()
	if err != nil {
		_ = unix.Close(savedOut)
		_ = unix.Close(savedErr)
		t.Fatal(err)
	}
	if err := unix.Dup2(int(w.Fd()), outFD); err != nil {
		_ = unix.Close(savedOut)
		_ = unix.Close(savedErr)
		_ = r.Close()
		_ = w.Close()
		t.Fatal(err)
	}
	if err := unix.Dup2(int(w.Fd()), errFD); err != nil {
		_ = unix.Dup2(savedOut, outFD)
		_ = unix.Close(savedOut)
		_ = unix.Close(savedErr)
		_ = r.Close()
		_ = w.Close()
		t.Fatal(err)
	}
	os.Stdout, os.Stderr = w, w
	done := make(chan string, 1)
	go func() {
		b, _ := io.ReadAll(r)
		done <- string(b)
	}()
	return func() string {
		os.Stdout, os.Stderr = origOut, origErr
		_ = unix.Dup2(savedOut, outFD)
		_ = unix.Dup2(savedErr, errFD)
		_ = unix.Close(savedOut)
		_ = unix.Close(savedErr)
		_ = w.Close()
		out := <-done
		_ = r.Close()
		return out
	}
}

func TestCaptureProcessOutputCatchesBuiltinPrintlnAndSlog(t *testing.T) {
	capture := captureProcessOutput(t)
	println("builtin-println-sentinel")
	slog.Info("default-slog-sentinel")
	got := capture()
	for _, want := range []string{"builtin-println-sentinel", "default-slog-sentinel"} {
		if !strings.Contains(got, want) {
			t.Fatalf("captured output missing %q: %q", want, got)
		}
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
