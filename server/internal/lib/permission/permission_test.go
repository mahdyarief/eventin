package permission

import (
	"regexp"
	"slices"
	"testing"
)

func TestCatalogKeysAreUniqueAndWellFormed(t *testing.T) {
	pattern := regexp.MustCompile(`^[a-z]+\.[a-z_]+$`)
	seen := Set{}
	for _, d := range Catalog {
		if !pattern.MatchString(d.Key) || d.Module == "" || d.Label == "" {
			t.Errorf("bad definition %+v", d)
		}
		if seen.Has(d.Key) {
			t.Errorf("duplicate key %q", d.Key)
		}
		seen[d.Key] = struct{}{}
	}
}

func TestEventStaffPermsStayInsideCatalog(t *testing.T) {
	catalog := NewSet(AllKeys()...)
	for role, perms := range eventStaffPerms {
		for k := range perms {
			if !catalog.Has(k) {
				t.Errorf("%s grants unknown %q", role, k)
			}
		}
	}
	if EventStaffPerms("owner").Has(EventsView) {
		t.Error("unknown event role must grant nothing")
	}
	staff := EventStaffPerms(EventRoleStaff)
	if !staff.Has(CheckinScan) || staff.Has(AttendeesManage) {
		t.Errorf("staff perms = %v", staff.Keys())
	}
	if !EventStaffPerms(EventRoleManager).Has(EventsStaff) {
		t.Error("manager must manage event staff")
	}
}

func TestAccess(t *testing.T) {
	member := Access{}
	if member.Has(EventsView) || !member.HasAll() || len(member.Keys()) != 0 {
		t.Errorf("empty access must hold nothing, keys=%v", member.Keys())
	}

	editor := Access{Perms: NewSet(MasterManage, CommsTemplates)}
	if !editor.HasAll(MasterManage, CommsTemplates) || editor.HasAll(MasterManage, EventsView) {
		t.Error("editor HasAll mismatch")
	}
	if got := editor.Keys(); !slices.Equal(got, []string{CommsTemplates, MasterManage}) {
		t.Errorf("editor keys = %v", got)
	}

	super := Access{IsSuperuser: true}
	if !super.Has(RolesManage) || len(super.Keys()) != len(Catalog) {
		t.Errorf("superuser must hold the whole catalog, got %d", len(super.Keys()))
	}
}

func TestKeyScopesExcludeSettingsManage(t *testing.T) {
	want := []string{EventsView, EventsEdit, EventsEditPublished, StorefrontEdit, StorefrontPublish}
	if !slices.Equal(KeyScopes, want) {
		t.Fatalf("KeyScopes = %v, want %v", KeyScopes, want)
	}
	catalog := NewSet(AllKeys()...)
	for _, k := range KeyScopes {
		if k == SettingsManage {
			t.Fatal("settings.manage must never be an API key scope")
		}
		if !catalog.Has(k) {
			t.Errorf("KeyScopes contains unknown key %q", k)
		}
	}
}

func TestAccessRestrictAndInScope(t *testing.T) {
	super := Access{IsSuperuser: true}
	if !super.InScope(EventsEdit) {
		t.Fatal("non-key access (Scope == nil) must be in scope for every permission")
	}

	// Superuser is expanded to the catalog first, intersected with scopes, and
	// IsSuperuser is always cleared.
	scoped := super.Restrict([]string{EventsView, "not.in.catalog"})
	if scoped.IsSuperuser {
		t.Fatal("Restrict must clear IsSuperuser")
	}
	if !scoped.Has(EventsView) || scoped.Has(EventsEdit) || scoped.Has("not.in.catalog") {
		t.Fatalf("restricted superuser perms = %v, want [%s]", scoped.Keys(), EventsView)
	}
	if !scoped.InScope(EventsView) || scoped.InScope(EventsEdit) {
		t.Fatalf("restricted superuser InScope mismatch: scope=%v", scoped.Scope.Keys())
	}

	// Original creator perms are not mutated, and revoked creator perms drop out.
	creator := Access{Perms: NewSet(EventsView, EventsEdit)}
	keyAccess := creator.Restrict([]string{EventsView, AttendeesView})
	if !slices.Equal(keyAccess.Keys(), []string{EventsView}) {
		t.Fatalf("intersection perms = %v, want [%s]", keyAccess.Keys(), EventsView)
	}
	if !creator.Has(EventsEdit) {
		t.Fatal("Restrict must not mutate original Access.Perms")
	}

	// An edit key keeps its creator's reach and may create drafts only while the
	// creator may; the right to edit published events is never implied.
	editKey := Access{Perms: NewSet(EventsView, EventsEdit, EventsCreate, EventsEditPublished)}.Restrict([]string{EventsEdit})
	if !slices.Equal(editKey.Keys(), []string{EventsCreate, EventsEdit}) || !editKey.ReachesAllEvents {
		t.Fatalf("edit key = %v, reach %v", editKey.Keys(), editKey.ReachesAllEvents)
	}
	limited := Access{Perms: NewSet(EventsEdit)}.Restrict([]string{EventsEdit})
	if limited.Has(EventsCreate) || limited.ReachesAllEvents {
		t.Fatalf("limited edit key = %v, reach %v", limited.Keys(), limited.ReachesAllEvents)
	}

	// Empty scopes produce a non-nil Scope set that allows nothing.
	empty := creator.Restrict(nil)
	if empty.Scope == nil || empty.InScope(EventsView) || len(empty.Keys()) != 0 {
		t.Fatalf("empty Restrict must deny everything, scope=%v keys=%v", empty.Scope, empty.Keys())
	}
}
