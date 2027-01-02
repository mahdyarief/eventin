package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http/httptest"
	"slices"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"eventin/internal/lib/permission"
	"eventin/internal/repositories"
)

// adminCall sends one JSON request to the admin API and decodes the answer.
func adminCall(t *testing.T, server *fiber.App, method, path, token string, body any) (int, map[string]any) {
	t.Helper()
	var payload io.Reader
	if body != nil {
		raw, _ := json.Marshal(body)
		payload = bytes.NewReader(raw)
	}
	req := httptest.NewRequest(method, path, payload)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	// Loopback is exempt from the API rate limit in development; this flow
	// alone would otherwise spend the shared per-IP budget.
	req.Header.Set("X-Forwarded-For", "127.0.0.1")
	res, err := server.Test(req, fiber.TestConfig{Timeout: 10 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var out map[string]any
	_ = json.NewDecoder(res.Body).Decode(&out)
	return res.StatusCode, out
}

// testAdminAccessFlow drives user, role and audit management through the
// HTTP API, and the rules HTTP cannot reach (a non-super actor, the last
// super user) through the repository, against the real schema.
func testAdminAccessFlow(t *testing.T, server *fiber.App, db *sql.DB, access *repositories.AccessRepository,
	superToken, userToken, userEmail string, relogin func() string) {
	t.Helper()
	ctx := t.Context()
	expect := func(name string, wantStatus int, method, path, token string, body any) map[string]any {
		t.Helper()
		status, out := adminCall(t, server, method, path, token, body)
		if status != wantStatus {
			t.Fatalf("%s: %s %s = %d %v, want %d", name, method, path, status, out, wantStatus)
		}
		return out
	}
	var uid, superID uuid.UUID
	if err := db.QueryRow(`SELECT id FROM users WHERE email = $1`, userEmail).Scan(&uid); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(`SELECT id FROM users WHERE role_id = $1`, permission.RoleSuperUserID).Scan(&superID); err != nil {
		t.Fatal(err)
	}
	userPath, superPath := "/api/v1/admin/users/"+uid.String(), "/api/v1/admin/users/"+superID.String()

	// Gates: a member sees nothing; the catalog comes grouped by module.
	expect("member lists users", 403, "GET", "/api/v1/admin/users", userToken, nil)
	out := expect("search users", 200, "GET", "/api/v1/admin/users?q=plain&status=active&page=1", superToken, nil)
	users := out["data"].([]any)
	if len(users) != 1 || users[0].(map[string]any)["role_key"] != "member" || out["metadata"].(map[string]any)["total"] != float64(1) {
		t.Fatalf("user search: %v", out)
	}
	modules := map[string]bool{}
	for _, d := range permission.Catalog {
		modules[d.Module] = true
	}
	if mods := expect("permissions", 200, "GET", "/api/v1/admin/permissions", superToken, nil)["data"].([]any); len(mods) != len(modules) {
		t.Fatalf("permission modules = %d, want %d", len(mods), len(modules))
	}

	// Nobody changes their own role or status.
	expect("demote self", 403, "PATCH", superPath, superToken, map[string]any{"role_id": permission.RoleMemberID})
	expect("disable self", 403, "PATCH", superPath, superToken, map[string]any{"disabled": true})
	expect("empty patch", 400, "PATCH", userPath, superToken, map[string]any{})

	// A custom role, assigned: the local cache is dropped, so /me follows at once.
	role := expect("create role", 201, "POST", "/api/v1/admin/roles", superToken, map[string]any{
		"key": "kurator", "name": "Kurator", "permissions": []string{permission.UsersView, permission.UsersManage},
	})["data"].(map[string]any)
	rolePath := "/api/v1/admin/roles/" + role["id"].(string)
	expect("duplicate key", 409, "POST", "/api/v1/admin/roles", superToken, map[string]any{"key": "kurator", "name": "Lain"})
	expect("role name with NUL byte", 422, "POST", "/api/v1/admin/roles", superToken, map[string]any{"key": "nul_role", "name": "a\x00b", "permissions": []string{}})
	expect("role patch name with NUL byte", 422, "PATCH", rolePath, superToken, map[string]any{"name": "a\x00b"})
	expect("api key name with NUL byte", 422, "POST", "/api/v1/admin/api-keys", superToken, map[string]any{"name": "a\x00b", "scopes": []string{permission.EventsView}, "never_expires": true})
	expect("category name with NUL byte", 422, "POST", "/api/v1/categories", superToken, map[string]any{"name": "a\x00b"})
	expect("assign role", 200, "PATCH", userPath, superToken, map[string]any{"role_id": role["id"]})
	if me := expect("me", 200, "GET", "/api/v1/me", userToken, nil)["data"].(map[string]any); me["role_name"] != "Kurator" {
		t.Fatalf("/me after assign: %v", me)
	}
	expect("curator lists users", 200, "GET", "/api/v1/admin/users", userToken, nil)

	// Escalation: a curator may not touch a super user, nor grant above itself.
	expect("curator demotes super user", 403, "PATCH", superPath, userToken, map[string]any{"role_id": role["id"]})
	expect("curator edits roles", 403, "PUT", rolePath+"/permissions", userToken, map[string]any{"permissions": []string{}})
	curator := permission.Access{UserID: uid, Perms: permission.NewSet(permission.UsersView, permission.UsersManage, permission.RolesManage)}
	meta := repositories.AuditMeta{ActorID: uid, RequestID: "test"}
	roleID := uuid.MustParse(role["id"].(string))
	err := access.SetRolePermissions(ctx, curator, meta, roleID, []string{permission.UsersView, permission.UsersManage, permission.EventsDelete})
	if !errors.Is(err, permission.ErrEscalation) {
		t.Fatalf("grant beyond own permissions: %v", err)
	}
	if _, err := access.CreateRole(ctx, curator, meta, repositories.RoleInput{Key: ptr("x_role"), Name: ptr("X")}, []string{permission.SettingsManage}); !errors.Is(err, permission.ErrEscalation) {
		t.Fatalf("create role beyond own permissions: %v", err)
	}

	// System and super user roles are protected; a role in use stays.
	superRolePath := "/api/v1/admin/roles/" + permission.RoleSuperUserID.String()
	memberRolePath := "/api/v1/admin/roles/" + permission.RoleMemberID.String()
	expect("super user matrix", 409, "PUT", superRolePath+"/permissions", superToken, map[string]any{"permissions": []string{}})
	expect("system key", 409, "PATCH", memberRolePath, superToken, map[string]any{"key": "anggota"})
	expect("system rename", 200, "PATCH", memberRolePath, superToken, map[string]any{"name": "Anggota"})
	expect("delete system role", 409, "DELETE", memberRolePath, superToken, nil)
	expect("delete role in use", 409, "DELETE", rolePath, superToken, nil)
	matrix := expect("set matrix", 200, "PUT", rolePath+"/permissions", superToken,
		map[string]any{"permissions": []string{permission.UsersView}})["data"].(map[string]any)
	if !slices.Equal(matrix["permissions"].([]any), []any{permission.UsersView}) {
		t.Fatalf("matrix after replace: %v", matrix)
	}
	if me := expect("me", 200, "GET", "/api/v1/me", userToken, nil)["data"].(map[string]any); len(me["permissions"].([]any)) != 1 {
		t.Fatalf("/me after matrix change: %v", me)
	}

	// The last active super user cannot be demoted or disabled, even by
	// another super user; with a second one it can.
	asSuper := permission.Access{UserID: uid, IsSuperuser: true}
	no, yes := false, true
	member := permission.RoleMemberID
	if _, err := access.UpdateUser(ctx, asSuper, meta, superID, repositories.UserChange{Disabled: &yes}); !errors.Is(err, permission.ErrLastSuperuser) {
		t.Fatalf("disable last super user: %v", err)
	}
	if _, err := access.UpdateUser(ctx, asSuper, meta, superID, repositories.UserChange{RoleID: &member}); !errors.Is(err, permission.ErrLastSuperuser) {
		t.Fatalf("demote last super user: %v", err)
	}
	expect("promote to super user", 200, "PATCH", userPath, superToken, map[string]any{"role_id": permission.RoleSuperUserID})
	expect("demote second super user", 200, "PATCH", userPath, superToken, map[string]any{"role_id": role["id"]})

	// Disabling revokes the sessions; enabling lets the user sign in again.
	expect("disable", 200, "PATCH", userPath, superToken, map[string]any{"disabled": yes})
	if status, _ := adminCall(t, server, "GET", "/api/v1/me", userToken, nil); status != 401 && status != 403 {
		t.Fatalf("/me of a disabled user: %d", status)
	}
	var sessions int
	if err := db.QueryRow(`SELECT count(*) FROM authula.sessions WHERE user_id = $1`, uid.String()).Scan(&sessions); err != nil || sessions != 0 {
		t.Fatalf("sessions after disable: %d err=%v", sessions, err)
	}
	expect("enable", 200, "PATCH", userPath, superToken, map[string]any{"disabled": no, "role_id": member})
	userToken = relogin()
	expect("member reads audit", 403, "GET", "/api/v1/admin/access-audit", userToken, nil)
	expect("delete unused role", 200, "DELETE", rolePath, superToken, nil)

	// Every change above is audited with its request id, newest first.
	logs := expect("audit", 200, "GET", "/api/v1/admin/access-audit?target="+uid.String(), superToken, nil)["data"].([]any)
	var actions []string
	for _, l := range logs {
		entry := l.(map[string]any)
		if entry["request_id"] == "" || entry["actor_name"] == nil {
			t.Fatalf("audit entry without request id or actor: %v", entry)
		}
		actions = append(actions, entry["action"].(string))
	}
	want := []string{"user.enable", "user.role", "user.disable", "user.role", "user.role", "user.role"}
	if !slices.Equal(actions, want) {
		t.Fatalf("user audit actions = %v, want %v", actions, want)
	}
	first := logs[0].(map[string]any)["id"].(string)
	if rest := expect("audit page 2", 200, "GET", "/api/v1/admin/access-audit?target="+uid.String()+"&cursor="+first, superToken, nil)["data"].([]any); len(rest) != len(logs)-1 {
		t.Fatalf("audit after cursor: %d rows, want %d", len(rest), len(logs)-1)
	}
	roleLogs := expect("role audit", 200, "GET", "/api/v1/admin/access-audit?target="+roleID.String(), superToken, nil)["data"].([]any)
	if len(roleLogs) != 3 || roleLogs[0].(map[string]any)["action"] != "role.delete" {
		t.Fatalf("role audit: %v", roleLogs)
	}
}

func ptr[T any](v T) *T { return &v }
