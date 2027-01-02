package main

import (
	"database/sql"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"eventin/internal/app"
	"eventin/internal/lib/permission"
	"eventin/internal/lib/storefront"
	"eventin/internal/middlewares"
)

func testAgentStorefrontFlow(t *testing.T, application *app.Application, db *sql.DB, superToken, userToken, userEmail string) {
	t.Helper()

	server, err := newServer(application)
	if err != nil {
		t.Fatal(err)
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go func() { _ = server.Listener(ln, fiber.ListenConfig{DisableStartupMessage: true}) }()
	t.Cleanup(func() {
		_ = server.Shutdown()
		_ = ln.Close()
	})
	endpoint := "http://" + ln.Addr().String() + "/mcp"

	env := &apiKeyTestEnv{t: t, application: application, db: db, server: server, superToken: superToken}
	var superID uuid.UUID
	if err := db.QueryRowContext(t.Context(), `SELECT id FROM users WHERE role_id = $1`, permission.RoleSuperUserID).Scan(&superID); err != nil {
		t.Fatal(err)
	}

	resetStorefrontTables(t, db)
	if _, err := db.ExecContext(t.Context(), `DELETE FROM access_audit_logs WHERE target_type = 'organizer'`); err != nil {
		t.Fatal(err)
	}
	htmlDefault := fetchRootHTML(t, server)

	bothKey := insertMCPTestKey(t, db, "agent-both", []string{permission.StorefrontEdit, permission.StorefrontPublish}, nil, superID)
	editOnlyKey := insertMCPTestKey(t, db, "agent-edit-only", []string{permission.StorefrontEdit}, nil, superID)
	viewOnlyKey := insertMCPTestKey(t, db, "agent-view-only", []string{permission.EventsView}, nil, superID)
	pubOnlyKey := insertMCPTestKey(t, db, "agent-pub-only", []string{permission.StorefrontPublish}, nil, superID)

	agent := connectMCPClient(t, endpoint, bothKey)
	editOnly := connectMCPClient(t, endpoint, editOnlyKey)
	viewOnly := connectMCPClient(t, endpoint, viewOnlyKey)

	// 1. tools/list exposes every tool.
	assertMCPToolList(t, agent)

	// 2. get_installation_info reports schema version 1 and full stage-1 capabilities.
	assertAgentInstallationInfo(t, agent)

	// 3. Full theme -> preview -> publish -> update -> rollback flow changes and restores /.
	assertAgentThemePublishRollback(t, env, db, server, agent, htmlDefault, superID)

	// 4. storefront.edit-only key can manage drafts and previews but cannot publish, rollback, or edit identity.
	assertEditOnlyKeyRestrictions(t, editOnly)

	// 5. events.view-only key gets 403 on every storefront tool.
	assertViewOnlyKeyDenied(t, viewOnly)

	// 6. storefront.publish key hitting session-only routes gets 401.
	for _, path := range []string{"/api/v1/attendees", "/api/v1/admin/users", "/api/v1/admin/api-keys", "/api/v1/email-template"} {
		st, out := env.call(server, http.MethodGet, path, nil, middlewares.HeaderAPIKey, pubOnlyKey)
		if st != http.StatusUnauthorized {
			t.Fatalf("GET %s with storefront.publish key: %d %v, want 401", path, st, out)
		}
	}

	// 7. Creator loses storefront.publish permission -> key gets 403.
	assertCreatorRevocationBlocksKey(t, env)

	// 8. API key updates site identity -> persisted and audited with api_key_id/name.
	assertControlCharactersRefused(t, env, agent, pubOnlyKey)
	assertIdentityUpdateAuditAndSettingsSession(t, env, db, agent, userToken, userEmail)

	// 9. Carried-over PR #73 regression tests.
	assertStorefrontPR73Regressions(t, env, db, superToken, bothKey)

	// 10. Publish-only key can publish & rollback via MCP without storefront.edit.
	assertPublishOnlyKeyRestrictions(t, env, db, endpoint, editOnlyKey, pubOnlyKey)

	// 11. Every 20/min API key rate-limited write rejects call #21 with 429.
	assertStorefrontPerMinuteRateLimits(t, env, server, db, superID, superToken)

	// 12. Shared publish+rollback hourly rate limit: 11th key call -> 429 with Retry-After; session exempt.
	assertPublishRollbackHourlyLimit(t, env, server, endpoint, db, superID, superToken)
}

func assertMCPToolList(t *testing.T, session *mcp.ClientSession) {
	t.Helper()
	res, err := session.ListTools(t.Context(), &mcp.ListToolsParams{})
	if err != nil {
		t.Fatalf("tools/list: %v", err)
	}
	got := make([]string, 0, len(res.Tools))
	for _, tool := range res.Tools {
		got = append(got, tool.Name)
	}
	slices.Sort(got)
	want := []string{
		"create_event",
		"delete_event_image",
		"delete_site_image",
		"discard_storefront_draft",
		"export_storefront",
		"get_event",
		"get_installation_info",
		"get_site_identity",
		"get_storefront",
		"import_storefront",
		"list_events",
		"list_storefront_revisions",
		"preview_storefront",
		"publish_storefront",
		"rollback_storefront",
		"set_hero_visibility",
		"update_event",
		"update_seo",
		"update_site_identity",
		"update_theme",
		"upload_event_image",
		"upload_site_image",
	}
	if !slices.Equal(got, want) {
		t.Fatalf("tools/list = %v (len %d), want %v (len %d)", got, len(got), want, len(want))
	}
}

func assertAgentInstallationInfo(t *testing.T, session *mcp.ClientSession) {
	t.Helper()
	res, err := session.CallTool(t.Context(), &mcp.CallToolParams{Name: "get_installation_info"})
	if err != nil || res.IsError {
		t.Fatalf("get_installation_info: err=%v text=%q", err, mcpText(res))
	}
	data := mcpStructured(t, res)
	if ver, ok := data["storefront_schema_version"].(float64); !ok || int(ver) != storefront.SchemaVersion {
		t.Fatalf("storefront_schema_version = %#v, want %d", data["storefront_schema_version"], storefront.SchemaVersion)
	}
	rawCaps := data["capabilities"].([]any)
	caps := make([]string, len(rawCaps))
	for i, c := range rawCaps {
		caps[i] = c.(string)
	}
	wantCaps := []string{"events.read", "events.write", "storefront.theme", "storefront.seo", "storefront.transfer", "site.identity"}
	if !slices.Equal(caps, wantCaps) {
		t.Fatalf("capabilities = %v, want %v", caps, wantCaps)
	}
}

func assertAgentThemePublishRollback(t *testing.T, env *apiKeyTestEnv, db *sql.DB, server *fiber.App, agent *mcp.ClientSession, htmlDefault string, superID uuid.UUID) {
	t.Helper()
	rev1 := callMCPToolOK(t, agent, "update_theme", map[string]any{
		"expected_revision": 0,
		"tokens":            map[string]any{"primary": "#1d5f8a", "primary_deep": "#123f5c"},
		"note":              "Tema biru agent",
	})
	if int(rev1["draft_revision"].(float64)) != 1 {
		t.Fatalf("rev1 draft_revision = %#v, want 1", rev1["draft_revision"])
	}
	assertRevisionActors(t, db, 1, superID, true, "agent-both")

	blueCSS := storefront.CSS(storefront.Config{
		SchemaVersion: storefront.SchemaVersion,
		Theme:         map[string]string{"primary": "#1d5f8a", "primary_deep": "#123f5c"},
	})
	preview1 := callMCPToolOK(t, agent, "preview_storefront", map[string]any{"revision": 1})
	previewURL, _ := preview1["url"].(string)
	prefix := strings.TrimRight(env.application.Config.TicketOrigin(), "/") + "/#preview="
	if !strings.HasPrefix(previewURL, prefix) || preview1["expires_at"] == "" {
		t.Fatalf("unexpected preview_storefront output: %#v", preview1)
	}
	tok1 := strings.TrimPrefix(previewURL, prefix)
	assertAgentPreviewState(t, env, tok1, 1, "draft", blueCSS)

	pub1 := callMCPToolOK(t, agent, "publish_storefront", map[string]any{"revision": 1})
	if int(pub1["live_revision"].(float64)) != 1 || int(pub1["previous_revision"].(float64)) != 0 {
		t.Fatalf("pub1 = %#v", pub1)
	}
	assertAgentPreviewState(t, env, tok1, 1, "live", blueCSS)
	htmlBlue := fetchRootHTML(t, server)
	if !strings.Contains(htmlBlue, "<style>"+blueCSS+"</style>") {
		t.Fatal("published blue theme CSS missing from public /")
	}

	// Second change + publish, then rollback to rev 1.
	rev2 := callMCPToolOK(t, agent, "update_theme", map[string]any{
		"expected_revision": 1,
		"tokens":            map[string]any{"primary": "#265c4b", "primary_deep": "#14382d"},
	})
	if int(rev2["draft_revision"].(float64)) != 2 {
		t.Fatalf("rev2 draft_revision = %#v, want 2", rev2["draft_revision"])
	}
	callMCPToolOK(t, agent, "publish_storefront", map[string]any{"revision": 2})
	assertAgentPreviewState(t, env, tok1, 1, "history", blueCSS)
	if fetchRootHTML(t, server) == htmlBlue {
		t.Fatal("second publish did not change public /")
	}

	rb := callMCPToolOK(t, agent, "rollback_storefront", map[string]any{
		"revision":               1,
		"expected_live_revision": 2,
	})
	if int(rb["live_revision"].(float64)) != 3 || int(rb["restored_from"].(float64)) != 1 {
		t.Fatalf("rollback = %#v", rb)
	}
	if fetchRootHTML(t, server) != htmlBlue {
		t.Fatal("public / after rollback to rev 1 does not match rev 1 HTML")
	}

	// Rollback to 0 restores the exact initial default HTML.
	rb0 := callMCPToolOK(t, agent, "rollback_storefront", map[string]any{
		"revision":               0,
		"expected_live_revision": 3,
	})
	if int(rb0["live_revision"].(float64)) != 4 {
		t.Fatalf("rollback 0 = %#v", rb0)
	}
	if fetchRootHTML(t, server) != htmlDefault {
		t.Fatal("public / after rollback to 0 does not match default HTML")
	}
}

func assertAgentPreviewState(t *testing.T, env *apiKeyTestEnv, tok string, wantRev int, wantState, wantCSS string) {
	t.Helper()
	st, out := env.call(env.server, http.MethodPost, "/api/v1/storefront/preview", map[string]any{"token": tok})
	if st != http.StatusOK {
		t.Fatalf("POST /storefront/preview (%s): %d %v, want 200", wantState, st, out)
	}
	data := out["data"].(map[string]any)
	assertExactKeys(t, data, "revision", "state", "css", "seo")
	if int(data["revision"].(float64)) != wantRev || data["state"] != wantState || data["css"] != wantCSS {
		t.Fatalf("preview %s mismatch: %#v", wantState, data)
	}
}

func assertEditOnlyKeyRestrictions(t *testing.T, editOnly *mcp.ClientSession) {
	t.Helper()
	draft := callMCPToolOK(t, editOnly, "update_theme", map[string]any{
		"expected_revision": 4,
		"tokens":            map[string]any{"primary": "#1d5f8a"},
	})
	draftRev := int(draft["draft_revision"].(float64))
	callMCPToolOK(t, editOnly, "preview_storefront", map[string]any{"revision": draftRev})
	callMCPToolErr(t, editOnly, "publish_storefront", map[string]any{"revision": draftRev}, "403")
	callMCPToolErr(t, editOnly, "rollback_storefront", map[string]any{"revision": 0, "expected_live_revision": 4}, "403")
	callMCPToolErr(t, editOnly, "update_site_identity", map[string]any{"name": "Blocked"}, "403")
	callMCPToolOK(t, editOnly, "discard_storefront_draft", map[string]any{"expected_revision": draftRev})
}

func assertViewOnlyKeyDenied(t *testing.T, viewOnly *mcp.ClientSession) {
	t.Helper()
	cases := []struct {
		name string
		args map[string]any
	}{
		{"get_storefront", map[string]any{}},
		{"update_theme", map[string]any{"expected_revision": 4, "tokens": map[string]any{"primary": "#1d5f8a"}}},
		{"update_seo", map[string]any{"expected_revision": 4, "title": "X"}},
		{"discard_storefront_draft", map[string]any{"expected_revision": 4}},
		{"preview_storefront", map[string]any{"revision": 1}},
		{"list_storefront_revisions", map[string]any{}},
		{"export_storefront", map[string]any{}},
		{"import_storefront", map[string]any{"expected_revision": 4, "document": map[string]any{"format": storefront.DocumentFormat}}},
		{"publish_storefront", map[string]any{"revision": 4}},
		{"rollback_storefront", map[string]any{"revision": 0, "expected_live_revision": 4}},
		{"update_site_identity", map[string]any{"name": "Blocked"}},
	}
	for _, tc := range cases {
		callMCPToolErr(t, viewOnly, tc.name, tc.args, "403")
	}
}

func assertCreatorRevocationBlocksKey(t *testing.T, env *apiKeyTestEnv) {
	t.Helper()
	roleSt, roleOut := env.call(env.server, http.MethodPost, "/api/v1/admin/roles", map[string]any{
		"key": "sf_pub_revoke_test", "name": "SF Pub Revoke",
		"permissions": []string{permission.StorefrontEdit, permission.StorefrontPublish},
	}, "Authorization", "Bearer "+env.superToken)
	if roleSt != http.StatusCreated {
		t.Fatalf("create role: %d %v", roleSt, roleOut)
	}
	roleID := uuid.MustParse(roleOut["data"].(map[string]any)["id"].(string))
	ownerID, _ := env.createVerifiedUser("SF Owner", "sfowner@example.com", "sfowner-pass-1", roleID)
	key := insertMCPTestKey(t, env.db, "sf-owner-key", []string{permission.StorefrontEdit, permission.StorefrontPublish}, nil, ownerID)

	if st, out := env.call(env.server, http.MethodGet, "/api/v1/storefront", nil, middlewares.HeaderAPIKey, key); st != http.StatusOK {
		t.Fatalf("owner key GET storefront before revoke: %d %v", st, out)
	}
	if st, out := env.call(env.server, http.MethodPut, "/api/v1/admin/roles/"+roleID.String()+"/permissions",
		map[string]any{"permissions": []string{permission.StorefrontEdit}}, "Authorization", "Bearer "+env.superToken); st != http.StatusOK {
		t.Fatalf("revoke storefront.publish: %d %v", st, out)
	}
	// Access cache is invalidated on permission update; expired entries also reload.
	if st, _ := env.call(env.server, http.MethodPost, "/api/v1/storefront/publish",
		map[string]any{"revision": 1}, middlewares.HeaderAPIKey, key); st != http.StatusForbidden {
		t.Fatalf("owner key publish after permission revoked: %d, want 403", st)
	}
	if st, out := env.call(env.server, http.MethodPut, "/api/v1/admin/roles/"+roleID.String()+"/permissions",
		map[string]any{"permissions": []string{}}, "Authorization", "Bearer "+env.superToken); st != http.StatusOK {
		t.Fatalf("revoke storefront.edit: %d %v", st, out)
	}
	if st, _ := env.call(env.server, http.MethodPost, "/api/v1/storefront/revisions/1/preview",
		nil, middlewares.HeaderAPIKey, key); st != http.StatusForbidden {
		t.Fatalf("owner key preview mint after storefront.edit revoked: %d, want 403", st)
	}
}

func assertIdentityUpdateAuditAndSettingsSession(t *testing.T, env *apiKeyTestEnv, db *sql.DB, agent *mcp.ClientSession, userToken, userEmail string) {
	t.Helper()
	updated := callMCPToolOK(t, agent, "update_site_identity", map[string]any{
		"name": "Panitia Via Kunci",
	})
	if updated["name"] != "Panitia Via Kunci" {
		t.Fatalf("update_site_identity = %#v", updated)
	}
	var action, targetType, apiKeyName string
	var targetID uuid.UUID
	var apiKeyID sql.NullString
	var beforeRaw, afterRaw []byte
	err := db.QueryRowContext(t.Context(), `
		SELECT l.action, l.target_type, l.target_id, l.api_key_id::text, COALESCE(ak.name, ''), l.before, l.after
		FROM access_audit_logs l
		LEFT JOIN api_keys ak ON ak.id = l.api_key_id
		WHERE l.target_type = 'organizer'
		ORDER BY l.created_at DESC, l.id DESC
		LIMIT 1`,
	).Scan(&action, &targetType, &targetID, &apiKeyID, &apiKeyName, &beforeRaw, &afterRaw)
	if err != nil {
		t.Fatalf("query organizer audit: %v", err)
	}
	if action != "organizer.update" || targetType != "organizer" || targetID != uuid.Nil || !apiKeyID.Valid || apiKeyName != "agent-both" {
		t.Fatalf("unexpected organizer audit: action=%s targetType=%s targetID=%s keyID=%v keyName=%s",
			action, targetType, targetID, apiKeyID, apiKeyName)
	}
	if !strings.Contains(string(afterRaw), "Panitia Via Kunci") || len(beforeRaw) == 0 {
		t.Fatalf("organizer audit snapshots wrong: before=%s after=%s", beforeRaw, afterRaw)
	}

	// Session user with settings.manage only can still PUT /api/v1/organizer.
	roleSt, roleOut := env.call(env.server, http.MethodPost, "/api/v1/admin/roles", map[string]any{
		"key": "settings_only_org", "name": "Settings Only",
		"permissions": []string{permission.SettingsManage},
	}, "Authorization", "Bearer "+env.superToken)
	if roleSt != http.StatusCreated {
		t.Fatalf("create settings_only_org role: %d %v", roleSt, roleOut)
	}
	settingsRoleID := uuid.MustParse(roleOut["data"].(map[string]any)["id"].(string))
	var userID uuid.UUID
	if err := db.QueryRowContext(t.Context(), `SELECT id FROM users WHERE email = $1`, userEmail).Scan(&userID); err != nil {
		t.Fatal(err)
	}
	if err := env.application.Repositories.Access.SetRole(t.Context(), userID, settingsRoleID); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = env.application.Repositories.Access.SetRole(t.Context(), userID, permission.RoleMemberID)
		_, _ = db.Exec(`DELETE FROM roles WHERE id = $1`, settingsRoleID)
	})
	st, out := env.call(env.server, http.MethodPut, "/api/v1/organizer", map[string]any{
		"app_name": "Eventin Sesi", "name": "Panitia Sesi", "description": "D", "contact": "C",
	}, "Authorization", "Bearer "+userToken)
	if st != http.StatusOK {
		t.Fatalf("settings.manage session PUT /organizer: %d %v, want 200", st, out)
	}
	var sessionKeyID sql.NullString
	if err := db.QueryRowContext(t.Context(), `
		SELECT api_key_id::text FROM access_audit_logs
		WHERE target_type = 'organizer' ORDER BY created_at DESC, id DESC LIMIT 1`).Scan(&sessionKeyID); err != nil {
		t.Fatalf("query session organizer audit: %v", err)
	}
	if sessionKeyID.Valid {
		t.Fatalf("expected NULL api_key_id for session organizer update, got %s", sessionKeyID.String)
	}
}

func assertPublishRollbackHourlyLimit(t *testing.T, env *apiKeyTestEnv, server *fiber.App, endpoint string, db *sql.DB, superID uuid.UUID, superToken string) {
	t.Helper()
	limitKey := insertMCPTestKey(t, db, "agent-rate-10hr", []string{permission.StorefrontEdit, permission.StorefrontPublish}, nil, superID)
	client := connectMCPClient(t, endpoint, limitKey)

	// Mix publish & rollback calls across the shared 10/hour limiter.
	for i := range 10 {
		if i%2 == 0 {
			_, _ = env.call(server, http.MethodPost, "/api/v1/storefront/publish",
				map[string]any{"revision": 99999}, middlewares.HeaderAPIKey, limitKey)
			continue
		}
		_, _ = env.call(server, http.MethodPost, "/api/v1/storefront/rollback",
			map[string]any{"revision": 99999, "expected_live_revision": 4}, middlewares.HeaderAPIKey, limitKey)
	}
	// 11th call via MCP hits 429 and includes Retry-After wait seconds.
	res, err := client.CallTool(t.Context(), &mcp.CallToolParams{
		Name:      "rollback_storefront",
		Arguments: map[string]any{"revision": 0, "expected_live_revision": 4},
	})
	if err != nil || !res.IsError {
		t.Fatalf("11th publish/rollback expected isError=true, got err=%v res=%+v", err, res)
	}
	text := mcpText(res)
	if !strings.Contains(text, "429:") || !strings.Contains(text, "Coba lagi dalam ") || !strings.Contains(text, " detik.") {
		t.Fatalf("11th publish/rollback error missing Retry-After message: %q", text)
	}

	// Session user is NOT throttled by the API key hourly limiter.
	var liveRev int
	if err := db.QueryRowContext(t.Context(), `SELECT COALESCE(live_number, 0) FROM storefront_state WHERE singleton = true`).Scan(&liveRev); err != nil {
		t.Fatal(err)
	}
	st, out := env.call(server, http.MethodPost, "/api/v1/storefront/rollback",
		map[string]any{"revision": 0, "expected_live_revision": liveRev}, "Authorization", "Bearer "+superToken)
	if st != http.StatusOK {
		t.Fatalf("session rollback unaffected by key limit: %d %v, want 200", st, out)
	}
}

func fetchRootHTML(t *testing.T, server *fiber.App) string {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	resp, err := server.Test(req, fiber.TestConfig{Timeout: 10 * time.Second})
	if err != nil {
		t.Fatalf("GET /: %v", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return string(body)
}

func callMCPToolOK(t *testing.T, s *mcp.ClientSession, name string, args map[string]any) map[string]any {
	t.Helper()
	res, err := s.CallTool(t.Context(), &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil || res.IsError {
		t.Fatalf("tool %s failed: err=%v text=%q", name, err, mcpText(res))
	}
	return mcpStructured(t, res)
}

func callMCPToolErr(t *testing.T, s *mcp.ClientSession, name string, args map[string]any, wantSubs ...string) {
	t.Helper()
	res, err := s.CallTool(t.Context(), &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil || !res.IsError {
		t.Fatalf("tool %s expected isError=true, got err=%v res=%+v", name, err, res)
	}
	text := mcpText(res)
	for _, sub := range wantSubs {
		if !strings.Contains(text, sub) {
			t.Errorf("tool %s error %q missing %q", name, text, sub)
		}
	}
}
