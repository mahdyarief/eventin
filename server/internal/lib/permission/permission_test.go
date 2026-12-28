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
