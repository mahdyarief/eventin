package main

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
)

func testAttendeeImport(t *testing.T, server *fiber.App, manager, staff string) {
	t.Helper()
	type importReply struct {
		Status int
		Data   map[string]any
	}
	postJSON := func(path, bearer string, body any) importReply {
		raw, _ := json.Marshal(body)
		req := httptest.NewRequest("POST", "/api/v1"+path, bytes.NewReader(raw))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+bearer)
		res, err := server.Test(req, fiber.TestConfig{Timeout: 10 * time.Second})
		if err != nil {
			t.Fatalf("POST %s: %v", path, err)
		}
		defer res.Body.Close()
		var out importReply
		_ = json.NewDecoder(res.Body).Decode(&out)
		out.Status = res.StatusCode
		return out
	}
	upload := func(path, bearer, filename, content string) importReply {
		var body bytes.Buffer
		w := multipart.NewWriter(&body)
		part, err := w.CreateFormFile("file", filename)
		if err != nil {
			t.Fatalf("create multipart file: %v", err)
		}
		if _, err := part.Write([]byte(content)); err != nil {
			t.Fatalf("write multipart file: %v", err)
		}
		_ = w.Close()
		req := httptest.NewRequest("POST", "/api/v1"+path, &body)
		req.Header.Set("Content-Type", w.FormDataContentType())
		req.Header.Set("Authorization", "Bearer "+bearer)
		res, err := server.Test(req, fiber.TestConfig{Timeout: 10 * time.Second})
		if err != nil {
			t.Fatalf("upload %s: %v", path, err)
		}
		defer res.Body.Close()
		var out importReply
		_ = json.NewDecoder(res.Body).Decode(&out)
		out.Status = res.StatusCode
		return out
	}

	now := time.Now()
	created := postJSON("/events", manager, map[string]any{
		"slug": "kajian-impor", "title": "Kajian Impor", "location": "Aula", "timezone": "Asia/Jakarta",
		"status": "closed", "capacity": 3,
		"starts_at":              now.Add(2 * time.Hour),
		"registration_opens_at":  now.Add(-2 * time.Hour),
		"registration_closes_at": now.Add(-time.Hour),
	})
	if created.Status != 201 {
		t.Fatalf("create event for import: %+v", created)
	}
	eventID := created.Data["id"].(string)
	base := "/events/" + eventID + "/attendees"

	// Seed one existing attendee so duplicate_existing is exercised.
	if seed := postJSON(base, manager, map[string]string{
		"name": "Sudah Terdaftar", "email": "ada@example.com", "phone": "0811111111",
	}); seed.Status != 201 {
		t.Fatalf("seed attendee: %+v", seed)
	}

	csvBody := "nama,email,whatsapp\n" +
		"Duplikat DB,ADA@example.com,0811\n" +
		",kosong@example.com,0812\n" +
		"Satu,satu@example.com,0813\n" +
		"Duplikat File,satu@example.com,0814\n" +
		"Dua,dua@example.com,0815\n" +
		"Tiga,tiga@example.com,0816\n"

	if denied := upload(base+"/import/preview", staff, "peserta.csv", csvBody); denied.Status != 403 {
		t.Fatalf("staff cannot preview import: %d", denied.Status)
	}
	if denied := upload(base+"/import", staff, "peserta.csv", csvBody); denied.Status != 403 {
		t.Fatalf("staff cannot commit import: %d", denied.Status)
	}

	preview := upload(base+"/import/preview", manager, "peserta.csv", csvBody)
	if preview.Status != 200 {
		t.Fatalf("preview import: %+v", preview)
	}
	if preview.Data["valid_count"] != float64(2) ||
		preview.Data["duplicate_count"] != float64(2) ||
		preview.Data["invalid_count"] != float64(1) ||
		preview.Data["over_quota_count"] != float64(1) {
		t.Fatalf("unexpected preview counts: %+v", preview.Data)
	}

	// Race two different import files for the remaining 2 slots.
	raceA := "name,email\nRacer A1,ra1@example.com\nRacer A2,ra2@example.com\n"
	raceB := "name,email\nRacer B1,rb1@example.com\nRacer B2,rb2@example.com\n"
	ch := make(chan importReply, 2)
	go func() { ch <- upload(base+"/import", manager, "a.csv", raceA) }()
	go func() { ch <- upload(base+"/import", manager, "b.csv", raceB) }()
	r1, r2 := <-ch, <-ch
	if r1.Status != 200 || r2.Status != 200 {
		t.Fatalf("concurrent import status: %+v %+v", r1, r2)
	}
	totalImported := r1.Data["imported_count"].(float64) + r2.Data["imported_count"].(float64)
	if totalImported != 2 {
		t.Fatalf("expected exactly 2 imported across concurrent uploads, got %.0f", totalImported)
	}
}
