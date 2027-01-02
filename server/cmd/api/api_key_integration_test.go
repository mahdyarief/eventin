package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	authulamodels "github.com/Authula/authula/models"
	"github.com/gofiber/fiber/v3"
	"github.com/golang-migrate/migrate/v4"
	"github.com/google/uuid"

	"eventin/internal/app"
	"eventin/internal/handlers"
	"eventin/internal/lib"
	"eventin/internal/lib/apikey"
	"eventin/internal/lib/permission"
	"eventin/internal/middlewares"
	"eventin/internal/models"
)

type apiKeyTestEnv struct {
	t           *testing.T
	application *app.Application
	db          *sql.DB
	server      *fiber.App
	probe       *fiber.App
	superToken  string
	superCookie string
}

func (e *apiKeyTestEnv) call(app *fiber.App, method, path string, body any, headers ...string) (int, map[string]any) {
	e.t.Helper()
	var payload io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			e.t.Fatal(err)
		}
		payload = bytes.NewReader(raw)
	}
	req := httptest.NewRequest(method, path, payload)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Forwarded-For", "127.0.0.1")
	for i := 0; i+1 < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}
	resp, err := app.Test(req, fiber.TestConfig{Timeout: 10 * time.Second})
	if err != nil {
		e.t.Fatalf("%s %s: %v", method, path, err)
	}
	defer resp.Body.Close()
	var out map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&out)
	return resp.StatusCode, out
}

func (e *apiKeyTestEnv) createVerifiedUser(name, email, pass string, roleID uuid.UUID) (uuid.UUID, string) {
	e.t.Helper()
	ctx := e.t.Context()
	services := e.application.Auth.CoreServices()
	user, err := services.UserService.Create(ctx, name, email, true, nil, nil)
	if err != nil {
		e.t.Fatal(err)
	}
	hash, err := services.PasswordService.Hash(pass)
	if err != nil {
		e.t.Fatal(err)
	}
	if _, err := services.AccountService.Create(ctx, user.ID, email, authulamodels.AuthProviderEmail.String(), &hash); err != nil {
		e.t.Fatal(err)
	}
	uid := uuid.MustParse(user.ID)
	if err := e.application.Repositories.Access.SetRole(ctx, uid, roleID); err != nil {
		e.t.Fatal(err)
	}
	status, out := e.call(e.server, http.MethodPost, "/api/v1/auth/email-password/sign-in",
		map[string]string{"email": email, "password": pass})
	if status != http.StatusOK {
		e.t.Fatalf("sign in %s: %d %v", email, status, out)
	}
	return uid, out["access_token"].(string)
}

func (e *apiKeyTestEnv) createAPIKey(token string, body map[string]any) (int, map[string]any) {
	e.t.Helper()
	return e.call(e.server, http.MethodPost, "/api/v1/admin/api-keys", body, "Authorization", "Bearer "+token)
}

func (e *apiKeyTestEnv) insertRawKey(name string, scopes []string, expiresAt, revokedAt *time.Time, createdBy *uuid.UUID) (models.APIKey, string) {
	e.t.Helper()
	gen, err := apikey.Generate()
	if err != nil {
		e.t.Fatal(err)
	}
	var saved models.APIKey
	err = e.db.QueryRowContext(e.t.Context(), `
		INSERT INTO api_keys (name, key_prefix, key_hash, scopes, expires_at, revoked_at, created_by)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, name, key_prefix, expires_at, revoked_at, created_by, created_at`,
		name, gen.Prefix, gen.Hash, "{"+strings.Join(scopes, ",")+"}", expiresAt, revokedAt, createdBy,
	).Scan(&saved.ID, &saved.Name, &saved.KeyPrefix, &saved.ExpiresAt, &saved.RevokedAt, &saved.CreatedBy, &saved.CreatedAt)
	if err != nil {
		e.t.Fatal(err)
	}
	return saved, gen.Raw
}

func newAPIKeyProbeApp(application *app.Application) *fiber.App {
	m := middlewares.New(application)
	h := handlers.New(application)
	probe := fiber.New(fiber.Config{ErrorHandler: middlewares.ErrorHandler(application.Logger)})
	inspect := func(c fiber.Ctx) error {
		access, _ := lib.ContextGetAccess(c)
		uid, _ := lib.ContextGetUID(c)
		keyID, hasKey := middlewares.APIKeyID(c)
		return c.JSON(fiber.Map{
			"uid":          uid.String(),
			"has_key":      hasKey,
			"api_key_id":   keyID.String(),
			"is_superuser": access.IsSuperuser,
			"perms":        access.Keys(),
		})
	}
	probe.Get("/test/any", m.AuthorizationOrKey(), inspect)
	probe.Get("/test/events", m.AuthorizationOrKey(permission.EventsView), inspect)
	probe.Get("/test/settings", m.AuthorizationOrKey(permission.SettingsManage), inspect)
	probe.Get("/test/events/:id/summary", m.AuthorizationOrKey(permission.EventsView), h.Event.Summary)
	probe.Put("/test/events/:id/form", m.AuthorizationOrKey(), h.Event.ReplaceFormFields)
	return probe
}

// testAPIKeySecurityFlow exercises every row of the PR 0.2 security test matrix
// against a real PostgreSQL 18 database and a test Fiber app.
func testAPIKeySecurityFlow(t *testing.T, application *app.Application, db *sql.DB, server *fiber.App, superToken, superCookie string) {
	t.Helper()
	env := &apiKeyTestEnv{
		t:           t,
		application: application,
		db:          db,
		server:      server,
		probe:       newAPIKeyProbeApp(application),
		superToken:  superToken,
		superCookie: superCookie,
	}

	env.runMigrationRevocationTest()
	env.runUnauthorizedAndNoFallbackTests()
	env.runCreateValidationTests()
	env.runScopeAndEventIsolationTests()
	env.runNeverExpiringKeyTests()
	env.runSessionOnlyRouteRejectionTests()
	env.runTouchThrottleAndAuditKeyTests()
}

func (e *apiKeyTestEnv) runMigrationRevocationTest() {
	e.t.Helper()
	migrateDB, err := lib.OpenDB(e.application.Config.DB.DSN)
	if err != nil {
		e.t.Fatal(err)
	}
	defer migrateDB.Close()
	mig, err := lib.NewMigrator(migrateDB)
	if err != nil {
		e.t.Fatal(err)
	}
	defer mig.Close()

	// Step to 38 explicitly so newer migrations do not shift what down/up runs.
	if err := mig.Migrate(38); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		e.t.Fatalf("migrate to 000038: %v", err)
	}
	// Insert an active key before stepping down past 000038 and confirm the
	// down migration revokes it too.
	downKey, _ := e.insertRawKey("active-before-down-38", []string{permission.EventsView}, nil, nil, nil)
	if err := mig.Migrate(37); err != nil {
		e.t.Fatalf("migrate down 000038: %v", err)
	}
	var downRevoked sql.NullTime
	if err := e.db.QueryRowContext(e.t.Context(), `SELECT revoked_at FROM api_keys WHERE id = $1`, downKey.ID).Scan(&downRevoked); err != nil {
		e.t.Fatal(err)
	}
	if !downRevoked.Valid {
		e.t.Fatal("migration 000038 down did not revoke active API key")
	}
	gen, err := apikey.Generate()
	if err != nil {
		e.t.Fatal(err)
	}
	var legacyID uuid.UUID
	err = e.db.QueryRowContext(e.t.Context(), `
		INSERT INTO api_keys (name, key_prefix, key_hash, scopes)
		VALUES ('legacy-before-38', $1, $2, ARRAY['events.read'])
		RETURNING id`, gen.Prefix, gen.Hash).Scan(&legacyID)
	if err != nil {
		e.t.Fatalf("insert legacy key: %v", err)
	}
	if err := mig.Migrate(38); err != nil {
		e.t.Fatalf("migrate up 000038: %v", err)
	}
	var revoked sql.NullTime
	if err := e.db.QueryRowContext(e.t.Context(), `SELECT revoked_at FROM api_keys WHERE id = $1`, legacyID).Scan(&revoked); err != nil {
		e.t.Fatal(err)
	}
	if !revoked.Valid {
		e.t.Fatal("migration 000038 did not revoke pre-existing active API key")
	}
	if err := mig.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		e.t.Fatalf("migrate up to latest: %v", err)
	}
	_, _ = e.db.ExecContext(e.t.Context(), `DELETE FROM api_keys WHERE id IN ($1, $2)`, legacyID, downKey.ID)
}

func (e *apiKeyTestEnv) runUnauthorizedAndNoFallbackTests() {
	e.t.Helper()
	now := time.Now()
	past := now.Add(-time.Hour)
	future := now.Add(time.Hour)

	var superID uuid.UUID
	if err := e.db.QueryRowContext(e.t.Context(), `SELECT id FROM users WHERE role_id = $1`, permission.RoleSuperUserID).Scan(&superID); err != nil {
		e.t.Fatal(err)
	}

	unknownRaw, err := apikey.Generate()
	if err != nil {
		e.t.Fatal(err)
	}
	_, expiredRaw := e.insertRawKey("expired", []string{permission.EventsView}, &past, nil, &superID)
	_, exactRaw := e.insertRawKey("exact-now", []string{permission.EventsView}, &now, nil, &superID)
	_, revokedRaw := e.insertRawKey("revoked", []string{permission.EventsView}, &future, &past, &superID)
	_, orphanRaw := e.insertRawKey("orphan", []string{permission.EventsView}, &future, nil, nil)

	unauthCases := []struct {
		name    string
		headers []string
	}{
		{"no key and no session", nil},
		{"malformed key", []string{middlewares.HeaderAPIKey, "not-a-key"}},
		{"unknown key", []string{middlewares.HeaderAPIKey, unknownRaw.Raw}},
		{"expired key", []string{middlewares.HeaderAPIKey, expiredRaw}},
		{"exact expiry key", []string{middlewares.HeaderAPIKey, exactRaw}},
		{"revoked key", []string{middlewares.HeaderAPIKey, revokedRaw}},
		{"missing creator row", []string{middlewares.HeaderAPIKey, orphanRaw}},
	}
	var keyErrMsg string
	for _, tc := range unauthCases {
		status, out := e.call(e.probe, http.MethodGet, "/test/events", nil, tc.headers...)
		if status != http.StatusUnauthorized {
			e.t.Fatalf("%s: got %d %v, want 401", tc.name, status, out)
		}
		if len(tc.headers) == 0 {
			continue
		}
		msg, _ := out["message"].(string)
		if keyErrMsg == "" {
			keyErrMsg = msg
		}
		if msg != keyErrMsg {
			e.t.Fatalf("%s: error message %q != %q (must be identical)", tc.name, msg, keyErrMsg)
		}
	}

	// Broken/empty/revoked key header + valid session cookie must stay 401.
	for _, bad := range []string{"", "bad-key", revokedRaw} {
		status, _ := e.call(e.probe, http.MethodGet, "/test/events", nil,
			middlewares.HeaderAPIKey, bad, "Cookie", e.superCookie)
		if status != http.StatusUnauthorized {
			e.t.Fatalf("bad key %q with valid session cookie returned %d, want 401", bad, status)
		}
	}
}

func (e *apiKeyTestEnv) runCreateValidationTests() {
	e.t.Helper()
	future := time.Now().Add(24 * time.Hour).UTC().Format(time.RFC3339)
	past := time.Now().Add(-time.Hour).UTC().Format(time.RFC3339)

	badScopes := [][]string{{permission.SettingsManage}, {"unknown.scope"}, {permission.EventsView, permission.SettingsManage}}
	for _, scopes := range badScopes {
		status, out := e.createAPIKey(e.superToken, map[string]any{
			"name": "bad-scope", "scopes": scopes, "expires_at": future,
		})
		if status != http.StatusBadRequest {
			e.t.Fatalf("scopes %v: got %d %v, want 400", scopes, status, out)
		}
	}

	expiryCases := []struct {
		name string
		body map[string]any
	}{
		{"neither expires_at nor never_expires", map[string]any{"name": "e1", "scopes": []string{permission.EventsView}}},
		{"never_expires false and no expires_at", map[string]any{"name": "e2", "scopes": []string{permission.EventsView}, "never_expires": false}},
		{"both expires_at and never_expires true", map[string]any{"name": "e3", "scopes": []string{permission.EventsView}, "expires_at": future, "never_expires": true}},
		{"past expires_at", map[string]any{"name": "e4", "scopes": []string{permission.EventsView}, "expires_at": past}},
		{"year 10000 UTC expires_at", map[string]any{"name": "e5", "scopes": []string{permission.EventsView}, "expires_at": "9999-12-31T23:59:59-12:00"}},
	}
	for _, tc := range expiryCases {
		status, out := e.createAPIKey(e.superToken, tc.body)
		if status != http.StatusBadRequest {
			e.t.Fatalf("%s: got %d %v, want 400", tc.name, status, out)
		}
	}

	// Admin with settings.manage but without events.view cannot grant events.view.
	roleStatus, roleOut := e.call(e.server, http.MethodPost, "/api/v1/admin/roles", map[string]any{
		"key": "key_issuer_no_events", "name": "Key Issuer", "permissions": []string{permission.SettingsManage},
	}, "Authorization", "Bearer "+e.superToken)
	if roleStatus != http.StatusCreated {
		e.t.Fatalf("create key_issuer role: %d %v", roleStatus, roleOut)
	}
	roleID := uuid.MustParse(roleOut["data"].(map[string]any)["id"].(string))
	_, issuerToken := e.createVerifiedUser("Issuer", "issuer@example.com", "issuer-password-1", roleID)

	status, out := e.createAPIKey(issuerToken, map[string]any{
		"name": "overreach", "scopes": []string{permission.EventsView}, "expires_at": future,
	})
	if status != http.StatusForbidden {
		e.t.Fatalf("admin granting missing scope: got %d %v, want 403", status, out)
	}
}

func (e *apiKeyTestEnv) runScopeAndEventIsolationTests() {
	e.t.Helper()
	future := time.Now().Add(24 * time.Hour).UTC().Format(time.RFC3339)

	// Superuser key with events.view holds only events.view, never IsSuperuser.
	status, created := e.createAPIKey(e.superToken, map[string]any{
		"name": "super-read", "scopes": []string{permission.EventsView}, "expires_at": future,
	})
	if status != http.StatusCreated {
		e.t.Fatalf("create super key: %d %v", status, created)
	}
	superKeyData := created["data"].(map[string]any)
	superKeyID := superKeyData["id"].(string)
	superKeyRaw := superKeyData["key"].(string)
	status, info := e.call(e.probe, http.MethodGet, "/test/events", nil, middlewares.HeaderAPIKey, superKeyRaw)
	if status != http.StatusOK {
		e.t.Fatalf("super key /test/events: %d %v", status, info)
	}
	if info["is_superuser"] != false {
		e.t.Fatalf("super key kept is_superuser=true: %v", info)
	}
	if info["has_key"] != true || info["api_key_id"] != superKeyID {
		e.t.Fatalf("super key context missing api_key_id: got has_key=%v api_key_id=%v want %s",
			info["has_key"], info["api_key_id"], superKeyID)
	}
	perms := toStrings(info["perms"].([]any))
	if !slices.Equal(perms, []string{permission.EventsView}) {
		e.t.Fatalf("super key perms = %v, want [%s]", perms, permission.EventsView)
	}

	// Tampered DB row granting settings.manage to a superuser key is still
	// filtered out by allowedKeyScopes at runtime.
	var superID uuid.UUID
	if err := e.db.QueryRowContext(e.t.Context(), `SELECT id FROM users WHERE role_id = $1`, permission.RoleSuperUserID).Scan(&superID); err != nil {
		e.t.Fatal(err)
	}
	_, tamperedRaw := e.insertRawKey("tampered-settings", []string{permission.SettingsManage, permission.EventsView}, nil, nil, &superID)
	if st, out := e.call(e.probe, http.MethodGet, "/test/settings", nil, middlewares.HeaderAPIKey, tamperedRaw); st != http.StatusForbidden {
		e.t.Fatalf("tampered settings.manage DB key: got %d %v, want 403", st, out)
	}

	// Session cookie on the same route must not record an API key id.
	if st, sessInfo := e.call(e.probe, http.MethodGet, "/test/events", nil, "Cookie", e.superCookie); st != http.StatusOK || sessInfo["has_key"] != false {
		e.t.Fatalf("session /test/events: status=%d has_key=%v", st, sessInfo["has_key"])
	}

	// Event manager holding global events.view creates an events.view key; the
	// key may read event summary but MUST NOT edit event form fields.
	roleStatus, roleOut := e.call(e.server, http.MethodPost, "/api/v1/admin/roles", map[string]any{
		"key": "ev_mgr_key_test", "name": "Event Manager Key Test",
		"permissions": []string{permission.SettingsManage, permission.EventsView},
	}, "Authorization", "Bearer "+e.superToken)
	if roleStatus != http.StatusCreated {
		e.t.Fatalf("create role: %d %v", roleStatus, roleOut)
	}
	roleID := uuid.MustParse(roleOut["data"].(map[string]any)["id"].(string))
	mgrID, mgrToken := e.createVerifiedUser("Event Mgr", "evmgr@example.com", "evmgr-password-1", roleID)

	var eventID uuid.UUID
	err := e.db.QueryRowContext(e.t.Context(), `
		INSERT INTO events (slug, title, speaker, location, gate, starts_at, timezone,
		                    registration_opens_at, registration_closes_at, capacity, status)
		VALUES ('key-scope-event-' || substr(md5(random()::text), 1, 8), 'Key Scope Event',
		        'Ustadz', 'Masjid', 'Utama', now() + interval '2 days', 'Asia/Jakarta',
		        now(), now() + interval '1 day', 100, 'published')
		RETURNING id`).Scan(&eventID)
	if err != nil {
		e.t.Fatal(err)
	}
	if _, err := e.db.ExecContext(e.t.Context(), `
		INSERT INTO event_staff (event_id, user_id, role) VALUES ($1, $2, $3)`,
		eventID, mgrID, permission.EventRoleManager); err != nil {
		e.t.Fatal(err)
	}

	status, mgrCreated := e.createAPIKey(mgrToken, map[string]any{
		"name": "mgr-view", "scopes": []string{permission.EventsView}, "expires_at": future,
	})
	if status != http.StatusCreated {
		e.t.Fatalf("create mgr key: %d %v", status, mgrCreated)
	}
	mgrKeyRaw := mgrCreated["data"].(map[string]any)["key"].(string)

	if st, out := e.call(e.probe, http.MethodGet, "/test/events/"+eventID.String()+"/summary", nil,
		middlewares.HeaderAPIKey, mgrKeyRaw); st != http.StatusOK {
		e.t.Fatalf("mgr view key summary: %d %v, want 200", st, out)
	}
	if st, out := e.call(e.probe, http.MethodPut, "/test/events/"+eventID.String()+"/form",
		map[string]any{"fields": []any{}}, middlewares.HeaderAPIKey, mgrKeyRaw); st != http.StatusForbidden {
		e.t.Fatalf("mgr view key edit event form: %d %v, want 403", st, out)
	}

	// Empty-scope key passes /test/any? No — /test/events requires events.view → 403.
	_, emptyScopeRaw := e.insertRawKey("empty-scope", []string{}, nil, nil, &mgrID)
	if st, _ := e.call(e.probe, http.MethodGet, "/test/events", nil, middlewares.HeaderAPIKey, emptyScopeRaw); st != http.StatusForbidden {
		e.t.Fatalf("empty-scope key on events route: %d, want 403", st)
	}
}

func toStrings(raw []any) []string {
	out := make([]string, len(raw))
	for i, v := range raw {
		out[i] = v.(string)
	}
	return out
}
