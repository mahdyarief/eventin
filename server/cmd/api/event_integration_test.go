package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
)

func testEventFlow(t *testing.T, server *fiber.App, db *sql.DB, manager, staff, email string) {
	t.Helper()
	type reply struct {
		Status  int
		Data    map[string]any
		Message string
	}
	call := func(method, path, bearer string, body any, key string) reply {
		raw, _ := json.Marshal(body)
		req := httptest.NewRequest(method, "/api/v1"+path, bytes.NewReader(raw))
		req.Header.Set("Content-Type", "application/json")
		if bearer != "" {
			req.Header.Set("Authorization", "Bearer "+bearer)
		}
		if key != "" {
			req.Header.Set("X-Idempotency-Key", key)
		}
		res, err := server.Test(req, fiber.TestConfig{Timeout: 10 * time.Second})
		if err != nil {
			t.Error(err)
			return reply{}
		}
		defer res.Body.Close()
		var result reply
		if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
			t.Error(err)
		}
		result.Status = res.StatusCode
		return result
	}
	if res := call("GET", "/member-options", "", nil, ""); res.Status != 200 || res.Data["signup_enabled"] != false {
		t.Fatalf("signup options: %+v", res)
	}
	if res := call("GET", "/me", manager, nil, ""); res.Data["can_manage"] != true {
		t.Fatalf("super user profile: %+v", res)
	}
	if res := call("GET", "/me", staff, nil, ""); res.Data["can_manage"] != false {
		t.Fatalf("member profile: %+v", res)
	}
	if res := call("GET", "/manage/events", staff, nil, ""); res.Status != 403 {
		t.Fatalf("member management: %+v", res)
	}
	if res := call("GET", "/me/tickets", "", nil, ""); res.Status != 401 {
		t.Fatalf("anonymous tickets: %+v", res)
	}
	if res := call("GET", "/organizer", "", nil, ""); res.Status != 200 || res.Data != nil {
		t.Fatalf("initial organizer: %+v", res)
	}
	organizer := map[string]string{"app_name": "  Eventin ", "name": "  Masjid ", "description": " Kajian ", "contact": "  +62 811 "}
	if res := call("PUT", "/organizer", "", organizer, ""); res.Status != 401 {
		t.Fatalf("anonymous update: %+v", res)
	}
	if res := call("PUT", "/organizer", staff, organizer, ""); res.Status != 403 {
		t.Fatalf("staff update: %+v", res)
	}
	if res := call("PUT", "/organizer", manager, organizer, ""); res.Status != 200 || res.Data["name"] != "Masjid" || res.Data["contact"] != "+62 811" || res.Data["description"] != "Kajian" || res.Data["app_name"] != "Eventin" {
		t.Fatalf("organizer save: %+v", res)
	}
	for field, limit := range map[string]int{"app_name": 60, "name": 120, "description": 500, "contact": 250} {
		original := organizer[field]
		organizer[field] = strings.Repeat("م", limit+1)
		if res := call("PUT", "/organizer", manager, organizer, ""); res.Status != 400 {
			t.Fatalf("overlong %s: %+v", field, res)
		}
		organizer[field] = original
	}
	if res := call("PUT", "/organizer", manager, map[string]string{"name": " ", "app_name": "Valid"}, ""); res.Status != 400 {
		t.Fatalf("blank name: %+v", res)
	}
	title := strings.Repeat("م", 60)
	if res := call("PUT", "/organizer", manager, map[string]string{"name": "Panitia", "app_name": title}, ""); res.Status != 200 {
		t.Fatalf("organizer update: %+v", res)
	}
	if res := call("GET", "/organizer", "", nil, ""); res.Status != 200 || res.Data["app_name"] != title || res.Data["contact"] != "" || res.Data["description"] != "" || res.Data["name"] != "Panitia" {
		t.Fatalf("public organizer: %+v", res)
	}
	request := func(method, path, bearer string, body any, key string) reply {
		return call(method, "/events"+path, bearer, body, key)
	}
	now := time.Now()
	event := request("POST", "", manager, map[string]any{
		"slug": "kajian", "title": "Kajian", "location": "Masjid", "timezone": "Asia/Jakarta", "status": "published",
		"capacity": 1, "starts_at": now.Add(2 * time.Hour), "registration_opens_at": now.Add(-time.Hour), "registration_closes_at": now.Add(time.Hour),
	}, "")
	if event.Status != 201 {
		t.Fatalf("create: %+v", event)
	}
	path := "/" + event.Data["id"].(string)
	if res := request("GET", path+"/summary", staff, nil, ""); res.Status != 403 {
		t.Fatalf("unassigned staff: %+v", res)
	}
	if res := request("PUT", path+"/staff", manager, map[string]string{"email": email, "role": "staff"}, ""); res.Status != 200 {
		t.Fatalf("assign: %+v", res)
	}
	if res := call("GET", "/me", staff, nil, ""); res.Data["can_manage"] != true {
		t.Fatalf("staff profile: %+v", res)
	}
	const attempts = 10
	results := make(chan reply, attempts)
	for i := range attempts {
		go func() {
			results <- request("POST", "/kajian/registrations", "", map[string]string{"name": "Jamaah", "email": fmt.Sprintf("guest%d@example.com", i)}, "")
		}()
	}
	var ticket map[string]any
	successes := 0
	for range attempts {
		result := <-results
		switch result.Status {
		case 201:
			successes++
			ticket = result.Data
		case 409:
		default:
			t.Errorf("registration: %+v", result)
		}
	}
	if successes != 1 || ticket["qr"] == nil {
		t.Fatalf("expected one QR ticket, got %d successes", successes)
	}
	qr := map[string]any{"token": ticket["token"]}
	code := map[string]any{"code": ticket["code"]}
	const key = "7c004ef6-a054-4f77-a9cf-b69021516f4f"
	go func() { results <- request("POST", path+"/checkins", staff, qr, key) }()
	manual := request("POST", path+"/checkins", manager, code, "")
	scan := <-results
	if !(manual.Status == 201 && scan.Status == 409 || manual.Status == 409 && scan.Status == 201) || manual.Data["checked_at"] != scan.Data["checked_at"] {
		t.Fatalf("gate results: %+v %+v", manual, scan)
	}
	if retry := request("POST", path+"/checkins", staff, qr, key); retry.Status != scan.Status || retry.Data["checked_at"] != scan.Data["checked_at"] {
		t.Fatalf("scan retry: %+v", retry)
	}
	if summary := request("GET", path+"/summary", manager, nil, ""); summary.Status != 200 || summary.Data["checked_in"] != float64(1) {
		t.Fatalf("summary: %+v", summary)
	}

	if res := request("PATCH", path, manager, map[string]int{"capacity": 2}, ""); res.Status != 200 {
		t.Fatalf("raise quota: %+v", res)
	}
	guest := request("POST", "/kajian/registrations", "", map[string]string{"name": "Member", "email": strings.ToUpper(email)}, "")
	if guest.Status != 201 {
		t.Fatalf("guest registration: %+v", guest)
	}
	// Preserve the casing a legacy registration could have stored.
	if _, err := db.Exec("UPDATE registrations SET email=upper(email) WHERE email=$1", email); err != nil {
		t.Fatal(err)
	}
	memberTickets := func(token string) []map[string]any {
		t.Helper()
		req := httptest.NewRequest("GET", "/api/v1/me/tickets", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		res, err := server.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		var body struct{ Data []map[string]any }
		if err = json.NewDecoder(res.Body).Decode(&body); err != nil || res.StatusCode != 200 || body.Data == nil {
			t.Fatalf("tickets status=%d error=%v", res.StatusCode, err)
		}
		return body.Data
	}
	if len(memberTickets(manager)) != 0 {
		t.Fatal("manager can see another user's tickets")
	}
	own := memberTickets(staff)
	if len(own) != 1 || own[0]["name"] != "Member" || own[0]["checked_at"] != nil || own[0]["revoked"] != false || own[0]["token"] != nil || own[0]["code"] != nil {
		t.Fatalf("own tickets %+v", own)
	}
	const replacePath = "/me/tickets/kajian/replace"
	if res := call("POST", replacePath, manager, nil, ""); res.Status != 404 {
		t.Fatalf("non-owner replace: %d", res.Status)
	}
	if _, err := db.Exec("UPDATE authula.users SET email_verified=false WHERE email=$1", email); err != nil {
		t.Fatal(err)
	}
	if res := call("GET", "/me/tickets", staff, nil, ""); res.Status != 403 {
		t.Fatalf("unverified list: %d", res.Status)
	}
	if res := call("POST", replacePath, staff, nil, ""); res.Status != 403 {
		t.Fatalf("unverified replace: %d", res.Status)
	}
	if _, err := db.Exec("UPDATE authula.users SET email_verified=true WHERE email=$1", email); err != nil {
		t.Fatal(err)
	}
	const setRevocation = `UPDATE tickets SET revoked_at=$1 WHERE registration_id IN (SELECT id FROM registrations WHERE lower(email)=$2)`
	if _, err := db.Exec(setRevocation, time.Now(), email); err != nil {
		t.Fatal(err)
	}
	if res := call("POST", replacePath, staff, nil, ""); res.Status != 404 || memberTickets(staff)[0]["revoked"] != true {
		t.Fatal("revocation not enforced")
	}
	if _, err := db.Exec(setRevocation, nil, email); err != nil {
		t.Fatal(err)
	}
	replaced := call("POST", replacePath, staff, nil, "")
	if replaced.Status != 201 || replaced.Data["token"] == guest.Data["token"] || replaced.Data["code"] == guest.Data["code"] || replaced.Data["qr"] == nil {
		t.Fatalf("rotation status=%d", replaced.Status)
	}
	if res := request("POST", path+"/checkins", manager, map[string]any{"token": guest.Data["token"]}, ""); res.Status != 404 {
		t.Fatalf("old QR status=%d", res.Status)
	}
	if res := request("POST", path+"/checkins", manager, map[string]any{"token": replaced.Data["token"]}, ""); res.Status != 201 || memberTickets(staff)[0]["checked_at"] == nil {
		t.Fatalf("new QR status=%d", res.Status)
	}
	if res := call("POST", replacePath, staff, nil, ""); res.Status != 409 {
		t.Fatalf("checked-in replace: %d", res.Status)
	}
	testAttendeeManagement(t, server, manager, staff)
	testAttendeeImport(t, server, manager, staff)
	testAttendeeDirectory(t, server, manager, staff, email)
}
