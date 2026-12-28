package main

import (
	"database/sql"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"

	"eventin/internal/app"
	"eventin/internal/handlers"
	"eventin/internal/middlewares"
	"eventin/internal/repositories"
)

// testDeleteAccount drives POST /me/delete-account against the real schema:
// the typed email must match, the last super user stays, and a member's
// account and guest rows are anonymized without touching anyone else's.
func testDeleteAccount(t *testing.T, application *app.Application, db *sql.DB, server *fiber.App, superToken string, signIn func(email, password string) string) {
	t.Helper()
	const (
		email    = "jamaah.hapus@example.com"
		password = "jamaah-hapus-123"
		path     = "/api/v1/me/delete-account"
	)
	// routes.go mounts this group at merge time; until then a bare app
	// serves it with the real middleware and handlers.
	privacy := fiber.New(fiber.Config{ErrorHandler: middlewares.ErrorHandler(application.Logger)})
	registerPrivacyRoutes(privacy.Group("/api/v1"), handlers.New(application), middlewares.New(application))

	var memberRole string
	if err := db.QueryRow(`SELECT id FROM roles WHERE key = 'member'`).Scan(&memberRole); err != nil {
		t.Fatal(err)
	}
	status, out := adminCall(t, server, "POST", "/api/v1/admin/users", superToken, map[string]any{
		"name": "Jamaah Hapus", "email": email, "password": password, "role_id": memberRole,
	})
	if status != 201 {
		t.Fatalf("create member: %d %v", status, out)
	}
	uid := out["data"].(map[string]any)["id"].(string)
	var eventID string
	if err := db.QueryRow(`SELECT id FROM events ORDER BY id LIMIT 1`).Scan(&eventID); err != nil {
		t.Fatal(err)
	}
	const insertReg = `INSERT INTO registrations (event_id, name, email, phone, answers) VALUES ($1, $2, $3, $4, $5) RETURNING id`
	var ownReg, otherReg string
	if err := db.QueryRow(insertReg, eventID, "Jamaah Hapus", " JAMAAH.hapus@example.com", "081234567890", `{"penyakit":"asma"}`).Scan(&ownReg); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(insertReg, eventID, "Tetangga", "tetangga@example.com", "0899", `{"x":"y"}`).Scan(&otherReg); err != nil {
		t.Fatal(err)
	}

	token := signIn(email, password)
	expect := func(name string, want int, token string, body any) {
		t.Helper()
		if status, out := adminCall(t, privacy, "POST", path, token, body); status != want {
			t.Fatalf("%s: %d %v, want %d", name, status, out, want)
		}
	}
	expect("no session", 401, "", map[string]string{"confirm_email": email})
	expect("wrong email", 400, token, map[string]string{"confirm_email": "lain@example.com"})
	expect("last super user", 409, superToken, map[string]string{"confirm_email": "admin@example.com"})
	expect("member deletes self", 200, token, map[string]string{"confirm_email": " Jamaah.Hapus@example.com "})

	redacted := "deleted+" + uid + "@deleted.invalid"
	var name, mail, phone, answers string
	if err := db.QueryRow(`SELECT name, email, phone, answers::text FROM registrations WHERE id = $1`, ownReg).
		Scan(&name, &mail, &phone, &answers); err != nil || name != repositories.DeletedUserName || mail != redacted || phone != "" || answers != "{}" {
		t.Fatalf("own registration: %q %q %q %q err=%v", name, mail, phone, answers, err)
	}
	if err := db.QueryRow(`SELECT name, email FROM registrations WHERE id = $1`, otherReg).Scan(&name, &mail); err != nil || name != "Tetangga" {
		t.Fatalf("another guest's registration changed: %q %q err=%v", name, mail, err)
	}
	var disabled bool
	var credentials, sessions, leaks int
	err := db.QueryRow(`
		SELECT u.disabled_at IS NOT NULL,
		       (SELECT count(*) FROM authula.accounts WHERE user_id = u.id),
		       (SELECT count(*) FROM authula.sessions WHERE user_id = u.id),
		       (SELECT count(*) FROM authula.users a WHERE a.id = u.id AND (a.email <> $2 OR a.name <> $3))
		FROM users u WHERE u.id = $1 AND u.email = $2 AND u.name = $3`, uid, redacted, repositories.DeletedUserName).
		Scan(&disabled, &credentials, &sessions, &leaks)
	if err != nil || !disabled || credentials != 0 || sessions != 0 || leaks != 0 {
		t.Fatalf("anonymized user: disabled=%v accounts=%d sessions=%d leaks=%d err=%v", disabled, credentials, sessions, leaks, err)
	}
	var audit string
	if err := db.QueryRow(`SELECT coalesce(before::text, '') || coalesce(after::text, '') || request_id FROM access_audit_logs
		WHERE action = 'user.self_delete' AND target_id = $1 AND actor_id = $1`, uid).Scan(&audit); err != nil || strings.Contains(strings.ToLower(audit), "jamaah") {
		t.Fatalf("self-delete audit: %q err=%v", audit, err)
	}
	// The old token is dead, and the next boot's Reconcile keeps the PII gone.
	expect("token after deletion", 401, token, map[string]string{"confirm_email": email})
	if err := application.Repositories.User.Reconcile(t.Context()); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(`SELECT email FROM users WHERE id = $1`, uid).Scan(&mail); err != nil || mail != redacted {
		t.Fatalf("reconcile restored %q err=%v", mail, err)
	}
}
