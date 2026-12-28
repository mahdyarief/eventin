package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"net/http/httptest"
	"slices"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/lib/pq"

	"eventin/internal/lib/permission"
	"eventin/internal/repositories"
)

// testAccessFlow checks migration 000033's seed against the catalog, the
// dual-written role columns, /me's permissions and the disabled-account gate.
func testAccessFlow(t *testing.T, server *fiber.App, db *sql.DB, access *repositories.AccessRepository, superToken, userToken, userEmail string) {
	t.Helper()
	me := func(token string) (int, map[string]any) {
		req := httptest.NewRequest("GET", "/api/v1/me", bytes.NewReader(nil))
		req.Header.Set("Authorization", "Bearer "+token)
		res, err := server.Test(req, fiber.TestConfig{Timeout: 10 * time.Second})
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		var out struct{ Data map[string]any }
		_ = json.NewDecoder(res.Body).Decode(&out)
		return res.StatusCode, out.Data
	}
	rolePerms := func(roleID uuid.UUID) []string {
		var keys []string
		err := db.QueryRow(`SELECT COALESCE(array_agg(permission_key ORDER BY permission_key), '{}')
			FROM role_permissions WHERE role_id = $1`, roleID).Scan(pq.Array(&keys))
		if err != nil {
			t.Fatal(err)
		}
		return keys
	}

	var dbKeys []string
	if err := db.QueryRow(`SELECT array_agg(key ORDER BY key) FROM permissions`).Scan(pq.Array(&dbKeys)); err != nil {
		t.Fatal(err)
	}
	catalog := permission.NewSet(permission.AllKeys()...).Keys()
	if !slices.Equal(dbKeys, catalog) {
		t.Fatalf("permissions table %v, catalog %v", dbKeys, catalog)
	}

	adminWant := slices.DeleteFunc(slices.Clone(catalog), func(k string) bool { return k == permission.RolesManage })
	matrix := map[uuid.UUID][]string{
		permission.RoleSuperUserID:   {},
		permission.RoleAdminID:       adminWant,
		permission.RoleKoordinatorID: {permission.UsersView},
		permission.RoleEditorID:      {permission.CommsTemplates, permission.MasterManage},
		permission.RoleMemberID:      {},
	}
	for roleID, want := range matrix {
		if got := rolePerms(roleID); !slices.Equal(got, want) {
			t.Errorf("role %s perms = %v, want %v", roleID, got, want)
		}
	}

	status, super := me(superToken)
	if status != 200 || super["is_superuser"] != true || super["role"] != "super_user" ||
		len(super["permissions"].([]any)) != len(catalog) {
		t.Fatalf("super user /me: %d %v", status, super)
	}
	status, member := me(userToken)
	if status != 200 || member["role"] != "user" || member["role_name"] != "Member" ||
		member["is_superuser"] != false || len(member["permissions"].([]any)) != 0 {
		t.Fatalf("member /me: %d %v", status, member)
	}

	var uid uuid.UUID
	if err := db.QueryRow(`SELECT id FROM users WHERE email = $1`, userEmail).Scan(&uid); err != nil {
		t.Fatal(err)
	}
	if err := access.SetRole(t.Context(), uid, permission.RoleEditorID); err != nil {
		t.Fatal(err)
	}
	var legacy string
	if err := db.QueryRow(`SELECT role FROM users WHERE id = $1`, uid).Scan(&legacy); err != nil || legacy != "user" {
		t.Fatalf("editor legacy role = %q err=%v", legacy, err)
	}
	if _, editor := me(userToken); editor["role_name"] != "Editor" || len(editor["permissions"].([]any)) != 2 {
		t.Fatalf("editor /me: %v", editor)
	}
	if err := access.SetRole(t.Context(), uid, uuid.New()); err == nil {
		t.Fatal("unknown role must be refused")
	}

	if _, err := db.Exec(`UPDATE users SET disabled_at = now() WHERE id = $1`, uid); err != nil {
		t.Fatal(err)
	}
	access.Invalidate(uid)
	if status, out := me(userToken); status != 403 {
		t.Fatalf("disabled /me: %d %v, want 403", status, out)
	}
	if _, err := db.Exec(`UPDATE users SET disabled_at = NULL WHERE id = $1`, uid); err != nil {
		t.Fatal(err)
	}
	if err := access.SetRole(t.Context(), uid, permission.RoleMemberID); err != nil {
		t.Fatal(err)
	}
	if status, _ := me(userToken); status != 200 {
		t.Fatalf("re-enabled /me: %d", status)
	}
}
