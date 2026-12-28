package permission

import (
	"errors"
	"slices"
	"testing"

	"github.com/google/uuid"
)

var (
	superRole  = Role{ID: RoleSuperUserID, Key: "super_user", IsSystem: true, IsSuperuser: true}
	adminRole  = Role{ID: RoleAdminID, Key: "admin", IsSystem: true, Perms: NewSet(UsersView, UsersManage, EventsView, EventsDelete)}
	memberRole = Role{ID: RoleMemberID, Key: "member", IsSystem: true, Perms: NewSet()}
	customRole = Role{ID: uuid.New(), Key: "kurator", Perms: NewSet(EventsView)}
)

func superActor() Access { return Access{UserID: uuid.New(), IsSuperuser: true} }

func adminActor() Access {
	return Access{UserID: uuid.New(), RoleID: RoleAdminID, Perms: adminRole.Perms}
}

func wantErr(t *testing.T, name string, got, want error) {
	t.Helper()
	if !errors.Is(got, want) {
		t.Errorf("%s: err = %v, want %v", name, got, want)
	}
}

func TestCanGrantRefusesEscalationAndUnknownKeys(t *testing.T) {
	admin := adminActor()
	wantErr(t, "held keys", CanGrant(admin, EventsView, UsersManage), nil)
	wantErr(t, "key not held", CanGrant(admin, RolesManage), ErrEscalation)
	wantErr(t, "unknown key", CanGrant(admin, "events.everything"), ErrUnknownKey)
	wantErr(t, "super user holds all", CanGrant(superActor(), AllKeys()...), nil)
}

func TestCanAssignRole(t *testing.T) {
	admin, target := adminActor(), uuid.New()
	editor := Role{ID: RoleEditorID, Key: "editor", IsSystem: true, Perms: NewSet(MasterManage)}

	cases := []struct {
		name     string
		actor    Access
		target   uuid.UUID
		from, to Role
		want     error
	}{
		{"admin promotes member to a role within reach", admin, target, memberRole, customRole, nil},
		{"admin cannot assign a role above its own", admin, target, memberRole, editor, ErrEscalation},
		{"admin cannot make a super user", admin, target, memberRole, superRole, ErrSuperuserOnly},
		{"admin cannot demote a super user", admin, target, superRole, memberRole, ErrSuperuserOnly},
		{"admin cannot touch a user above its reach", admin, target, editor, memberRole, ErrEscalation},
		{"nobody changes their own role", admin, admin.UserID, memberRole, customRole, ErrSelfChange},
		{"super user demotes another super user", superActor(), target, superRole, memberRole, nil},
		{"super user assigns any role", superActor(), target, memberRole, superRole, nil},
	}
	for _, tc := range cases {
		wantErr(t, tc.name, CanAssignRole(tc.actor, tc.target, tc.from, tc.to), tc.want)
	}

	super := superActor()
	wantErr(t, "super user changing itself", CanAssignRole(super, super.UserID, superRole, memberRole), ErrSelfChange)
}

func TestCanChangeUserGuardsDisable(t *testing.T) {
	admin := adminActor()
	wantErr(t, "disable self", CanChangeUser(admin, admin.UserID, adminRole), ErrSelfChange)
	wantErr(t, "admin disables super user", CanChangeUser(admin, uuid.New(), superRole), ErrSuperuserOnly)
	wantErr(t, "admin disables member", CanChangeUser(admin, uuid.New(), memberRole), nil)
	wantErr(t, "super user disables super user", CanChangeUser(superActor(), uuid.New(), superRole), nil)
}

func TestKeepsActiveSuperuser(t *testing.T) {
	wantErr(t, "last one demoted", KeepsActiveSuperuser(1, true), ErrLastSuperuser)
	wantErr(t, "none left already", KeepsActiveSuperuser(0, true), ErrLastSuperuser)
	wantErr(t, "another remains", KeepsActiveSuperuser(2, true), nil)
	wantErr(t, "no super user lost", KeepsActiveSuperuser(1, false), nil)
}

func TestCanEditRole(t *testing.T) {
	admin := adminActor()
	wantErr(t, "admin edits custom role", CanEditRole(admin, customRole, "kurator_baru"), nil)
	wantErr(t, "admin edits system role", CanEditRole(admin, adminRole, ""), ErrSuperuserOnly)
	wantErr(t, "super user renames system role", CanEditRole(superActor(), adminRole, ""), nil)
	wantErr(t, "same system key is fine", CanEditRole(superActor(), adminRole, "admin"), nil)
	wantErr(t, "system key is immutable", CanEditRole(superActor(), adminRole, "administrator"), ErrSystemRoleKey)
}

func TestCanSetPermissions(t *testing.T) {
	admin := Access{UserID: uuid.New(), Perms: NewSet(RolesManage, EventsView, EventsEdit)}
	role := Role{ID: uuid.New(), Key: "kurator", Perms: NewSet(EventsView, EventsDelete)}

	wantErr(t, "super user matrix is read-only", CanSetPermissions(superActor(), superRole, NewSet()), ErrSuperuserMatrix)
	wantErr(t, "system role needs a super user", CanSetPermissions(admin, adminRole, adminRole.Perms), ErrSuperuserOnly)
	wantErr(t, "add a held key", CanSetPermissions(admin, role, NewSet(EventsView, EventsEdit, EventsDelete)), nil)
	wantErr(t, "add a key not held", CanSetPermissions(admin, role, NewSet(EventsView, EventsDelete, UsersManage)), ErrEscalation)
	wantErr(t, "remove a key not held", CanSetPermissions(admin, role, NewSet(EventsView)), ErrEscalation)
	wantErr(t, "unknown key", CanSetPermissions(admin, role, NewSet(EventsView, EventsDelete, "nope")), ErrUnknownKey)
	wantErr(t, "super user edits system matrix", CanSetPermissions(superActor(), adminRole, NewSet()), nil)
}

func TestCanDeleteRole(t *testing.T) {
	wantErr(t, "system role", CanDeleteRole(memberRole, 0), ErrSystemRoleFixed)
	wantErr(t, "role in use", CanDeleteRole(customRole, 3), ErrRoleInUse)
	wantErr(t, "unused custom role", CanDeleteRole(customRole, 0), nil)
}

func TestDiff(t *testing.T) {
	got := Diff(NewSet("a", "b", "c"), NewSet("b", "c", "d"))
	if !slices.Equal(got, []string{"a", "d"}) {
		t.Fatalf("Diff = %v", got)
	}
}
