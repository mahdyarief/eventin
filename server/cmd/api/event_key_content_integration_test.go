package main

import (
	"encoding/base64"
	"encoding/json"
	"net"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"

	"eventin/internal/lib/permission"
	"eventin/internal/middlewares"
)

func (e *eventKeyEnv) testPartialUpdateAndVersion(t *testing.T) {
	key := []string{middlewares.HeaderAPIKey, e.key(t, e.superID, permission.EventsEdit)}
	body := newEventBody("isian-utuh")
	body["speaker"], body["gate"], body["price"] = "Ustadz A", "Utara", 25000
	body["extra_links"] = []map[string]string{{"label": "Peta", "url": "https://example.com/peta"}}
	body["enable_area_quota"], body["ikhwan_capacity"], body["akhwat_capacity"] = true, 25, 15
	status, out := e.call(e.server, http.MethodPost, "/api/v1/events", body, key...)
	if status != http.StatusCreated {
		t.Fatalf("create: %d %v", status, out)
	}
	before := eventData(t, out)
	id := before["id"].(string)

	status, out = e.patch(id, map[string]any{"description_html": `<p>Isi</p><script>alert(1)</script>`, "expected_version": before["version"]}, key...)
	if status != http.StatusOK {
		t.Fatalf("partial update: %d %v", status, out)
	}
	after := eventData(t, out)
	if after["description_html"] != "<p>Isi</p>" {
		t.Errorf("description_html = %q, want it sanitized", after["description_html"])
	}
	for field, value := range before {
		if field == "description_html" || field == "version" {
			continue
		}
		if !reflect.DeepEqual(after[field], value) {
			t.Errorf("unsent %s changed from %v to %v", field, value, after[field])
		}
	}

	if status, out = e.patch(id, map[string]any{"title": "Basi", "expected_version": before["version"]}, key...); status != http.StatusConflict {
		t.Errorf("stale version: %d %v, want 409", status, out)
	}
	if status, out = e.patch(id, map[string]any{"title": "Tanpa versi"}, key...); status != http.StatusOK {
		t.Errorf("no version: %d %v", status, out)
	}
	// The admin rules and messages apply unchanged.
	if status, out = e.patch(id, map[string]any{"capacity": 0}, key...); status != http.StatusBadRequest || out["message"] != "Kuota tidak valid." {
		t.Errorf("invalid capacity: %d %v", status, out)
	}
}

func (e *eventKeyEnv) testAuditNamesTheKey(t *testing.T) {
	id := insertMCPTestEvent(t, e.db, "Sebelum", "draft").String()
	raw := insertMCPTestKey(t, e.db, "Agent Poster", []string{permission.EventsEdit}, nil, e.superID)
	key := []string{middlewares.HeaderAPIKey, raw}
	if status, out := e.patch(id, map[string]any{"title": "Sesudah"}, key...); status != http.StatusOK {
		t.Fatalf("update: %d %v", status, out)
	}
	if status, out := e.patch(id, map[string]any{"title": "Sesudah"}, key...); status != http.StatusOK {
		t.Fatalf("no change: %d %v", status, out)
	}
	if status, out := uploadSiteImage(t, e.server, "/api/v1/events/"+id+"/banner", e.poster, key...); status != http.StatusOK {
		t.Fatalf("upload: %d %v", status, out)
	}
	status, out := e.call(e.server, http.MethodGet, "/api/v1/admin/access-audit?target="+id, nil, "Authorization", "Bearer "+e.superToken)
	rows, _ := out["data"].([]any)
	if status != http.StatusOK || len(rows) != 2 {
		t.Fatalf("audit: %d with %d rows, want one row per change", status, len(rows))
	}
	text := rows[1].(map[string]any)
	if text["action"] != "event.update" || text["api_key_name"] != "Agent Poster" || text["target_label"] != "Sesudah" ||
		!reflect.DeepEqual(text["before"], map[string]any{"title": "Sebelum"}) || !reflect.DeepEqual(text["after"], map[string]any{"title": "Sesudah"}) {
		t.Errorf("text change audited as %v", text)
	}
	image := rows[0].(map[string]any)["after"].(map[string]any)
	if len(image) != 1 || image["banner_file"] == "" {
		t.Errorf("image change audited as %v", image)
	}
}

func (e *eventKeyEnv) testPosterChecks(t *testing.T) {
	id := insertMCPTestEvent(t, e.db, "Poster", "draft").String()
	banner := "/api/v1/events/" + id + "/banner"
	key := []string{middlewares.HeaderAPIKey, e.key(t, e.superID, permission.EventsEdit)}
	super := []string{"Authorization", "Bearer " + e.superToken}
	bomb := slices.Clone(e.poster)
	copy(bomb[16:24], []byte{0, 1, 0, 0, 0, 1, 0, 0}) // 65536 x 65536; the stale checksum is refused too
	cut := e.poster[:len(e.poster)-12]
	for name, raw := range map[string][]byte{
		"bomb": bomb, "cut short": cut, "svg": []byte(`<svg xmlns="http://www.w3.org/2000/svg"/>`),
		"too large": append(slices.Clone(e.poster), make([]byte, 3*1024*1024)...),
	} {
		if status, out := uploadSiteImage(t, e.server, banner, raw, key...); status != http.StatusBadRequest {
			t.Errorf("%s: %d %v, want 400", name, status, out)
		}
	}
	// The panel keeps accepting what it accepted before.
	if status, out := uploadSiteImage(t, e.server, banner, cut, super...); status != http.StatusOK {
		t.Errorf("panel upload: %d %v", status, out)
	}
}

// testPanelSessionUnchanged edits every status with a session that holds
// events.edit but not the new right, through an assignment and globally.
func (e *eventKeyEnv) testPanelSessionUnchanged(t *testing.T) {
	setRole := func(perms ...string) {
		t.Helper()
		if status, out := e.call(e.server, http.MethodPut, "/api/v1/admin/roles/"+e.ownerRole+"/permissions",
			map[string]any{"permissions": perms}, "Authorization", "Bearer "+e.superToken); status != http.StatusOK {
			t.Fatalf("set role: %d %v", status, out)
		}
	}
	session := []string{"Authorization", "Bearer " + e.ownerToken}
	for _, perms := range [][]string{{}, {permission.EventsView, permission.EventsEdit}} {
		setRole(perms...)
		for _, status := range []string{"draft", "published", "closed", "cancelled", "archived"} {
			id := e.ownedEvent(t, status)
			if got, out := e.patch(id, map[string]any{"title": "Dari panel"}, session...); got != http.StatusOK {
				t.Errorf("role %v, %s: %d %v", perms, status, got, out)
			}
			if got, out := uploadSiteImage(t, e.server, "/api/v1/events/"+id+"/banner", e.poster, session...); got != http.StatusOK {
				t.Errorf("role %v, %s image: %d %v", perms, status, got, out)
			}
		}
	}
	setRole(permission.EventsCreate, permission.EventsEdit, permission.EventsEditPublished)
}

func (e *eventKeyEnv) testMCPEventTools(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go func() { _ = e.server.Listener(ln, fiber.ListenConfig{DisableStartupMessage: true}) }()
	t.Cleanup(func() { _ = e.server.Shutdown() })
	endpoint := "http://" + ln.Addr().String() + "/mcp"
	drafts := connectMCPClient(t, endpoint, e.key(t, e.superID, permission.EventsView, permission.EventsEdit))
	full := connectMCPClient(t, endpoint, e.key(t, e.superID, permission.EventsEdit, permission.EventsEditPublished))
	viewer := connectMCPClient(t, endpoint, e.key(t, e.superID, permission.EventsView))

	args := newEventBody("acara-agent")
	delete(args, "status")
	callMCPToolErr(t, viewer, "create_event", args, "403", "events.edit")
	created := callMCPToolOK(t, drafts, "create_event", args)
	id := created["id"].(string)
	if created["status"] != "draft" {
		t.Fatalf("created = %v", created)
	}
	withImage := callMCPToolOK(t, drafts, "upload_event_image", map[string]any{"event_id": id, "image_base64": base64.StdEncoding.EncodeToString(e.poster)})
	if url, _ := withImage["banner_url"].(string); !strings.HasPrefix(url, "/api/v1/media/events/") {
		t.Fatalf("banner_url = %v", withImage["banner_url"])
	}

	// What get_event returns can be sent straight back.
	read := callMCPToolOK(t, drafts, "get_event", map[string]any{"event_id": id})
	echo := map[string]any{"event_id": id, "expected_version": read["version"]}
	for field, value := range read {
		if !slices.Contains([]string{"id", "status", "version", "url", "banner_url"}, field) {
			echo[field] = value
		}
	}
	echoed := callMCPToolOK(t, drafts, "update_event", echo)
	delete(echoed, "version")
	delete(read, "version")
	if !reflect.DeepEqual(echoed, read) {
		got, _ := json.Marshal(echoed)
		t.Errorf("echoing get_event changed the event: %s", got)
	}

	if status, out := e.patch(id, map[string]any{"status": "published"}, "Authorization", "Bearer "+e.superToken); status != http.StatusOK {
		t.Fatalf("publish from the panel: %d %v", status, out)
	}
	change := map[string]any{"event_id": id, "subtitle": "Terbit"}
	callMCPToolErr(t, drafts, "update_event", change, "403", "events.edit_published")
	callMCPToolErr(t, drafts, "delete_event_image", map[string]any{"event_id": id}, "403", "events.edit_published")
	if updated := callMCPToolOK(t, full, "update_event", change); updated["subtitle"] != "Terbit" || updated["status"] != "published" {
		t.Errorf("updated = %v", updated)
	}
	if cleared := callMCPToolOK(t, full, "delete_event_image", map[string]any{"event_id": id}); cleared["banner_url"] != "" {
		t.Errorf("banner_url = %v after delete", cleared["banner_url"])
	}
	callMCPToolErr(t, full, "update_event", map[string]any{"event_id": "019b0000-0000-7000-8000-0000000000ff", "title": "x"}, "403", "tidak ditemukan")
}
