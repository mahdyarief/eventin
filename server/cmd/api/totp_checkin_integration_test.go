package main

import (
	"context"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"eventin/internal/app"
	"eventin/internal/handlers"
	"eventin/internal/lib/totp"
	"eventin/internal/middlewares"
)

// testTotpCheckin drives the rolling QR and the public check-in links
// against the real schema: wrong and expired codes, revoked and expired
// links, and a link refusing another event's ticket.
func testTotpCheckin(t *testing.T, application *app.Application, server *fiber.App, superToken, memberEmail, memberToken string) {
	t.Helper()
	// routes.go mounts this group at merge time; until then a bare app
	// serves it with the real middleware and handlers.
	bare := fiber.New(fiber.Config{ErrorHandler: middlewares.ErrorHandler(application.Logger)})
	registerTotpCheckinRoutes(bare.Group("/api/v1"), handlers.New(application), middlewares.New(application))
	expect := func(srv *fiber.App, name string, want int, method, path, token string, body any) map[string]any {
		t.Helper()
		status, out := adminCall(t, srv, method, "/api/v1"+path, token, body)
		if status != want {
			t.Fatalf("%s: %d %v, want %d", name, status, out, want)
		}
		data, _ := out["data"].(map[string]any)
		return data
	}
	now := time.Now()
	newEvent := func(slug string) string {
		return expect(server, "create "+slug, 201, "POST", "/events", superToken, map[string]any{
			"slug": slug, "title": slug, "location": "Masjid", "timezone": "Asia/Jakarta", "status": "published",
			"capacity": 10, "starts_at": now.Add(2 * time.Hour), "registration_opens_at": now.Add(-time.Hour), "registration_closes_at": now.Add(time.Hour),
		})["id"].(string)
	}
	register := func(slug, email string) map[string]any {
		return expect(server, "register "+email, 201, "POST", "/events/"+slug+"/registrations", "", map[string]string{"name": "Jamaah", "email": email})
	}
	eventA, eventB := newEvent("totp-a"), newEvent("totp-b")
	own := register("totp-a", memberEmail)
	other := register("totp-a", "lain.totp@example.com")
	foreign := register("totp-b", "asing.totp@example.com")

	// Rolling QR.
	expect(bare, "totp while disabled", 404, "GET", "/me/tickets/totp-a/totp", memberToken, nil)
	expect(bare, "member enables totp", 403, "PUT", "/events/"+eventA+"/totp", memberToken, map[string]bool{"enabled": true})
	expect(bare, "enable totp", 200, "PUT", "/events/"+eventA+"/totp", superToken, map[string]bool{"enabled": true})
	qr := expect(bare, "owner totp", 200, "GET", "/me/tickets/totp-a/totp", memberToken, nil)
	if qr["expires_in"].(float64) < 1 || qr["expires_in"].(float64) > 30 {
		t.Fatalf("expires_in: %v", qr)
	}
	expect(bare, "anonymous totp", 401, "GET", "/me/tickets/totp-a/totp", "", nil)
	scanTOTP := "/events/" + eventA + "/checkins/totp"
	token := own["token"].(string)
	expect(bare, "wrong code", 403, "POST", scanTOTP, superToken, map[string]string{"payload": totp.Payload(token, "000000")})
	_, secret, _, err := application.Repositories.Event.TicketTOTPSecret(context.Background(), uuid.MustParse(eventA), token)
	if err != nil {
		t.Fatal(err)
	}
	stale, _ := totp.Code(secret, now.Add(-3*totp.Step))
	expect(bare, "expired code", 403, "POST", scanTOTP, superToken, map[string]string{"payload": totp.Payload(token, stale)})
	expect(bare, "member scans", 403, "POST", scanTOTP, memberToken, map[string]any{"payload": qr["payload"]})
	expect(bare, "current code", 201, "POST", scanTOTP, superToken, map[string]any{"payload": qr["payload"]})

	// Public check-in links.
	links := "/events/" + eventA + "/checkin-links"
	linkBody := map[string]any{"label": "Relawan", "gate": "Utama", "expires_at": now.Add(time.Hour)}
	expect(bare, "member creates link", 403, "POST", links, memberToken, linkBody)
	expect(bare, "past expiry", 400, "POST", links, superToken, map[string]any{"label": "x", "gate": "Utama", "expires_at": now.Add(-time.Minute)})
	link := expect(bare, "create link", 201, "POST", links, superToken, linkBody)
	expired := expect(bare, "create second link", 201, "POST", links, superToken, linkBody)
	scan := func(l map[string]any) string { return "/public/checkin-links/" + l["token"].(string) + "/scan" }

	list := func() []any {
		_, out := adminCall(t, bare, "GET", "/api/v1"+links, superToken, nil)
		return out["data"].([]any)
	}
	for _, l := range list() {
		if l.(map[string]any)["token"] != nil {
			t.Fatalf("list leaks a token: %v", l)
		}
	}
	expect(bare, "unknown link", 404, "POST", "/public/checkin-links/nope/scan", "", map[string]any{"code": other["code"]})
	expect(bare, "other event's ticket", 404, "POST", scan(link), "", map[string]any{"code": foreign["code"]})
	expect(bare, "search by attendee", 400, "POST", scan(link), "", map[string]any{"registration_id": uuid.NewString()})
	ok := expect(bare, "link check-in", 201, "POST", scan(link), "", map[string]any{"code": other["code"], "gate": "Lain"})
	if ok["gate"] != "Utama" || ok["registration_id"] != nil {
		t.Fatalf("link check-in answer: %v", ok)
	}

	if _, err := application.DB.Exec(`UPDATE public_checkin_links SET expires_at = now() - interval '1 second' WHERE id = $1`, expired["id"]); err != nil {
		t.Fatal(err)
	}
	expect(bare, "expired link", 404, "POST", scan(expired), "", map[string]any{"code": other["code"]})
	expect(bare, "revoke from other event", 404, "DELETE", "/events/"+eventB+"/checkin-links/"+link["id"].(string), superToken, nil)
	expect(bare, "revoke", 200, "DELETE", links+"/"+link["id"].(string), superToken, nil)
	expect(bare, "revoked link", 404, "POST", scan(link), "", map[string]any{"code": other["code"]})
	if len(list()) != 2 {
		t.Fatalf("list: %v", list())
	}
}
