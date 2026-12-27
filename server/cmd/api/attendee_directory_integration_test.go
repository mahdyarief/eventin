package main

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
)

func testAttendeeDirectory(t *testing.T, server *fiber.App, manager, staff, staffEmail string) {
	t.Helper()
	type itemReply struct {
		Status int
		Data   map[string]any
	}
	do := func(method, path, bearer string, body any) (int, []byte) {
		var reader *bytes.Reader
		if body != nil {
			raw, _ := json.Marshal(body)
			reader = bytes.NewReader(raw)
		} else {
			reader = bytes.NewReader(nil)
		}
		req := httptest.NewRequest(method, "/api/v1"+path, reader)
		req.Header.Set("Content-Type", "application/json")
		if bearer != "" {
			req.Header.Set("Authorization", "Bearer "+bearer)
		}
		res, err := server.Test(req, fiber.TestConfig{Timeout: 10 * time.Second})
		if err != nil {
			t.Fatalf("%s %s: %v", method, path, err)
		}
		defer res.Body.Close()
		var buf bytes.Buffer
		if _, err := buf.ReadFrom(res.Body); err != nil {
			t.Fatalf("read body: %v", err)
		}
		return res.StatusCode, buf.Bytes()
	}
	call := func(method, path, bearer string, body any) itemReply {
		status, raw := do(method, path, bearer, body)
		var out itemReply
		_ = json.Unmarshal(raw, &out)
		out.Status = status
		return out
	}

	if res := call("GET", "/attendees", "", nil); res.Status != 401 {
		t.Fatalf("anonymous directory: %d", res.Status)
	}
	if res := call("GET", "/attendees", staff, nil); res.Status != 403 {
		t.Fatalf("staff-only directory should be forbidden: %d", res.Status)
	}

	now := time.Now()
	makeEvent := func(slug, title string) string {
		res := call("POST", "/events", manager, map[string]any{
			"slug": slug, "title": title, "location": "Aula", "timezone": "Asia/Jakarta",
			"status": "closed", "capacity": 10,
			"starts_at":              now.Add(4 * time.Hour),
			"registration_opens_at":  now.Add(-2 * time.Hour),
			"registration_closes_at": now.Add(-time.Hour),
		})
		if res.Status != 201 {
			t.Fatalf("create event %s: %+v", slug, res)
		}
		return res.Data["id"].(string)
	}

	eventA := makeEvent("dir-event-a", "Kajian Direktori A")
	eventB := makeEvent("dir-event-b", "Kajian Direktori B")

	addGuest := func(eventID, name, email, phone string) {
		res := call("POST", "/events/"+eventID+"/attendees", manager, map[string]string{
			"name": name, "email": email, "phone": phone,
		})
		if res.Status != 201 {
			t.Fatalf("add guest %s to %s: %+v", email, eventID, res)
		}
	}

	const sharedEmail = "jamaah.bersama@example.com"
	const onlyBEmail = "jamaah.khusus.b@example.com"
	addGuest(eventA, "Jamaah Bersama", sharedEmail, "0811111111")
	addGuest(eventB, "Jamaah Bersama Baru", sharedEmail, "0811111112")
	addGuest(eventB, "Jamaah Khusus B", onlyBEmail, "0822222222")

	// Super user sees aggregated entry across both events.
	superList := call("GET", "/attendees?q="+url.QueryEscape(sharedEmail), manager, nil)
	if superList.Status != 200 || superList.Data["total"].(float64) != 1 {
		t.Fatalf("super user directory search: %+v", superList)
	}
	superItems := superList.Data["items"].([]any)
	sharedRow := superItems[0].(map[string]any)
	if sharedRow["total_registrations"].(float64) != 2 || sharedRow["name"] != "Jamaah Bersama Baru" {
		t.Fatalf("expected aggregated row with 2 registrations, got %+v", sharedRow)
	}

	// Super user history includes both events.
	superHist := call("GET", "/attendees/history?email="+url.QueryEscape(sharedEmail), manager, nil)
	if superHist.Status != 200 || len(superHist.Data["registrations"].([]any)) != 2 {
		t.Fatalf("super user history: %+v", superHist)
	}

	// Grant staff manager role on eventA ONLY.
	if res := call("PUT", "/events/"+eventA+"/staff", manager, map[string]string{"email": staffEmail, "role": "manager"}); res.Status != 200 {
		t.Fatalf("assign staff manager on eventA: %+v", res)
	}

	scopedList := call("GET", "/attendees?q=jamaah.", staff, nil)
	if scopedList.Status != 200 || scopedList.Data["total"].(float64) != 1 {
		t.Fatalf("scoped manager should see only eventA jamaah, got %+v", scopedList)
	}
	scopedRow := scopedList.Data["items"].([]any)[0].(map[string]any)
	if scopedRow["email"] != sharedEmail || scopedRow["total_registrations"].(float64) != 1 {
		t.Fatalf("scoped manager row leaked eventB data: %+v", scopedRow)
	}

	if res := call("GET", "/attendees?event_id="+eventB, staff, nil); res.Status != 403 {
		t.Fatalf("scoped manager cannot filter eventB: %d", res.Status)
	}
	if res := call("GET", "/attendees/history?email="+url.QueryEscape(onlyBEmail), staff, nil); res.Status != 404 {
		t.Fatalf("scoped manager cannot inspect eventB-only jamaah: %+v", res)
	}
	scopedHist := call("GET", "/attendees/history?email="+url.QueryEscape(sharedEmail), staff, nil)
	if scopedHist.Status != 200 || len(scopedHist.Data["registrations"].([]any)) != 1 {
		t.Fatalf("scoped manager history should include only eventA: %+v", scopedHist)
	}

	// Invalid query params rejected.
	if res := call("GET", "/attendees?event_id=invalid", manager, nil); res.Status != 400 {
		t.Fatalf("invalid event_id: %d", res.Status)
	}
	if res := call("GET", "/attendees?limit=0", manager, nil); res.Status != 400 {
		t.Fatalf("invalid limit: %d", res.Status)
	}
}
