package handlers

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"eventin/internal/lib"
	"eventin/internal/lib/permission"
)

func TestCanInEvent(t *testing.T) {
	member := permission.Access{}
	editor := permission.Access{Perms: permission.NewSet(permission.MasterManage)}
	admin := permission.Access{Perms: permission.NewSet(permission.EventsView, permission.EventsPublish)}
	super := permission.Access{IsSuperuser: true}
	cases := []struct {
		name      string
		access    permission.Access
		staffRole string
		perm      string
		want      bool
	}{
		{"unassigned member", member, "", permission.EventsView, false},
		{"global editor has no event access", editor, "", permission.EventsView, false},
		{"staff scans", member, permission.EventRoleStaff, permission.CheckinScan, true},
		{"staff cannot manage attendees", member, permission.EventRoleStaff, permission.AttendeesManage, false},
		{"manager edits", editor, permission.EventRoleManager, permission.EventsEdit, true},
		{"manager cannot publish", member, permission.EventRoleManager, permission.EventsPublish, false},
		{"global publish", admin, "", permission.EventsPublish, true},
		{"global grant is not a staff grant", admin, "", permission.AttendeesManage, false},
		{"superuser", super, "", permission.MaterialsPolicy, true},
	}
	for _, tc := range cases {
		if got := canInEvent(tc.access, tc.staffRole, tc.perm); got != tc.want {
			t.Errorf("%s: canInEvent = %v, want %v", tc.name, got, tc.want)
		}
	}
	if seesAllEvents(editor) || !seesAllEvents(admin) || !seesAllEvents(super) {
		t.Error("only global events.view reaches every event")
	}
}

func TestCanInEventRespectsKeyScope(t *testing.T) {
	// Session access (Scope == nil) keeps full event_staff access.
	sessionMember := permission.Access{}
	if !canInEvent(sessionMember, permission.EventRoleManager, permission.EventsEdit) {
		t.Fatal("session event manager must be allowed to edit event")
	}

	// API key with only events.view belonging to an event manager must NOT
	// inherit events.edit from event_staff.
	manager := permission.Access{Perms: permission.NewSet(permission.EventsView)}
	viewKey := manager.Restrict([]string{permission.EventsView})
	if !canInEvent(viewKey, permission.EventRoleManager, permission.EventsView) {
		t.Fatal("events.view key must allow events.view for event manager")
	}
	if canInEvent(viewKey, permission.EventRoleManager, permission.EventsEdit) {
		t.Fatal("events.view key must not allow events.edit via event_staff manager role")
	}
	if canInEvent(viewKey, permission.EventRoleManager, permission.AttendeesView) {
		t.Fatal("events.view key must not allow attendees.view via event_staff manager role")
	}

	// Empty key scope denies everything even for an event manager.
	emptyKey := manager.Restrict(nil)
	if canInEvent(emptyKey, permission.EventRoleManager, permission.EventsView) {
		t.Fatal("empty-scope key must deny events.view")
	}
}

func TestAuditMetaIncludesAPIKeyID(t *testing.T) {
	uid := uuid.New()
	keyID := uuid.New()

	app := fiber.New()
	app.Get("/with-key", func(c fiber.Ctx) error {
		lib.ContextSetUID(c, uid)
		lib.ContextSetAPIKeyID(c, keyID)
		meta, err := auditMeta(c)
		if err != nil {
			return err
		}
		if meta.ActorID != uid || meta.APIKeyID == nil || *meta.APIKeyID != keyID {
			t.Errorf("auditMeta with key = %+v, want ActorID=%s APIKeyID=%s", meta, uid, keyID)
		}
		return c.SendStatus(fiber.StatusOK)
	})
	app.Get("/session", func(c fiber.Ctx) error {
		lib.ContextSetUID(c, uid)
		meta, err := auditMeta(c)
		if err != nil {
			return err
		}
		if meta.ActorID != uid || meta.APIKeyID != nil {
			t.Errorf("auditMeta without key = %+v, want ActorID=%s APIKeyID=nil", meta, uid)
		}
		return c.SendStatus(fiber.StatusOK)
	})

	for _, path := range []string{"/with-key", "/session"} {
		resp, err := app.Test(httptest.NewRequest(http.MethodGet, path, nil))
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("%s returned %d", path, resp.StatusCode)
		}
	}
}
