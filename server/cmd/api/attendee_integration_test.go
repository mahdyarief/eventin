package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
)

func testAttendeeManagement(t *testing.T, server *fiber.App, manager, staff string) {
	t.Helper()
	type itemReply struct {
		Status int
		Data   map[string]any
	}
	type listReply struct {
		Status int
		Data   []map[string]any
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
	callItem := func(method, path, bearer string, body any) itemReply {
		status, raw := do(method, path, bearer, body)
		var out itemReply
		_ = json.Unmarshal(raw, &out)
		out.Status = status
		return out
	}
	callList := func(path, bearer string) listReply {
		status, raw := do("GET", path, bearer, nil)
		var out listReply
		_ = json.Unmarshal(raw, &out)
		out.Status = status
		return out
	}

	now := time.Now()
	created := callItem("POST", "/events", manager, map[string]any{
		"slug": "kajian-peserta", "title": "Kajian Peserta", "location": "Aula", "timezone": "Asia/Jakarta",
		"status": "closed", "capacity": 2,
		"starts_at":              now.Add(2 * time.Hour),
		"registration_opens_at":  now.Add(-2 * time.Hour),
		"registration_closes_at": now.Add(-time.Hour),
	})
	if created.Status != 201 {
		t.Fatalf("create event: %+v", created)
	}
	eventID := created.Data["id"].(string)
	base := "/events/" + eventID + "/attendees"

	if res := callList(base, staff); res.Status != 403 {
		t.Fatalf("staff cannot list attendees: %d", res.Status)
	}

	// Concurrent manual add against capacity=2 allows exactly 2 attendees.
	const attempts = 5
	results := make(chan itemReply, attempts)
	for i := range attempts {
		go func() {
			results <- callItem("POST", base, manager, map[string]string{
				"name":  fmt.Sprintf("Peserta %d", i),
				"email": fmt.Sprintf("manual%d@example.com", i),
				"phone": fmt.Sprintf("0812000%d", i),
			})
		}()
	}
	var added []itemReply
	for range attempts {
		r := <-results
		switch r.Status {
		case 201:
			added = append(added, r)
		case 409:
		default:
			t.Fatalf("unexpected manual add status: %+v", r)
		}
	}
	if len(added) != 2 {
		t.Fatalf("expected 2 manual attendees within quota, got %d", len(added))
	}

	firstAttendee := added[0].Data["attendee"].(map[string]any)
	firstTicket := added[0].Data["ticket"].(map[string]any)
	firstID := firstAttendee["id"].(string)
	secondAttendee := added[1].Data["attendee"].(map[string]any)
	secondID := secondAttendee["id"].(string)

	// Edit attendee data and reject duplicate email.
	if dup := callItem("PATCH", base+"/"+firstID, manager, map[string]string{
		"name":  "Updated",
		"email": strings.ToUpper(secondAttendee["email"].(string)),
		"phone": "089999999",
	}); dup.Status != 409 {
		t.Fatalf("expected duplicate email conflict, got %+v", dup)
	}
	updated := callItem("PATCH", base+"/"+firstID, manager, map[string]string{
		"name":  "Fulan Diperbarui",
		"email": "fulan.baru@example.com",
		"phone": "0899123456",
	})
	if updated.Status != 200 || updated.Data["name"] != "Fulan Diperbarui" || updated.Data["email"] != "fulan.baru@example.com" {
		t.Fatalf("update attendee: %+v", updated)
	}

	// Resend rotates ticket credential and invalidates old QR.
	resent := callItem("POST", base+"/"+firstID+"/resend", manager, nil)
	if resent.Status != 201 || resent.Data["token"] == firstTicket["token"] || resent.Data["qr"] == nil {
		t.Fatalf("resend attendee ticket: %+v", resent)
	}
	if old := callItem("POST", "/events/"+eventID+"/checkins", manager, map[string]string{"token": firstTicket["token"].(string)}); old.Status != 404 {
		t.Fatalf("old token should fail after resend: %+v", old)
	}
	if fresh := callItem("POST", "/events/"+eventID+"/checkins", manager, map[string]string{"token": resent.Data["token"].(string)}); fresh.Status != 201 {
		t.Fatalf("new token should check in: %+v", fresh)
	}

	// Checked-in ticket cannot be revoked.
	if blocked := callItem("POST", base+"/"+firstID+"/revoke", manager, nil); blocked.Status != 409 {
		t.Fatalf("checked-in ticket revoke should conflict: %+v", blocked)
	}

	// Revoke second attendee and verify filter & check-in rejection.
	revoked := callItem("POST", base+"/"+secondID+"/revoke", manager, nil)
	if revoked.Status != 200 || revoked.Data["revoked"] != true || revoked.Data["status"] != "revoked" {
		t.Fatalf("revoke attendee: %+v", revoked)
	}
	if again := callItem("POST", base+"/"+secondID+"/revoke", manager, nil); again.Status != 409 {
		t.Fatalf("double revoke should conflict: %+v", again)
	}
	if resendRevoked := callItem("POST", base+"/"+secondID+"/resend", manager, nil); resendRevoked.Status != 409 {
		t.Fatalf("resend revoked should conflict: %+v", resendRevoked)
	}
	if listChecked := callList(base+"?status=checked_in", manager); listChecked.Status != 200 || len(listChecked.Data) != 1 {
		t.Fatalf("checked_in filter: %+v", listChecked)
	}
	if listRevoked := callList(base+"?status=revoked", manager); listRevoked.Status != 200 || len(listRevoked.Data) != 1 {
		t.Fatalf("revoked filter: %+v", listRevoked)
	}
	if listSearch := callList(base+"?q=0899123456", manager); listSearch.Status != 200 || len(listSearch.Data) != 1 || listSearch.Data[0]["name"] != "Fulan Diperbarui" {
		t.Fatalf("search by phone: %+v", listSearch)
	}
	if badStatus := callList(base+"?status=invalid", manager); badStatus.Status != 400 {
		t.Fatalf("invalid status filter: %+v", badStatus)
	}

	// Staff cannot export XLSX or run bulk actions.
	if status, _ := do("GET", "/events/"+eventID+"/attendees.xlsx", staff, nil); status != 403 {
		t.Fatalf("staff cannot export xlsx: %d", status)
	}
	if status, _ := do("POST", base+"/bulk", staff, map[string]any{"action": "revoke", "registration_ids": []string{firstID}}); status != 403 {
		t.Fatalf("staff cannot run bulk action: %d", status)
	}

	// Manager can export XLSX.
	if status, raw := do("GET", "/events/"+eventID+"/attendees.xlsx", manager, nil); status != 200 || len(raw) == 0 || raw[0] != 'P' || raw[1] != 'K' {
		t.Fatalf("manager export xlsx failed: status=%d len=%d", status, len(raw))
	}

	// Bulk resend rotates valid attendee tickets and reports failure for checked-in/revoked rows.
	bulk := callItem("POST", base+"/bulk", manager, map[string]any{
		"action":           "revoke",
		"registration_ids": []string{firstID, secondID},
	})
	if bulk.Status != 200 || bulk.Data["failed_count"].(float64) != 2 || bulk.Data["success_count"].(float64) != 0 {
		t.Fatalf("bulk revoke checked-in & revoked should report 2 failures: %+v", bulk)
	}
}
