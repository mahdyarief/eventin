package main

import (
	"database/sql"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"

	"eventin/internal/app"
	"eventin/internal/handlers"
	"eventin/internal/middlewares"
)

// testTicketTransferRestore drives transfer and restore against the real
// schema: a transfer rotates the QR and is refused once checked in; a
// restore is refused with 409 while the event is full and succeeds once a
// seat frees, again under a new QR.
func testTicketTransferRestore(t *testing.T, application *app.Application, db *sql.DB, server *fiber.App, superToken string, signIn func(email, password string) string) {
	t.Helper()
	// routes.go mounts this group at merge time; until then a bare app
	// serves it with the real middleware and handlers.
	transfers := fiber.New(fiber.Config{ErrorHandler: middlewares.ErrorHandler(application.Logger)})
	registerTicketTransferRoutes(transfers.Group("/api/v1"), handlers.New(application), middlewares.New(application))

	now := time.Now()
	status, out := adminCall(t, server, "POST", "/api/v1/events", superToken, map[string]any{
		"slug": "alih-tiket", "title": "Alih Tiket", "location": "Masjid", "timezone": "Asia/Jakarta", "status": "published",
		"capacity": 2, "starts_at": now.Add(48 * time.Hour), "registration_opens_at": now.Add(-time.Hour), "registration_closes_at": now.Add(24 * time.Hour),
	})
	if status != 201 {
		t.Fatalf("create event: %d %v", status, out)
	}
	eventPath := "/api/v1/events/" + out["data"].(map[string]any)["id"].(string)
	register := func(name, email string) string {
		t.Helper()
		status, out := adminCall(t, server, "POST", "/api/v1/events/alih-tiket/registrations", "", map[string]string{"name": name, "email": email})
		if status != 201 {
			t.Fatalf("register %s: %d %v", email, status, out)
		}
		return out["data"].(map[string]any)["token"].(string)
	}
	regID := func(email string) string {
		t.Helper()
		var id string
		if err := db.QueryRow(`SELECT id FROM registrations WHERE email = $1`, email).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	expect := func(name string, app *fiber.App, path, token string, body any, want int) map[string]any {
		t.Helper()
		status, out := adminCall(t, app, "POST", path, token, body)
		if status != want {
			t.Fatalf("%s: %d %v, want %d", name, status, out, want)
		}
		data, _ := out["data"].(map[string]any)
		return data
	}
	checkIn := func(name, token string, want int) {
		t.Helper()
		expect(name, server, eventPath+"/checkins", superToken, map[string]string{"token": token}, want)
	}

	// Organizer transfer: the holder changes and only the new QR scans.
	oldToken := register("Pemberi", "pemberi@example.com")
	giver := regID("pemberi@example.com")
	transferPath := eventPath + "/attendees/" + giver + "/transfer"
	receiver := map[string]string{"name": "Penerima", "email": "Penerima@Example.com"}
	expect("anonymous transfer", transfers, transferPath, "", receiver, 401)
	expect("invalid holder", transfers, transferPath, superToken, map[string]string{"name": " ", "email": "x"}, 400)
	ticket := expect("organizer transfer", transfers, transferPath, superToken, receiver, 201)
	if ticket["token"] == oldToken || ticket["token"] == nil {
		t.Fatalf("transfer kept the QR: %v", ticket)
	}
	if regID("penerima@example.com") != giver {
		t.Fatal("transfer did not move the registration to the new holder")
	}
	var audits int
	if err := db.QueryRow(`SELECT count(*) FROM access_audit_logs WHERE action = 'ticket.transfer' AND target_id = $1`, giver).Scan(&audits); err != nil || audits != 1 {
		t.Fatalf("transfer audit: %d err=%v", audits, err)
	}
	checkIn("old QR after transfer", oldToken, 404)
	checkIn("new QR after transfer", ticket["token"].(string), 201)
	expect("transfer after check-in", transfers, transferPath, superToken, map[string]string{"name": "Lain", "email": "lain@example.com"}, 409)

	// Member transfer: only the verified owner of the ticket may hand it on.
	var memberRole string
	if err := db.QueryRow(`SELECT id FROM roles WHERE key = 'member'`).Scan(&memberRole); err != nil {
		t.Fatal(err)
	}
	const ownerEmail, ownerPass = "pemilik.tiket@example.com", "pemilik-tiket-123"
	if status, out := adminCall(t, server, "POST", "/api/v1/admin/users", superToken, map[string]any{
		"name": "Pemilik", "email": ownerEmail, "password": ownerPass, "role_id": memberRole,
	}); status != 201 {
		t.Fatalf("create member: %d %v", status, out)
	}
	ownerOld := register("Pemilik", ownerEmail)
	owned := regID(ownerEmail)
	const memberPath = "/api/v1/me/tickets/alih-tiket/transfer"
	friend := map[string]string{"name": "Sahabat", "email": "sahabat@example.com"}
	expect("non-owner member transfer", transfers, memberPath, superToken, friend, 404)
	moved := expect("owner transfer", transfers, memberPath, signIn(ownerEmail, ownerPass), friend, 201)
	if moved["token"] == ownerOld || regID("sahabat@example.com") != owned {
		t.Fatalf("member transfer: %v", moved)
	}
	checkIn("owner's old QR", ownerOld, 404)

	// Restore: the event (capacity 2) is full while a third guest holds the
	// cancelled ticket's seat, and has room once that guest cancels.
	restorePath := eventPath + "/attendees/" + owned + "/restore"
	expect("restore active ticket", transfers, restorePath, superToken, nil, 409)
	expect("revoke", server, eventPath+"/attendees/"+owned+"/revoke", superToken, nil, 200)
	if _, err := db.Exec(`UPDATE registrations SET cancelled_at = now() WHERE id = $1`, owned); err != nil {
		t.Fatal(err)
	}
	register("Pengganti", "pengganti@example.com")
	expect("restore while full", transfers, restorePath, superToken, nil, 409)
	if _, err := db.Exec(`UPDATE registrations SET cancelled_at = now() WHERE email = 'pengganti@example.com'`); err != nil {
		t.Fatal(err)
	}
	restored := expect("restore with a free seat", transfers, restorePath, superToken, nil, 201)
	if restored["token"] == moved["token"] || restored["token"] == nil {
		t.Fatalf("restore kept the QR: %v", restored)
	}
	var active bool
	if err := db.QueryRow(`SELECT r.cancelled_at IS NULL AND t.revoked_at IS NULL FROM registrations r JOIN tickets t ON t.registration_id = r.id
		WHERE r.id = $1`, owned).Scan(&active); err != nil || !active {
		t.Fatalf("restored ticket still inactive: %v err=%v", active, err)
	}
	if err := db.QueryRow(`SELECT count(*) FROM access_audit_logs WHERE action = 'ticket.restore' AND target_id = $1`, owned).Scan(&audits); err != nil || audits != 1 {
		t.Fatalf("restore audit: %d err=%v", audits, err)
	}
	checkIn("QR before restore", moved["token"].(string), 404)
	checkIn("restored QR", restored["token"].(string), 201)
}
