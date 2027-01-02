package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"eventin/internal/app"
	"eventin/internal/lib/permission"
	"eventin/internal/lib/storefront"
)

func testStorefrontFlow(t *testing.T, application *app.Application, db *sql.DB, server *fiber.App, superToken, userToken, userEmail string) {
	t.Helper()

	call := func(method, path, token string, body any) (int, map[string]any) {
		t.Helper()
		var r io.Reader
		if body != nil {
			raw, err := json.Marshal(body)
			if err != nil {
				t.Fatal(err)
			}
			r = bytes.NewReader(raw)
		}
		req := httptest.NewRequest(method, path, r)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Forwarded-For", "127.0.0.1")
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		resp, err := server.Test(req, fiber.TestConfig{Timeout: 30 * time.Second})
		if err != nil {
			t.Fatalf("%s %s: %v", method, path, err)
		}
		defer resp.Body.Close()
		var out map[string]any
		_ = json.NewDecoder(resp.Body).Decode(&out)
		return resp.StatusCode, out
	}

	rawHTML := func() string {
		t.Helper()
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		resp, err := server.Test(req, fiber.TestConfig{Timeout: 10 * time.Second})
		if err != nil {
			t.Fatalf("GET /: %v", err)
		}
		defer resp.Body.Close()
		b, err := io.ReadAll(resp.Body)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}

	// Ensure clean storefront state for repeatable sub-checks.
	if _, err := db.Exec(`DELETE FROM access_audit_logs WHERE target_type = 'storefront'`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE storefront_state SET live_number = NULL, draft_number = NULL`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`DELETE FROM storefront_revisions`); err != nil {
		t.Fatal(err)
	}

	revUUID := func(num int) uuid.UUID {
		t.Helper()
		var id uuid.UUID
		if err := db.QueryRow(`SELECT id FROM storefront_revisions WHERE number = $1`, num).Scan(&id); err != nil {
			t.Fatalf("lookup rev %d uuid: %v", num, err)
		}
		return id
	}

	assertAudit := func(wantAction string, wantTarget uuid.UUID, wantCount int) {
		t.Helper()
		var count int
		if err := db.QueryRow(`SELECT count(*) FROM access_audit_logs WHERE target_type = 'storefront' AND action = $1 AND target_id = $2`,
			wantAction, wantTarget).Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count != wantCount {
			t.Fatalf("audit %s for %s: got %d, want %d", wantAction, wantTarget, count, wantCount)
		}
	}

	mustView := func(status int, out map[string]any) map[string]any {
		t.Helper()
		if status != http.StatusOK {
			t.Fatalf("expected 200 OK, got status %d, body %v", status, out)
		}
		return out["data"].(map[string]any)
	}

	// 1. Auth gates: 401 unauthenticated, 403 plain member.
	if st, _ := call(http.MethodGet, "/api/v1/storefront", "", nil); st != http.StatusUnauthorized {
		t.Fatalf("unauthenticated GET: %d, want 401", st)
	}
	if st, _ := call(http.MethodGet, "/api/v1/storefront", userToken, nil); st != http.StatusForbidden {
		t.Fatalf("plain user GET: %d, want 403", st)
	}
	if st, _ := call(http.MethodPost, "/api/v1/storefront/publish", userToken, map[string]any{"revision": 1}); st != http.StatusForbidden {
		t.Fatalf("plain user publish: %d, want 403", st)
	}

	// 2. Fresh install: revision 0 with complete default resolved palette.
	htmlBefore := rawHTML()
	view := mustView(call(http.MethodGet, "/api/v1/storefront", superToken, nil))
	if int(view["revision"].(float64)) != 0 || int(view["live_revision"].(float64)) != 0 ||
		int(view["head_revision"].(float64)) != 0 || view["draft_revision"] != nil {
		t.Fatalf("fresh view pointers unexpected: %v", view)
	}
	defaults := storefront.Resolve(storefront.Default())
	resolved := view["resolved_theme"].(map[string]any)
	if len(resolved) != len(defaults) {
		t.Fatalf("resolved_theme len %d, want %d", len(resolved), len(defaults))
	}
	if st, out := call(http.MethodGet, "/api/v1/storefront?revision=draft", superToken, nil); st != http.StatusNotFound {
		t.Fatalf("missing draft: %d %v, want 404", st, out)
	}
	if st, out := call(http.MethodGet, "/api/v1/storefront?revision=999", superToken, nil); st != http.StatusNotFound ||
		!strings.Contains(fmt.Sprint(out["message"]), "999") {
		t.Fatalf("missing revision 999: %d %v, want 404", st, out)
	}

	// 3. Invalid palette returns 422 with all issues and inserts no row.
	st, badOut := call(http.MethodPatch, "/api/v1/storefront/draft", superToken, map[string]any{
		"expected_revision": 0,
		"theme": map[string]any{
			"primary": "#ffffff",
			"accent":  "#000000",
			"bogus":   "#123456",
		},
	})
	if st != http.StatusUnprocessableEntity {
		t.Fatalf("invalid palette: %d %v, want 422", st, badOut)
	}
	errs, ok := badOut["errors"].([]any)
	if !ok || len(errs) < 3 {
		t.Fatalf("expected >= 3 validation issues, got %v", badOut["errors"])
	}
	hasBogus := false
	for _, e := range errs {
		m := e.(map[string]any)
		if m["path"] == "theme.bogus" && m["code"] == storefront.CodeUnknownField {
			hasBogus = true
		}
	}
	if !hasBogus {
		t.Fatalf("expected theme.bogus unknown_field issue in %v", errs)
	}
	var revCount int
	if err := db.QueryRow(`SELECT count(*) FROM storefront_revisions`).Scan(&revCount); err != nil || revCount != 0 {
		t.Fatalf("invalid palette inserted rows: count=%d err=%v", revCount, err)
	}

	// 4. Patch -> verify draft isolated -> publish -> verify head updated -> rollback to rev 1 (discards draft).
	blue := map[string]any{"primary": "#1d5f8a", "primary_deep": "#123f5c", "accent": "#e8f2f9"}
	blueSEO := map[string]any{"title": "Kajian Biru", "description": "Deskripsi kajian biru"}
	v1 := mustView(call(http.MethodPatch, "/api/v1/storefront/draft", superToken, map[string]any{
		"expected_revision": 0,
		"theme":             blue,
		"seo":               blueSEO,
		"note":              "Palet biru",
	}))
	if int(v1["revision"].(float64)) != 1 || int(v1["draft_revision"].(float64)) != 1 || int(v1["live_revision"].(float64)) != 0 {
		t.Fatalf("after patch 1: %v", v1)
	}
	assertAudit("storefront.update", revUUID(1), 1)
	if got := rawHTML(); got != htmlBefore {
		t.Fatalf("unpublished draft 1 leaked to public /")
	}

	pub1 := mustView(call(http.MethodPost, "/api/v1/storefront/publish", superToken, map[string]any{"revision": 1}))
	if int(pub1["live_revision"].(float64)) != 1 || pub1["draft_revision"] != nil {
		t.Fatalf("after publish 1: %v", pub1)
	}
	assertAudit("storefront.publish", revUUID(1), 1)

	htmlPub1 := rawHTML()
	blueCSS := storefront.CSS(storefront.Config{
		SchemaVersion: storefront.SchemaVersion,
		Theme:         map[string]string{"primary": "#1d5f8a", "primary_deep": "#123f5c", "accent": "#e8f2f9"},
		SEO:           storefront.SEO{Title: "Kajian Biru", Description: "Deskripsi kajian biru"},
	})
	assertPublishedHead(t, htmlBefore, htmlPub1, blueCSS, "Kajian Biru", "Deskripsi kajian biru")

	// Publishing again or non-draft revision returns 409.
	if st, out := call(http.MethodPost, "/api/v1/storefront/publish", superToken, map[string]any{"revision": 1}); st != http.StatusConflict {
		t.Fatalf("publish twice: %d %v, want 409", st, out)
	}

	// Second draft (rev 2); draft must not change public / and publishing rev 1 returns 409.
	v2 := mustView(call(http.MethodPatch, "/api/v1/storefront/draft", superToken, map[string]any{
		"expected_revision": 1,
		"theme":             map[string]any{"primary": "#265c4b", "primary_deep": "#14382d"},
		"seo":               map[string]any{"title": "Draf Hijau"},
		"note":              "Draf hijau",
	}))
	if int(v2["revision"].(float64)) != 2 {
		t.Fatalf("expected rev 2, got %v", v2["revision"])
	}
	if got := rawHTML(); got != htmlPub1 {
		t.Fatalf("unpublished draft 2 leaked to public /")
	}
	if st, out := call(http.MethodPost, "/api/v1/storefront/publish", superToken, map[string]any{"revision": 1}); st != http.StatusConflict {
		t.Fatalf("publish non-draft: %d %v, want 409", st, out)
	}

	// Stale expected_live_revision on rollback returns 409.
	if st, out := call(http.MethodPost, "/api/v1/storefront/rollback", superToken, map[string]any{
		"revision":               1,
		"expected_live_revision": 0,
	}); st != http.StatusConflict {
		t.Fatalf("rollback stale live: %d %v, want 409", st, out)
	}

	// Rollback missing revision returns 404.
	if st, out := call(http.MethodPost, "/api/v1/storefront/rollback", superToken, map[string]any{
		"revision":               999,
		"expected_live_revision": 1,
	}); st != http.StatusNotFound {
		t.Fatalf("rollback missing rev: %d %v, want 404", st, out)
	}

	// Rollback to rev 1 copies rev 1 into rev 3, goes live and discards draft 2.
	rb1 := mustView(call(http.MethodPost, "/api/v1/storefront/rollback", superToken, map[string]any{
		"revision":               1,
		"expected_live_revision": 1,
	}))
	if int(rb1["revision"].(float64)) != 3 || int(rb1["live_revision"].(float64)) != 3 || rb1["draft_revision"] != nil {
		t.Fatalf("after rollback to 1: %v", rb1)
	}
	rbTheme := rb1["config"].(map[string]any)["theme"].(map[string]any)
	if rbTheme["primary"] != "#1d5f8a" || rbTheme["primary_deep"] != "#123f5c" {
		t.Fatalf("rollback theme mismatch: %v", rbTheme)
	}
	assertAudit("storefront.rollback", revUUID(3), 1)
	if got := rawHTML(); got != htmlPub1 {
		t.Fatalf("public / after rollback to rev 1 does not match published rev 1")
	}

	// 5. Rollback to 0 records rev 4 with empty theme and null restored_from.
	rb0 := mustView(call(http.MethodPost, "/api/v1/storefront/rollback", superToken, map[string]any{
		"revision":               0,
		"expected_live_revision": 3,
	}))
	if int(rb0["revision"].(float64)) != 4 || int(rb0["live_revision"].(float64)) != 4 {
		t.Fatalf("after rollback to 0: %v", rb0)
	}
	if len(rb0["config"].(map[string]any)["theme"].(map[string]any)) != 0 {
		t.Fatalf("expected empty theme on rollback to 0, got %v", rb0["config"])
	}
	var restoredFrom sql.NullInt64
	if err := db.QueryRow(`SELECT restored_from FROM storefront_revisions WHERE number = 4`).Scan(&restoredFrom); err != nil || restoredFrom.Valid {
		t.Fatalf("expected NULL restored_from for rollback to 0, got %v err=%v", restoredFrom, err)
	}
	assertAudit("storefront.rollback", revUUID(4), 1)
	if got := rawHTML(); got != htmlBefore {
		t.Fatalf("public / after rollback to 0 does not match default HTML")
	}

	// 6. Concurrent PATCH with same expected_revision: one 200, one 409.
	var wg sync.WaitGroup
	statuses := make([]int, 2)
	for i := range 2 {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			color := "#1d5f8a"
			if idx == 1 {
				color = "#265c4b"
			}
			statuses[idx], _ = call(http.MethodPatch, "/api/v1/storefront/draft", superToken, map[string]any{
				"expected_revision": 4,
				"theme":             map[string]any{"primary": color},
			})
		}(i)
	}
	wg.Wait()
	okCount, conflictCount := 0, 0
	for _, s := range statuses {
		if s == http.StatusOK {
			okCount++
		}
		if s == http.StatusConflict {
			conflictCount++
		}
	}
	if okCount != 1 || conflictCount != 1 {
		t.Fatalf("concurrent PATCH statuses = %v, want one 200 and one 409", statuses)
	}

	// Discard rev 5 draft and verify audit uses discarded revision UUID.
	disc := mustView(call(http.MethodDelete, "/api/v1/storefront/draft", superToken, map[string]any{"expected_revision": 5}))
	if int(disc["revision"].(float64)) != 4 || disc["draft_revision"] != nil {
		t.Fatalf("after discard: %v", disc)
	}
	assertAudit("storefront.discard", revUUID(5), 1)

	// 7. Export & Import: import creates draft (rev 6) without changing live (rev 4).
	expStatus, expOut := call(http.MethodGet, "/api/v1/storefront/export?revision=1", superToken, nil)
	if expStatus != http.StatusOK {
		t.Fatalf("export: %d %v", expStatus, expOut)
	}
	imp := mustView(call(http.MethodPost, "/api/v1/storefront/import", superToken, map[string]any{
		"expected_revision": 4,
		"document":          expOut["data"],
	}))
	if int(imp["revision"].(float64)) != 6 || int(imp["draft_revision"].(float64)) != 6 || int(imp["live_revision"].(float64)) != 4 {
		t.Fatalf("after import: %v", imp)
	}
	assertAudit("storefront.import", revUUID(6), 1)

	// Oversized import (> 16 KB) rejected with 422.
	hugeDoc := map[string]any{
		"format":         storefront.DocumentFormat,
		"schema_version": 1,
		"app_version":    strings.Repeat("x", storefront.MaxConfigBytes+100),
		"exported_at":    time.Now().UTC().Format(time.RFC3339),
		"config":         storefront.Default(),
	}
	if st, out := call(http.MethodPost, "/api/v1/storefront/import", superToken, map[string]any{
		"expected_revision": 6,
		"document":          hugeDoc,
	}); st != http.StatusUnprocessableEntity {
		t.Fatalf("oversized import: %d %v, want 422", st, out)
	}

	// 8. User with storefront.edit only can edit drafts but cannot publish or rollback.
	roleSt, roleOut := call(http.MethodPost, "/api/v1/admin/roles", superToken, map[string]any{
		"key":         "sf_editor_test",
		"name":        "Storefront Editor Test",
		"permissions": []string{permission.StorefrontEdit},
	})
	if roleSt != http.StatusCreated {
		t.Fatalf("create sf_editor_test role: %d %v", roleSt, roleOut)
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

	if st, _ := call(http.MethodGet, "/api/v1/storefront", userToken, nil); st != http.StatusOK {
		t.Fatalf("editor GET: %d, want 200", st)
	}
	if st, _ := call(http.MethodPost, "/api/v1/storefront/publish", userToken, map[string]any{"revision": 6}); st != http.StatusForbidden {
		t.Fatalf("editor publish: %d, want 403", st)
	}
	if st, _ := call(http.MethodPost, "/api/v1/storefront/rollback", userToken, map[string]any{"revision": 0, "expected_live_revision": 4}); st != http.StatusForbidden {
		t.Fatalf("editor rollback: %d, want 403", st)
	}

	// 9. Audit failure rolls back the storefront change atomically.
	if _, err := db.Exec(`
		CREATE OR REPLACE FUNCTION fail_storefront_audit() RETURNS trigger AS $$
		BEGIN
			IF NEW.target_type = 'storefront' THEN
				RAISE EXCEPTION 'forced audit failure';
			END IF;
			RETURN NEW;
		END;
		$$ LANGUAGE plpgsql;
		CREATE TRIGGER trg_fail_storefront_audit BEFORE INSERT ON access_audit_logs
		FOR EACH ROW EXECUTE FUNCTION fail_storefront_audit();`); err != nil {
		t.Fatal(err)
	}
	defer func() {
		_, _ = db.Exec(`DROP TRIGGER IF EXISTS trg_fail_storefront_audit ON access_audit_logs; DROP FUNCTION IF EXISTS fail_storefront_audit();`)
	}()

	if st, _ := call(http.MethodPatch, "/api/v1/storefront/draft", superToken, map[string]any{
		"expected_revision": 6,
		"theme":             map[string]any{"primary": "#1d5f8a"},
	}); st != http.StatusInternalServerError {
		t.Fatalf("audit failure PATCH: %d, want 500", st)
	}
	var countAfterFail int
	if err := db.QueryRow(`SELECT count(*) FROM storefront_revisions`).Scan(&countAfterFail); err != nil || countAfterFail != 6 {
		t.Fatalf("audit failure did not roll back: count=%d err=%v", countAfterFail, err)
	}
	if _, err := db.Exec(`DROP TRIGGER IF EXISTS trg_fail_storefront_audit ON access_audit_logs; DROP FUNCTION IF EXISTS fail_storefront_audit();`); err != nil {
		t.Fatal(err)
	}

	// 10. History pagination: 25 total rows, limit=10 -> 3 pages (10, 10, 5), no duplicates.
	for n := 7; n <= 25; n++ {
		if _, err := db.Exec(`INSERT INTO storefront_revisions (number, schema_version, config, note) VALUES ($1, 1, '{"schema_version":1,"theme":{},"seo":{}}'::jsonb, $2)`,
			n, fmt.Sprintf("Rev %d", n)); err != nil {
			t.Fatal(err)
		}
	}
	seen := map[int]bool{}
	var beforeParam string
	pageSizes := []int{}
	for page := range 3 {
		url := "/api/v1/storefront/revisions?limit=10"
		if beforeParam != "" {
			url += "&before=" + beforeParam
		}
		st, out := call(http.MethodGet, url, superToken, nil)
		if st != http.StatusOK {
			t.Fatalf("history page %d: %d %v", page, st, out)
		}
		items := out["data"].([]any)
		pageSizes = append(pageSizes, len(items))
		for _, raw := range items {
			num := int(raw.(map[string]any)["number"].(float64))
			if seen[num] {
				t.Fatalf("duplicate revision %d on page %d", num, page)
			}
			seen[num] = true
		}
		meta := out["metadata"].(map[string]any)
		if page < 2 {
			nb, ok := meta["next_before"].(float64)
			if !ok {
				t.Fatalf("page %d missing next_before: %v", page, meta)
			}
			beforeParam = fmt.Sprintf("%d", int(nb))
			continue
		}
		if meta["next_before"] != nil {
			t.Fatalf("last page next_before = %v, want nil", meta["next_before"])
		}
	}
	if len(seen) != 25 || pageSizes[0] != 10 || pageSizes[1] != 10 || pageSizes[2] != 5 {
		t.Fatalf("history pagination unexpected: sizes=%v unique=%d", pageSizes, len(seen))
	}
}

func assertPublishedHead(t *testing.T, before, after, wantCSS, wantTitle, wantDesc string) {
	t.Helper()
	styleTag := "<style>" + wantCSS + "</style>"
	if !strings.Contains(after, styleTag) {
		t.Fatalf("published / missing expected storefront style tag")
	}
	defaultTitle := mustExtractBetween(t, before, "<title>", "</title>")
	defaultDesc := mustExtractBetween(t, before, `<meta name="description" content="`, `">`)

	normalized := strings.Replace(after, styleTag, "", 1)
	normalized = strings.Replace(normalized, "<title>"+wantTitle+"</title>", "<title>"+defaultTitle+"</title>", 1)
	normalized = strings.Replace(normalized, `<meta name="description" content="`+wantDesc+`">`, `<meta name="description" content="`+defaultDesc+`">`, 1)
	normalized = strings.Replace(normalized, `<meta property="og:title" content="`+wantTitle+`">`, `<meta property="og:title" content="`+defaultTitle+`">`, 1)
	normalized = strings.Replace(normalized, `<meta property="og:description" content="`+wantDesc+`">`, `<meta property="og:description" content="`+defaultDesc+`">`, 1)
	normalized = strings.Replace(normalized, `<meta property="og:image:alt" content="`+wantTitle+`">`, `<meta property="og:image:alt" content="`+defaultTitle+`">`, 1)
	if normalized != before {
		t.Fatalf("public / changed outside published storefront style/SEO tags")
	}
}

func mustExtractBetween(t *testing.T, s, open, close string) string {
	t.Helper()
	_, rest, ok := strings.Cut(s, open)
	if !ok {
		t.Fatalf("missing %q in HTML head", open)
	}
	val, _, ok := strings.Cut(rest, close)
	if !ok {
		t.Fatalf("missing closing %q in HTML head", close)
	}
	return val
}
