package main

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/google/uuid"

	"eventin/internal/lib/permission"
	"eventin/internal/middlewares"
	"eventin/internal/repositories"
)

func (e *apiKeyTestEnv) runNeverExpiringKeyTests() {
	e.t.Helper()
	roleStatus, roleOut := e.call(e.server, http.MethodPost, "/api/v1/admin/roles", map[string]any{
		"key": "never_exp_role", "name": "Never Exp Role",
		"permissions": []string{permission.SettingsManage, permission.EventsView},
	}, "Authorization", "Bearer "+e.superToken)
	if roleStatus != http.StatusCreated {
		e.t.Fatalf("create never_exp_role: %d %v", roleStatus, roleOut)
	}
	roleID := uuid.MustParse(roleOut["data"].(map[string]any)["id"].(string))
	ownerID, ownerToken := e.createVerifiedUser("Key Owner", "keyowner@example.com", "keyowner-pass-1", roleID)

	// Create never-expiring key → 201, expires_at null in create, list, and audit.
	status, created := e.createAPIKey(ownerToken, map[string]any{
		"name": "permanent-agent", "scopes": []string{permission.EventsView}, "never_expires": true,
	})
	if status != http.StatusCreated {
		e.t.Fatalf("create never_expires key: %d %v", status, created)
	}
	data := created["data"].(map[string]any)
	rawKey := data["key"].(string)
	keyID := uuid.MustParse(data["id"].(string))
	if data["expires_at"] != nil {
		e.t.Fatalf("create response expires_at = %v, want null", data["expires_at"])
	}
	if data["created_by_name"] != "Key Owner" {
		e.t.Fatalf("created_by_name = %v, want Key Owner", data["created_by_name"])
	}
	e.assertKeyInListAndAudit(keyID, rawKey)

	// Backdate created_at and last_used_at by 5 years: still valid.
	if _, err := e.db.ExecContext(e.t.Context(), `
		UPDATE api_keys SET created_at = now() - interval '5 years', last_used_at = now() - interval '5 years'
		WHERE id = $1`, keyID); err != nil {
		e.t.Fatal(err)
	}
	if st, out := e.call(e.probe, http.MethodGet, "/test/events", nil, middlewares.HeaderAPIKey, rawKey); st != http.StatusOK {
		e.t.Fatalf("5-year-old never-expiring key: %d %v, want 200", st, out)
	}

	// Revoking creator's events.view turns the next call (after cache refresh) into 403.
	if st, out := e.call(e.server, http.MethodPut, "/api/v1/admin/roles/"+roleID.String()+"/permissions",
		map[string]any{"permissions": []string{permission.SettingsManage}}, "Authorization", "Bearer "+e.superToken); st != http.StatusOK {
		e.t.Fatalf("revoke events.view from role: %d %v", st, out)
	}
	if st, _ := e.call(e.probe, http.MethodGet, "/test/events", nil, middlewares.HeaderAPIKey, rawKey); st != http.StatusForbidden {
		e.t.Fatalf("key after creator permission revoked: %d, want 403", st)
	}
	// Restore events.view so subsequent checks isolate disable / delete.
	if st, out := e.call(e.server, http.MethodPut, "/api/v1/admin/roles/"+roleID.String()+"/permissions",
		map[string]any{"permissions": []string{permission.SettingsManage, permission.EventsView}}, "Authorization", "Bearer "+e.superToken); st != http.StatusOK {
		e.t.Fatalf("restore events.view: %d %v", st, out)
	}

	// Disabled creator → 403.
	if st, out := e.call(e.server, http.MethodPatch, "/api/v1/admin/users/"+ownerID.String(),
		map[string]any{"disabled": true}, "Authorization", "Bearer "+e.superToken); st != http.StatusOK {
		e.t.Fatalf("disable owner: %d %v", st, out)
	}
	if st, _ := e.call(e.probe, http.MethodGet, "/test/events", nil, middlewares.HeaderAPIKey, rawKey); st != http.StatusForbidden {
		e.t.Fatalf("key of disabled creator: %d, want 403", st)
	}
	if st, out := e.call(e.server, http.MethodPatch, "/api/v1/admin/users/"+ownerID.String(),
		map[string]any{"disabled": false}, "Authorization", "Bearer "+e.superToken); st != http.StatusOK {
		e.t.Fatalf("re-enable owner: %d %v", st, out)
	}

	// Self-deleted creator (anonymized + disabled) → 403.
	_, delToken := e.createVerifiedUser("Del Owner", "delowner@example.com", "delowner-pass-1", roleID)
	var delID uuid.UUID
	if err := e.db.QueryRowContext(e.t.Context(), `SELECT id FROM users WHERE email = 'delowner@example.com'`).Scan(&delID); err != nil {
		e.t.Fatal(err)
	}
	_, delKeyRaw := e.insertRawKey("del-owner-key", []string{permission.EventsView}, nil, nil, &delID)
	if st, out := e.call(e.server, http.MethodPost, "/api/v1/me/delete-account",
		map[string]any{"confirm_email": "delowner@example.com"}, "Authorization", "Bearer "+delToken); st != http.StatusOK {
		e.t.Fatalf("delete own account: %d %v", st, out)
	}
	if st, _ := e.call(e.probe, http.MethodGet, "/test/events", nil, middlewares.HeaderAPIKey, delKeyRaw); st != http.StatusForbidden {
		e.t.Fatalf("key of self-deleted creator: %d, want 403", st)
	}

	// Revoked never-expiring key → 401, and revocation is audited without raw key.
	if st, out := e.call(e.server, http.MethodDelete, "/api/v1/admin/api-keys/"+keyID.String(),
		nil, "Authorization", "Bearer "+e.superToken); st != http.StatusOK {
		e.t.Fatalf("revoke permanent key: %d %v", st, out)
	}
	if st, _ := e.call(e.probe, http.MethodGet, "/test/events", nil, middlewares.HeaderAPIKey, rawKey); st != http.StatusUnauthorized {
		e.t.Fatalf("revoked never-expiring key: %d, want 401", st)
	}
	e.assertKeyRevokeAudited(keyID, rawKey)

	// Physically missing creator row (created_by NULL) → 401 and created_by_name null.
	orphanKey, orphanRaw := e.insertRawKey("never-exp-orphan", []string{permission.EventsView}, nil, nil, nil)
	if st, _ := e.call(e.probe, http.MethodGet, "/test/events", nil, middlewares.HeaderAPIKey, orphanRaw); st != http.StatusUnauthorized {
		e.t.Fatalf("orphaned never-expiring key: %d, want 401", st)
	}
	st, listOut := e.call(e.server, http.MethodGet, "/api/v1/admin/api-keys", nil, "Authorization", "Bearer "+e.superToken)
	if st != http.StatusOK {
		e.t.Fatalf("list api keys: %d %v", st, listOut)
	}
	for _, row := range listOut["data"].([]any) {
		item := row.(map[string]any)
		if item["id"] == orphanKey.ID.String() && item["created_by_name"] != nil {
			e.t.Fatalf("orphan created_by_name = %v, want null", item["created_by_name"])
		}
	}
}

func (e *apiKeyTestEnv) assertKeyInListAndAudit(keyID uuid.UUID, rawKey string) {
	e.t.Helper()
	st, listOut := e.call(e.server, http.MethodGet, "/api/v1/admin/api-keys", nil, "Authorization", "Bearer "+e.superToken)
	if st != http.StatusOK {
		e.t.Fatalf("list api keys: %d %v", st, listOut)
	}
	found := false
	for _, row := range listOut["data"].([]any) {
		item := row.(map[string]any)
		if item["id"] != keyID.String() {
			continue
		}
		found = true
		if item["expires_at"] != nil {
			e.t.Fatalf("list expires_at = %v, want null", item["expires_at"])
		}
		if item["created_by_name"] != "Key Owner" {
			e.t.Fatalf("list created_by_name = %v, want Key Owner", item["created_by_name"])
		}
	}
	if !found {
		e.t.Fatalf("created key %s not found in list", keyID)
	}

	st, auditOut := e.call(e.server, http.MethodGet, "/api/v1/admin/access-audit?target="+keyID.String(),
		nil, "Authorization", "Bearer "+e.superToken)
	if st != http.StatusOK {
		e.t.Fatalf("list audit for key: %d %v", st, auditOut)
	}
	logs := auditOut["data"].([]any)
	if len(logs) != 1 {
		e.t.Fatalf("expected 1 audit row for key create, got %d: %v", len(logs), logs)
	}
	entry := logs[0].(map[string]any)
	if entry["action"] != "api_key.create" || entry["api_key_id"] != nil || entry["api_key_name"] != nil {
		e.t.Fatalf("unexpected audit entry: %v", entry)
	}
	after := entry["after"].(map[string]any)
	if after["expires_at"] != nil || after["never_expires"] != true {
		e.t.Fatalf("audit after snapshot missing never_expires/null expires_at: %v", after)
	}
	rawJSON, _ := json.Marshal(auditOut)
	if strings.Contains(string(rawJSON), rawKey) {
		e.t.Fatal("audit log leaked raw API key")
	}
}

func (e *apiKeyTestEnv) assertKeyRevokeAudited(keyID uuid.UUID, rawKey string) {
	e.t.Helper()
	st, auditOut := e.call(e.server, http.MethodGet, "/api/v1/admin/access-audit?target="+keyID.String(),
		nil, "Authorization", "Bearer "+e.superToken)
	if st != http.StatusOK {
		e.t.Fatalf("list audit after revoke: %d %v", st, auditOut)
	}
	logs := auditOut["data"].([]any)
	if len(logs) != 2 || logs[0].(map[string]any)["action"] != "api_key.revoke" {
		e.t.Fatalf("expected api_key.revoke newest audit entry, got %v", logs)
	}
	rawJSON, _ := json.Marshal(auditOut)
	if strings.Contains(string(rawJSON), rawKey) {
		e.t.Fatal("revoke audit log leaked raw API key")
	}
}

func (e *apiKeyTestEnv) runSessionOnlyRouteRejectionTests() {
	e.t.Helper()
	var superID uuid.UUID
	if err := e.db.QueryRowContext(e.t.Context(), `SELECT id FROM users WHERE role_id = $1`, permission.RoleSuperUserID).Scan(&superID); err != nil {
		e.t.Fatal(err)
	}
	_, validRaw := e.insertRawKey("session-only-probe", []string{permission.EventsView}, nil, nil, &superID)

	paths := []string{"/api/v1/attendees", "/api/v1/admin/users", "/api/v1/admin/api-keys"}
	for _, path := range paths {
		st, out := e.call(e.server, http.MethodGet, path, nil, middlewares.HeaderAPIKey, validRaw)
		if st != http.StatusUnauthorized {
			e.t.Fatalf("valid key to session-only route %s: got %d %v, want 401", path, st, out)
		}
	}
}

func (e *apiKeyTestEnv) runTouchThrottleAndAuditKeyTests() {
	e.t.Helper()
	var superID uuid.UUID
	if err := e.db.QueryRowContext(e.t.Context(), `SELECT id FROM users WHERE role_id = $1`, permission.RoleSuperUserID).Scan(&superID); err != nil {
		e.t.Fatal(err)
	}
	key, rawKey := e.insertRawKey("audit-actor-key", []string{permission.EventsView}, nil, nil, &superID)

	// First use stamps last_used_at; immediate second use does not advance it.
	if st, _ := e.call(e.probe, http.MethodGet, "/test/events", nil, middlewares.HeaderAPIKey, rawKey); st != http.StatusOK {
		e.t.Fatalf("first use: %d", st)
	}
	var first sql.NullTime
	if err := e.db.QueryRowContext(e.t.Context(), `SELECT last_used_at FROM api_keys WHERE id = $1`, key.ID).Scan(&first); err != nil || !first.Valid {
		e.t.Fatalf("last_used_at after first use: %v err=%v", first, err)
	}
	if err := e.application.Repositories.APIKey.Touch(e.t.Context(), key.ID); err != nil {
		e.t.Fatal(err)
	}
	var second sql.NullTime
	if err := e.db.QueryRowContext(e.t.Context(), `SELECT last_used_at FROM api_keys WHERE id = $1`, key.ID).Scan(&second); err != nil {
		e.t.Fatal(err)
	}
	if !second.Time.Equal(first.Time) {
		e.t.Fatalf("Touch updated last_used_at within 1 minute: %v -> %v", first.Time, second.Time)
	}

	// Verify auditMeta(c) records api_key_id and api_key_name in access_audit_logs.
	targetID, _ := e.createVerifiedUser("Audit Target", "audittarget@example.com", "target-pass-123", permission.RoleMemberID)
	meta := repositories.AuditMeta{ActorID: superID, APIKeyID: &key.ID, RequestID: "req-via-key"}
	disabled := true
	if _, err := e.application.Repositories.Access.UpdateUser(e.t.Context(), permission.Access{UserID: superID, IsSuperuser: true},
		meta, targetID, repositories.UserChange{Disabled: &disabled}); err != nil {
		e.t.Fatal(err)
	}
	st, auditOut := e.call(e.server, http.MethodGet, "/api/v1/admin/access-audit?target="+targetID.String(),
		nil, "Authorization", "Bearer "+e.superToken)
	if st != http.StatusOK {
		e.t.Fatalf("audit list: %d %v", st, auditOut)
	}
	entry := auditOut["data"].([]any)[0].(map[string]any)
	if entry["api_key_id"] != key.ID.String() || entry["api_key_name"] != "audit-actor-key" {
		e.t.Fatalf("audit entry missing api_key_id/api_key_name: %v", entry)
	}
}
