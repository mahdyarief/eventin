package main

import (
	"database/sql"
	"fmt"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"eventin/internal/app"
	"eventin/internal/lib/permission"
	"eventin/internal/middlewares"
)

// eventKeyEnv holds an event owner who reaches only the events they manage,
// and a server with its own upload directory.
type eventKeyEnv struct {
	*apiKeyTestEnv
	superID    uuid.UUID
	ownerID    uuid.UUID
	ownerToken string
	ownerRole  string
	poster     []byte
}

func testEventKeyWrites(t *testing.T, application *app.Application, db *sql.DB, superToken string) {
	t.Helper()
	isolated := *application
	isolated.Config.App.UploadDir = t.TempDir()
	server, err := newServer(&isolated)
	if err != nil {
		t.Fatal(err)
	}
	env := &eventKeyEnv{
		apiKeyTestEnv: &apiKeyTestEnv{t: t, application: &isolated, db: db, server: server, superToken: superToken},
		poster:        testLogoPNG(t),
	}
	if err := db.QueryRowContext(t.Context(), `SELECT id FROM users WHERE role_id = $1`, permission.RoleSuperUserID).Scan(&env.superID); err != nil {
		t.Fatal(err)
	}
	status, out := env.call(server, http.MethodPost, "/api/v1/admin/roles", map[string]any{
		"key": "event_key_owner", "name": "Event Key Owner",
		"permissions": []string{permission.EventsCreate, permission.EventsEdit, permission.EventsEditPublished},
	}, "Authorization", "Bearer "+superToken)
	if status != http.StatusCreated {
		t.Fatalf("create role: %d %v", status, out)
	}
	env.ownerRole = eventData(t, out)["id"].(string)
	env.ownerID, env.ownerToken = env.createVerifiedUser("Event Owner", "eventowner@example.com", "eventowner-pass-1", uuid.MustParse(env.ownerRole))

	env.testRightsMatrix(t)
	env.testStatusIsOutOfReach(t)
	env.testPublishRace(t)
	env.testPartialUpdateAndVersion(t)
	env.testAuditNamesTheKey(t)
	env.testPosterChecks(t)
	env.testPanelSessionUnchanged(t)
	env.testMCPEventTools(t)
	env.testUnstorableValues(t)
	env.testIdempotencyPerKey(t)
	env.testCreatorLosesRights(t) // last: it strips the owner's role
}

func eventData(t *testing.T, out map[string]any) map[string]any {
	t.Helper()
	data, ok := out["data"].(map[string]any)
	if !ok {
		t.Fatalf("no data in %v", out)
	}
	return data
}

func (e *eventKeyEnv) key(t *testing.T, creator uuid.UUID, scopes ...string) string {
	t.Helper()
	return insertMCPTestKey(t, e.db, "event-key", scopes, nil, creator)
}

// ownedEvent is an event the owner manages.
func (e *eventKeyEnv) ownedEvent(t *testing.T, status string) string {
	t.Helper()
	id := insertMCPTestEvent(t, e.db, "Acara "+status, status)
	if _, err := e.db.ExecContext(t.Context(), `INSERT INTO event_staff (event_id, user_id, role) VALUES ($1, $2, 'manager')`, id, e.ownerID); err != nil {
		t.Fatal(err)
	}
	return id.String()
}

func (e *eventKeyEnv) patch(id string, body map[string]any, headers ...string) (int, map[string]any) {
	return e.call(e.server, http.MethodPatch, "/api/v1/events/"+id, body, headers...)
}

func (e *eventKeyEnv) column(t *testing.T, id, column string) string {
	t.Helper()
	var value string
	if err := e.db.QueryRowContext(t.Context(), `SELECT `+column+`::text FROM events WHERE id = $1`, id).Scan(&value); err != nil {
		t.Fatal(err)
	}
	return value
}

func (e *eventKeyEnv) testRightsMatrix(t *testing.T) {
	const view, edit, published = permission.EventsView, permission.EventsEdit, permission.EventsEditPublished
	for _, rights := range []struct {
		name    string
		scopes  []string
		allowed map[string]bool
		refusal string // for an event the owner manages
	}{
		{"no right", []string{view}, nil, "forbidden"},
		{"published right alone", []string{published}, nil, "forbidden"},
		{"draft right", []string{edit}, map[string]bool{"draft": true}, published},
		{"draft and published rights", []string{edit, published},
			map[string]bool{"draft": true, "published": true, "closed": true, "cancelled": true, "archived": true}, ""},
	} {
		for _, target := range []string{"draft", "published", "closed", "cancelled", "archived", "other"} {
			t.Run(rights.name+"/"+target, func(t *testing.T) {
				id, refusal := "", rights.refusal
				if target == "other" {
					id = insertMCPTestEvent(t, e.db, "Acara orang lain", "draft").String()
				} else {
					id = e.ownedEvent(t, target)
				}
				if target == "other" && refusal != "forbidden" {
					refusal = "di luar jangkauan"
				}
				key := []string{middlewares.HeaderAPIKey, e.key(t, e.ownerID, rights.scopes...)}
				banner := "/api/v1/events/" + id + "/banner"
				want := http.StatusForbidden
				if rights.allowed[target] {
					want = http.StatusOK
				}
				check := func(action string, status int, out map[string]any) {
					t.Helper()
					if status != want {
						t.Errorf("%s: %d %v, want %d", action, status, out, want)
					}
					if message, _ := out["message"].(string); want == http.StatusForbidden && !strings.Contains(message, refusal) {
						t.Errorf("%s: message %q does not say %q", action, message, refusal)
					}
				}

				status, out := e.patch(id, map[string]any{"title": "Diubah"}, key...)
				check("update", status, out)
				status, out = uploadSiteImage(t, e.server, banner, e.poster, key...)
				check("upload", status, out)
				if hasBanner := e.column(t, id, "banner_file") != ""; hasBanner != (want == http.StatusOK) {
					t.Errorf("banner stored = %v after %d", hasBanner, status)
				}
				status, out = e.call(e.server, http.MethodDelete, banner, nil, key...)
				check("delete image", status, out)
				if changed := e.column(t, id, "title") == "Diubah"; changed != (want == http.StatusOK) {
					t.Errorf("title changed = %v", changed)
				}
				if target != "other" && e.column(t, id, "status") != target {
					t.Errorf("status became %q", e.column(t, id, "status"))
				}
			})
		}
	}
	if left, err := os.ReadDir(e.application.Config.App.UploadDir + "/events"); err != nil || len(left) != 0 {
		t.Errorf("refused or deleted posters left files: %v, %v", left, err)
	}
}

func (e *eventKeyEnv) testStatusIsOutOfReach(t *testing.T) {
	key := []string{middlewares.HeaderAPIKey, e.key(t, e.superID, permission.EventsEdit, permission.EventsEditPublished)}
	for from, targets := range map[string][]string{
		"draft":     {"published", "closed", "cancelled", "archived"},
		"published": {"draft", "closed", "cancelled", "archived"},
	} {
		id := insertMCPTestEvent(t, e.db, "Status tetap", from).String()
		for _, to := range targets {
			if status, out := e.patch(id, map[string]any{"title": "x", "STATUS": to}, key...); status < 400 || status >= 500 {
				t.Errorf("%s to %s: %d %v", from, to, status, out)
			}
		}
		if got := e.column(t, id, "status||title"); got != from+"Status tetap" {
			t.Errorf("event became %q", got)
		}
	}
	event := newEventBody("status-kunci")
	event["status"] = "published"
	if status, out := e.call(e.server, http.MethodPost, "/api/v1/events", event, key...); status != http.StatusForbidden {
		t.Errorf("create published: %d %v", status, out)
	}
	// Lifecycle routes do not take keys at all.
	id := insertMCPTestEvent(t, e.db, "Siklus", "published").String()
	for _, route := range []string{"POST /cancel", "POST /archive", "DELETE "} {
		method, suffix, _ := strings.Cut(route, " ")
		if status, _ := e.call(e.server, method, "/api/v1/events/"+id+suffix, nil, key...); status != http.StatusUnauthorized {
			t.Errorf("%s: %d, want 401", route, status)
		}
	}
}

func newEventBody(slug string) map[string]any {
	now := time.Now()
	return map[string]any{
		"slug": slug, "title": "Kajian Kunci", "location": "Aula", "timezone": "Asia/Jakarta", "status": "draft", "capacity": 40,
		"starts_at": now.Add(72 * time.Hour), "registration_opens_at": now, "registration_closes_at": now.Add(48 * time.Hour),
	}
}

// testPublishRace publishes an event after the key's request has read it as a
// draft and while it waits for the row lock.
func (e *eventKeyEnv) testPublishRace(t *testing.T) {
	for _, tc := range []struct {
		name   string
		scopes []string
		upload bool
		want   int
	}{
		{"draft right, text", []string{permission.EventsEdit}, false, http.StatusForbidden},
		{"draft right, image", []string{permission.EventsEdit}, true, http.StatusForbidden},
		// The stale request still carries status draft, so it must not unpublish.
		{"both rights, text", []string{permission.EventsEdit, permission.EventsEditPublished}, false, http.StatusConflict},
	} {
		t.Run("race/"+tc.name, func(t *testing.T) {
			id := insertMCPTestEvent(t, e.db, "Balapan", "draft").String()
			key := []string{middlewares.HeaderAPIKey, e.key(t, e.superID, tc.scopes...)}
			tx, err := e.db.BeginTx(t.Context(), nil)
			if err != nil {
				t.Fatal(err)
			}
			defer tx.Rollback()
			if _, err := tx.ExecContext(t.Context(), `UPDATE events SET status = 'published' WHERE id = $1`, id); err != nil {
				t.Fatal(err)
			}
			answer := make(chan int, 1)
			go func() {
				if tc.upload {
					status, _ := uploadSiteImage(t, e.server, "/api/v1/events/"+id+"/banner", e.poster, key...)
					answer <- status
					return
				}
				status, _ := e.patch(id, map[string]any{"title": "Terlambat"}, key...)
				answer <- status
			}()
			e.waitForRowLock(t)
			if err := tx.Commit(); err != nil {
				t.Fatal(err)
			}
			if got := <-answer; got != tc.want {
				t.Errorf("status = %d, want %d", got, tc.want)
			}
			if got := e.column(t, id, "status||title||banner_file"); got != "publishedBalapan" {
				t.Errorf("event became %q", got)
			}
		})
	}
}

func (e *eventKeyEnv) waitForRowLock(t *testing.T) {
	t.Helper()
	for range 200 {
		var waiting bool
		err := e.db.QueryRowContext(t.Context(), `SELECT EXISTS (SELECT 1 FROM pg_stat_activity
			WHERE datname = current_database() AND wait_event_type = 'Lock' AND query LIKE '%FROM events WHERE id=$1 FOR UPDATE')`).Scan(&waiting)
		if err != nil {
			t.Fatal(err)
		}
		if waiting {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("the key's request never waited for the row lock")
}

func (e *eventKeyEnv) testCreatorLosesRights(t *testing.T) {
	draft, live := e.ownedEvent(t, "draft"), e.ownedEvent(t, "published")
	key := []string{middlewares.HeaderAPIKey, e.key(t, e.ownerID, permission.EventsEdit, permission.EventsEditPublished)}
	for i, step := range []struct {
		left                []string
		create, draft, live int
	}{
		{[]string{permission.EventsCreate, permission.EventsEdit, permission.EventsEditPublished}, 201, 200, 200},
		{[]string{permission.EventsEdit}, 403, 200, 403},
		{[]string{permission.EventsCreate, permission.EventsEditPublished}, 403, 403, 403},
	} {
		if status, out := e.call(e.server, http.MethodPut, "/api/v1/admin/roles/"+e.ownerRole+"/permissions",
			map[string]any{"permissions": step.left}, "Authorization", "Bearer "+e.superToken); status != http.StatusOK {
			t.Fatalf("set role: %d %v", status, out)
		}
		title := map[string]any{"title": fmt.Sprint("Langkah ", i)}
		created, _ := e.call(e.server, http.MethodPost, "/api/v1/events", newEventBody(fmt.Sprint("hak-pembuat-", i)), key...)
		onDraft, _ := e.patch(draft, title, key...)
		onLive, _ := e.patch(live, title, key...)
		if created != step.create || onDraft != step.draft || onLive != step.live {
			t.Errorf("creator holds %v: create %d, draft %d, live %d; want %+v", step.left, created, onDraft, onLive, step)
		}
	}
}
