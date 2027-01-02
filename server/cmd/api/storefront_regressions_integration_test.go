package main

import (
	"database/sql"
	"fmt"
	"net/http"
	"testing"

	"github.com/google/uuid"

	"eventin/internal/lib/permission"
	"eventin/internal/middlewares"
)

func assertStorefrontPR73Regressions(t *testing.T, env *apiKeyTestEnv, db *sql.DB, superToken, apiKey string) {
	t.Helper()
	// 1. Session revision records created_by and NULL api_key_id.
	st, out := env.call(env.server, http.MethodPatch, "/api/v1/storefront/draft", map[string]any{
		"expected_revision": 4,
		"theme":             map[string]any{"primary": "#1d5f8a"},
		"note":              "Revisi sesi",
	}, "Authorization", "Bearer "+superToken)
	if st != http.StatusOK {
		t.Fatalf("session PATCH draft: %d %v", st, out)
	}
	var superID uuid.UUID
	if err := db.QueryRowContext(t.Context(), `SELECT id FROM users WHERE role_id = $1`, permission.RoleSuperUserID).Scan(&superID); err != nil {
		t.Fatal(err)
	}
	revNum := int(out["data"].(map[string]any)["revision"].(float64))
	assertRevisionActors(t, db, revNum, superID, false, "")
	_, _ = env.call(env.server, http.MethodDelete, "/api/v1/storefront/draft", map[string]any{"expected_revision": revNum}, "Authorization", "Bearer "+superToken)

	// 2. PATCH with non-string value reports ALL validation errors together and uses invalid_type (not invalid_hex).
	st, badOut := env.call(env.server, http.MethodPatch, "/api/v1/storefront/draft", map[string]any{
		"expected_revision": 4,
		"theme":             map[string]any{"primary": 123, "asing": 5, "accent": "#000000"},
	}, middlewares.HeaderAPIKey, apiKey)
	if st != http.StatusUnprocessableEntity {
		t.Fatalf("non-string PATCH: %d %v, want 422", st, badOut)
	}
	codesByPath := map[string]string{}
	for _, raw := range badOut["errors"].([]any) {
		m := raw.(map[string]any)
		codesByPath[m["path"].(string)] = m["code"].(string)
	}
	if codesByPath["theme.primary"] != "invalid_type" || codesByPath["theme.asing"] != "invalid_type" || codesByPath["theme.accent"] == "" {
		t.Fatalf("unexpected PATCH error codes: %v", badOut["errors"])
	}

	// 3. Revision number above 2147483647 returns 4xx, never 500.
	const overflow = 2147483648
	for _, tc := range []struct {
		method, path string
		body         any
	}{
		{http.MethodGet, fmt.Sprintf("/api/v1/storefront?revision=%d", overflow), nil},
		{http.MethodGet, fmt.Sprintf("/api/v1/storefront/revisions?before=%d", overflow), nil},
		{http.MethodPatch, "/api/v1/storefront/draft", map[string]any{"expected_revision": overflow, "theme": map[string]any{"primary": "#1d5f8a"}}},
		{http.MethodDelete, "/api/v1/storefront/draft", map[string]any{"expected_revision": overflow}},
		{http.MethodPost, "/api/v1/storefront/publish", map[string]any{"revision": overflow}},
		{http.MethodPost, "/api/v1/storefront/rollback", map[string]any{"revision": overflow, "expected_live_revision": 4}},
	} {
		st, resOut := env.call(env.server, tc.method, tc.path, tc.body, "Authorization", "Bearer "+superToken)
		if st < 400 || st >= 500 {
			t.Fatalf("%s %s with %d: got %d %v, want 4xx", tc.method, tc.path, overflow, st, resOut)
		}
	}

	// 4. Rollback re-validates old revision config and rejects invalid palette with 422.
	if _, err := db.ExecContext(t.Context(), `
		INSERT INTO storefront_revisions (number, schema_version, config, note)
		VALUES (90, 1, '{"schema_version":1,"theme":{"primary":"#ffffff"},"seo":{}}'::jsonb, 'Rusak')`); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = db.Exec(`DELETE FROM storefront_revisions WHERE number = 90`) })
	st, rbOut := env.call(env.server, http.MethodPost, "/api/v1/storefront/rollback", map[string]any{
		"revision": 90, "expected_live_revision": 4,
	}, "Authorization", "Bearer "+superToken)
	if st != http.StatusUnprocessableEntity {
		t.Fatalf("rollback to invalid rev 90: %d %v, want 422", st, rbOut)
	}
	var liveAfterFail sql.NullInt64
	if err := db.QueryRowContext(t.Context(), `SELECT live_number FROM storefront_state WHERE singleton = true`).Scan(&liveAfterFail); err != nil || !liveAfterFail.Valid || liveAfterFail.Int64 != 4 {
		t.Fatalf("rollback 422 mutated live_number: %v err=%v", liveAfterFail, err)
	}
}

func assertRevisionActors(t *testing.T, db *sql.DB, revNum int, wantUser uuid.UUID, wantKey bool, wantKeyName string) {
	t.Helper()
	var createdBy, apiKeyID uuid.NullUUID
	var apiKeyName sql.NullString
	err := db.QueryRowContext(t.Context(), `
		SELECT r.created_by, r.api_key_id, ak.name
		FROM storefront_revisions r
		LEFT JOIN api_keys ak ON ak.id = r.api_key_id
		WHERE r.number = $1`, revNum).Scan(&createdBy, &apiKeyID, &apiKeyName)
	if err != nil {
		t.Fatalf("query rev %d actors: %v", revNum, err)
	}
	if !createdBy.Valid || createdBy.UUID != wantUser {
		t.Fatalf("rev %d created_by = %v, want %s", revNum, createdBy, wantUser)
	}
	if apiKeyID.Valid != wantKey || apiKeyName.String != wantKeyName {
		t.Fatalf("rev %d api_key_id.Valid=%v name=%q, want valid=%v name=%q",
			revNum, apiKeyID.Valid, apiKeyName.String, wantKey, wantKeyName)
	}
}
