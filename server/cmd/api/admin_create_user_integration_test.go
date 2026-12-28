package main

import (
	"database/sql"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"

	"eventin/internal/lib/permission"
)

// testAdminCreateUser creates accounts through POST /admin/users: the new
// user signs in with the temporary password and holds the chosen role, the
// creation is audited without the password, a taken email is refused and a
// non-super manager cannot create a super user.
func testAdminCreateUser(t *testing.T, server *fiber.App, db *sql.DB, superToken string, signIn func(email, password string) string) {
	t.Helper()
	expect := func(name string, wantStatus int, token string, body any) map[string]any {
		t.Helper()
		status, out := adminCall(t, server, "POST", "/api/v1/admin/users", token, body)
		if status != wantStatus {
			t.Fatalf("%s: POST /admin/users = %d %v, want %d", name, status, out, wantStatus)
		}
		return out
	}
	const tempPass = "sementara-123"

	status, out := adminCall(t, server, "POST", "/api/v1/admin/roles", superToken, map[string]any{
		"key": "pengelola_akun", "name": "Pengelola Akun", "permissions": []string{permission.UsersView, permission.UsersManage},
	})
	if status != 201 {
		t.Fatalf("create role: %d %v", status, out)
	}
	role := out["data"].(map[string]any)
	created := expect("create manager", 201, superToken, map[string]any{
		"name": "Manajer Akun", "email": "manager@example.com", "password": tempPass, "role_id": role["id"],
	})["data"].(map[string]any)

	var roleKey, legacyRole string
	if err := db.QueryRow(`SELECT r.key, u.role FROM users u JOIN roles r ON r.id = u.role_id WHERE u.id = $1`,
		created["id"]).Scan(&roleKey, &legacyRole); err != nil || roleKey != "pengelola_akun" || legacyRole != "user" {
		t.Fatalf("created user's role: key=%q role=%q err=%v", roleKey, legacyRole, err)
	}
	var after string
	if err := db.QueryRow(`SELECT after::text FROM access_audit_logs WHERE action = 'user.create' AND target_id = $1`,
		created["id"]).Scan(&after); err != nil || !strings.Contains(after, "pengelola_akun") || strings.Contains(after, tempPass) {
		t.Fatalf("user.create audit: %q err=%v", after, err)
	}

	managerToken := signIn("manager@example.com", tempPass)
	expect("duplicate email", 409, superToken, map[string]any{
		"name": "Lagi", "email": "manager@example.com", "password": tempPass, "role_id": permission.RoleMemberID,
	})
	expect("short password", 400, superToken, map[string]any{
		"name": "Pendek", "email": "short@example.com", "password": "1234567", "role_id": permission.RoleMemberID,
	})
	expect("manager creates super user", 403, managerToken, map[string]any{
		"name": "Naik Pangkat", "email": "escalate@example.com", "password": tempPass, "role_id": permission.RoleSuperUserID,
	})
	var escalated int
	if err := db.QueryRow(`SELECT count(*) FROM authula.users WHERE email = 'escalate@example.com'`).Scan(&escalated); err != nil || escalated != 0 {
		t.Fatalf("refused escalation left an account: %d err=%v", escalated, err)
	}
	expect("manager creates a peer", 201, managerToken, map[string]any{
		"name": "Rekan", "email": "peer@example.com", "password": tempPass, "role_id": role["id"],
	})
}
