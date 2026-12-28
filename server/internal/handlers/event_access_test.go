package handlers

import (
	"testing"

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
