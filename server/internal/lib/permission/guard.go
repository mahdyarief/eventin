package permission

import (
	"github.com/google/uuid"

	"eventin/internal/lib/apperr"
)

// The access-management rules (plan §2.4) live here as pure functions so the
// repository can apply them inside its transaction and tests can cover them
// without a database.

var (
	ErrEscalation      = apperr.New(apperr.KindForbidden, "Anda tidak dapat mengelola izin yang tidak Anda miliki.")
	ErrSuperuserOnly   = apperr.New(apperr.KindForbidden, "Hanya super user yang dapat mengelola peran super user atau peran sistem.")
	ErrSelfChange      = apperr.New(apperr.KindForbidden, "Anda tidak dapat mengubah peran atau status akun sendiri.")
	ErrLastSuperuser   = apperr.New(apperr.KindConflict, "Harus tersisa minimal satu super user aktif.")
	ErrSystemRoleKey   = apperr.New(apperr.KindConflict, "Kunci peran sistem tidak dapat diubah.")
	ErrSystemRoleFixed = apperr.New(apperr.KindConflict, "Peran sistem tidak dapat dihapus.")
	ErrSuperuserMatrix = apperr.New(apperr.KindConflict, "Izin peran super user tidak dapat diubah.")
	ErrRoleInUse       = apperr.New(apperr.KindConflict, "Peran masih dipakai pengguna; pindahkan mereka ke peran lain terlebih dahulu.")
	ErrUnknownKey      = apperr.New(apperr.KindBadRequest, "Izin tidak dikenal.")
)

// Role is what the rules need to know about a role.
type Role struct {
	ID          uuid.UUID
	Key         string
	IsSystem    bool
	IsSuperuser bool
	Perms       Set
}

// CanGrant refuses keys the catalog does not know or the actor does not hold.
func CanGrant(actor Access, keys ...string) error {
	known := NewSet(AllKeys()...)
	for _, k := range keys {
		if !known.Has(k) {
			return ErrUnknownKey
		}
		if !actor.Has(k) {
			return ErrEscalation
		}
	}
	return nil
}

// CanManageUserWith refuses an actor acting on a user who holds, or would
// hold, role but whose role exceeds the actor's own permissions; only a
// super user may touch super users.
func CanManageUserWith(actor Access, role Role) error {
	if role.IsSuperuser && !actor.IsSuperuser {
		return ErrSuperuserOnly
	}
	return CanGrant(actor, role.Perms.Keys()...)
}

// CanChangeUser applies the rules shared by a role change and a disable:
// nobody changes themselves, and the target's current role must be within
// the actor's reach.
func CanChangeUser(actor Access, targetID uuid.UUID, current Role) error {
	if actor.UserID == targetID {
		return ErrSelfChange
	}
	return CanManageUserWith(actor, current)
}

// CanAssignRole checks moving a user from one role to another.
func CanAssignRole(actor Access, targetID uuid.UUID, from, to Role) error {
	if err := CanChangeUser(actor, targetID, from); err != nil {
		return err
	}
	return CanManageUserWith(actor, to)
}

// KeepsActiveSuperuser refuses a change that leaves no active super user.
// activeSuperusers counts them before the change; losesOne says whether the
// change demotes or disables one of them.
func KeepsActiveSuperuser(activeSuperusers int, losesOne bool) error {
	if losesOne && activeSuperusers <= 1 {
		return ErrLastSuperuser
	}
	return nil
}

// CanEditRole guards a role's name, description and key: system roles are
// for super users only, and their key never changes.
func CanEditRole(actor Access, role Role, newKey string) error {
	if role.IsSystem && !actor.IsSuperuser {
		return ErrSuperuserOnly
	}
	if role.IsSystem && newKey != "" && newKey != role.Key {
		return ErrSystemRoleKey
	}
	return nil
}

// CanSetPermissions guards replacing a role's matrix: the super user role is
// read-only, system roles are for super users only, and every key added or
// removed must be one the actor holds.
func CanSetPermissions(actor Access, role Role, next Set) error {
	if role.IsSuperuser {
		return ErrSuperuserMatrix
	}
	if err := CanEditRole(actor, role, ""); err != nil {
		return err
	}
	return CanGrant(actor, Diff(role.Perms, next)...)
}

// CanDeleteRole refuses deleting a system role or one still assigned.
func CanDeleteRole(role Role, userCount int) error {
	if role.IsSystem {
		return ErrSystemRoleFixed
	}
	if userCount > 0 {
		return ErrRoleInUse
	}
	return nil
}

// Diff returns the keys in exactly one of a and b, sorted.
func Diff(a, b Set) []string {
	out := NewSet()
	for k := range a {
		if !b.Has(k) {
			out[k] = struct{}{}
		}
	}
	for k := range b {
		if !a.Has(k) {
			out[k] = struct{}{}
		}
	}
	return out.Keys()
}
