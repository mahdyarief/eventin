package main

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
)

// testUnsupportedTextInput sends NUL bytes through routes without a validator
// rule for them: each must answer 4xx, while unusual but valid text is stored.
func testUnsupportedTextInput(t *testing.T, db *sql.DB, server *fiber.App, superToken string) {
	t.Helper()
	const slug = "uji-teks-masukan"
	now := time.Now()
	status, out := adminCall(t, server, http.MethodPost, "/api/v1/events", superToken, map[string]any{
		"slug": slug, "title": "Uji Teks", "location": "Aula", "timezone": "Asia/Jakarta",
		"status": "published", "capacity": 20, "starts_at": now.Add(48 * time.Hour),
		"registration_opens_at": now.Add(-time.Hour), "registration_closes_at": now.Add(24 * time.Hour),
	})
	if status != http.StatusCreated {
		t.Fatalf("create event: %d %v", status, out)
	}
	event := out["data"].(map[string]any)
	eventPath := "/api/v1/events/" + event["id"].(string)
	if status, out := adminCall(t, server, http.MethodPut, eventPath+"/form-fields", superToken, map[string]any{"fields": []map[string]any{
		{"field_key": "domisili", "label": "Domisili", "field_type": "text", "required": true},
	}}); status != http.StatusOK {
		t.Fatalf("save form fields: %d %v", status, out)
	}

	registerPath := "/api/v1/events/" + slug + "/registrations"
	guest := func(email, name, phone, city string) map[string]any {
		return map[string]any{"name": name, "email": email, "phone": phone, "answers": map[string]any{"domisili": city}}
	}
	badTitle := map[string]any{}
	for key, value := range event {
		badTitle[key] = value
	}
	badTitle["title"] = "a\x00b"

	for _, tc := range []struct {
		name, method, path, token string
		body                      any
	}{
		{"registration name", http.MethodPost, registerPath, "", guest("nul1@example.com", "a\x00b", "081234567890", "Bandung")},
		{"registration phone", http.MethodPost, registerPath, "", guest("nul2@example.com", "Tamu", "0812\x0034567890", "Bandung")},
		{"registration answer", http.MethodPost, registerPath, "", guest("nul3@example.com", "Tamu", "081234567890", "a\x00b")},
		{"storefront draft note", http.MethodPatch, "/api/v1/storefront/draft", superToken, map[string]any{
			"expected_revision": 0, "theme": map[string]any{"primary": "#1d5f8a"}, "note": "a\x00b"}},
		{"attendee directory search", http.MethodGet, "/api/v1/attendees?q=a%00b", superToken, nil},
		{"event attendee search", http.MethodGet, eventPath + "/attendees?q=a%00b", superToken, nil},
		{"event title", http.MethodPatch, eventPath, superToken, badTitle},
		{"category name under a differently cased key", http.MethodPost, "/api/v1/categories", superToken,
			json.RawMessage(`{"name":"ok","NAME":"a\u0000b"}`)},
	} {
		if status, out := adminCall(t, server, tc.method, tc.path, tc.token, tc.body); status != http.StatusBadRequest {
			t.Errorf("%s with unsupported text: %d %v, want 400", tc.name, status, out)
		}
	}

	for email, name := range map[string]string{
		"arab@example.com":    "محمد بن عبد الله حفظه الله",
		"emoji@example.com":   "Siti 🌙👩‍👩‍👧",
		"kutip@example.com":   `Nur'aini "Ani" O’Neil; --`,
		"literal@example.com": `a\u0000b`,
	} {
		if status, out := adminCall(t, server, http.MethodPost, registerPath, "", guest(email, name, "081234567890", name)); status != http.StatusCreated {
			t.Errorf("registration of %q: %d %v, want 201", name, status, out)
			continue
		}
		var storedName, storedCity string
		if err := db.QueryRow(`SELECT name, answers->>'domisili' FROM registrations WHERE email = $1`, email).Scan(&storedName, &storedCity); err != nil {
			t.Fatalf("stored registration of %q: %v", name, err)
		}
		if storedName != name || storedCity != name {
			t.Errorf("stored name %q and answer %q, want %q", storedName, storedCity, name)
		}
	}
}
