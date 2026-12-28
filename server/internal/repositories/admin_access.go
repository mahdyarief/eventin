package repositories

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/google/uuid"
	"github.com/lib/pq"

	"eventin/internal/lib/permission"
	"eventin/internal/models"
)

// User statuses accepted by the user list filter.
const (
	UserStatusActive   = "active"
	UserStatusDisabled = "disabled"
)

// UserFilter narrows the access-management user list.
type UserFilter struct {
	Search  string
	RoleKey string
	Status  string
	Offset  int
	Limit   int
}

const adminUsersFrom = "users u JOIN roles r ON r.id = u.role_id"

func adminUserWhere(f UserFilter) *whereBuilder {
	w := newWhere("true")
	w.search(f.Search, "u.name", "u.email")
	if f.RoleKey != "" {
		w.add("r.key = $%d", f.RoleKey)
	}
	switch f.Status {
	case UserStatusActive:
		w.conds = append(w.conds, "u.disabled_at IS NULL")
	case UserStatusDisabled:
		w.conds = append(w.conds, "u.disabled_at IS NOT NULL")
	}
	return w
}

// ListUsers returns one page of users with their role and how many events
// they are assigned to, plus the total matching the filter.
func (r *AccessRepository) ListUsers(ctx context.Context, f UserFilter) ([]models.AdminUser, int64, error) {
	w := adminUserWhere(f)
	total, err := r.countRows(ctx, adminUsersFrom, w)
	if err != nil {
		return nil, 0, err
	}

	where, args, limit, offset := w.page(ListParams{Offset: f.Offset, Limit: f.Limit})
	rows, err := r.queryContext(ctx, fmt.Sprintf(`
		SELECT u.id, u.name, u.email, u.image, r.id, r.key, r.name, r.is_superuser, u.disabled_at,
		       (SELECT count(*) FROM event_staff es WHERE es.user_id = u.id), u.created_at
		FROM %s
		WHERE %s
		ORDER BY u.name, u.id
		LIMIT $%d OFFSET $%d`, adminUsersFrom, where, limit, offset), args...)
	if err != nil {
		return nil, 0, err
	}
	users, err := collectRows(rows, func(s rowScanner) (models.AdminUser, error) {
		var u models.AdminUser
		err := s.Scan(&u.ID, &u.Name, &u.Email, &u.Image, &u.RoleID, &u.RoleKey, &u.RoleName,
			&u.IsSuperuser, &u.DisabledAt, &u.EventAssignments, &u.CreatedAt)
		return u, err
	})
	return users, total, err
}

// UserChange is a partial update of a user's access; nil fields stay.
type UserChange struct {
	RoleID   *uuid.UUID
	Disabled *bool
}

// userAccessSnapshot is what the audit log records for a user change.
type userAccessSnapshot struct {
	RoleID   uuid.UUID `json:"role_id,omitempty"`
	RoleKey  string    `json:"role_key,omitempty"`
	Disabled *bool     `json:"disabled,omitempty"`
}

// UpdateUser changes a user's role and/or disabled state under the plan §2.4
// rules, auditing each change in the same transaction. newlyDisabled tells
// the caller to revoke the user's sessions.
func (r *AccessRepository) UpdateUser(ctx context.Context, actor permission.Access, meta AuditMeta, targetID uuid.UUID, ch UserChange) (newlyDisabled bool, err error) {
	err = r.inTx(ctx, func(tx *sql.Tx) error {
		// Lock the active super users before the target, always in this
		// order, so concurrent changes queue instead of each removing "the
		// other" last super user.
		activeSuperusers, err := lockActiveSuperusers(ctx, tx)
		if err != nil {
			return err
		}

		var currentRoleID uuid.UUID
		var disabled bool
		err = tx.QueryRowContext(ctx, `SELECT role_id, disabled_at IS NOT NULL FROM users WHERE id = $1 FOR UPDATE`,
			targetID).Scan(&currentRoleID, &disabled)
		if err != nil {
			return translateNotFound("users", err)
		}

		from, to, err := rolesForChange(ctx, tx, actor, targetID, currentRoleID, ch.RoleID)
		if err != nil {
			return err
		}
		nextDisabled := disabled
		if ch.Disabled != nil {
			nextDisabled = *ch.Disabled
		}

		wasActiveSuperuser := from.IsSuperuser && !disabled
		staysActiveSuperuser := to.IsSuperuser && !nextDisabled
		if err := permission.KeepsActiveSuperuser(activeSuperusers, wasActiveSuperuser && !staysActiveSuperuser); err != nil {
			return err
		}

		if err := applyRoleChange(ctx, tx, meta, targetID, from, to); err != nil {
			return err
		}
		if err := applyDisabledChange(ctx, tx, meta, targetID, disabled, nextDisabled); err != nil {
			return err
		}
		newlyDisabled = nextDisabled && !disabled
		return nil
	})
	if err == nil {
		r.Invalidate(targetID)
	}
	return newlyDisabled, err
}

// lockActiveSuperusers locks every active super user in id order and
// returns how many there are.
func lockActiveSuperusers(ctx context.Context, tx *sql.Tx) (int, error) {
	var n int
	err := tx.QueryRowContext(ctx, `
		SELECT count(*) FROM (
			SELECT id FROM users WHERE role_id = $1 AND disabled_at IS NULL ORDER BY id FOR UPDATE
		) s`, permission.RoleSuperUserID).Scan(&n)
	return n, err
}

// rolesForChange loads the target's current and next role and checks the
// actor may make the change; without a role change both are the current.
func rolesForChange(ctx context.Context, tx *sql.Tx, actor permission.Access, targetID, currentRoleID uuid.UUID, nextRoleID *uuid.UUID) (from, to permission.Role, err error) {
	from, err = loadRole(ctx, tx, currentRoleID)
	if err != nil {
		return from, to, err
	}
	if nextRoleID == nil {
		return from, from, permission.CanChangeUser(actor, targetID, from)
	}
	to, err = loadRole(ctx, tx, *nextRoleID)
	if err != nil {
		return from, to, err
	}
	return from, to, permission.CanAssignRole(actor, targetID, from, to)
}

func applyRoleChange(ctx context.Context, tx *sql.Tx, meta AuditMeta, targetID uuid.UUID, from, to permission.Role) error {
	if from.ID == to.ID {
		return nil
	}
	if _, err := tx.ExecContext(ctx, setRoleQuery, targetID, to.ID); err != nil {
		return err
	}
	return insertAudit(ctx, tx, meta, auditUserRole, auditTargetUser, targetID,
		userAccessSnapshot{RoleID: from.ID, RoleKey: from.Key},
		userAccessSnapshot{RoleID: to.ID, RoleKey: to.Key})
}

func applyDisabledChange(ctx context.Context, tx *sql.Tx, meta AuditMeta, targetID uuid.UUID, was, next bool) error {
	if was == next {
		return nil
	}
	_, err := tx.ExecContext(ctx, `
		UPDATE users SET disabled_at = CASE WHEN $2 THEN now() END, updated_at = now() WHERE id = $1`,
		targetID, next)
	if err != nil {
		return err
	}
	action := auditUserEnable
	if next {
		action = auditUserDisable
	}
	return insertAudit(ctx, tx, meta, action, auditTargetUser, targetID,
		userAccessSnapshot{Disabled: &was}, userAccessSnapshot{Disabled: &next})
}

// loadRole reads a role and its matrix for the access rules.
func loadRole(ctx context.Context, tx *sql.Tx, id uuid.UUID) (permission.Role, error) {
	role := permission.Role{ID: id}
	var perms []string
	err := tx.QueryRowContext(ctx, `
		SELECT r.key, r.is_system, r.is_superuser,
		       COALESCE((SELECT array_agg(permission_key) FROM role_permissions WHERE role_id = r.id), '{}')
		FROM roles r WHERE r.id = $1`, id,
	).Scan(&role.Key, &role.IsSystem, &role.IsSuperuser, pq.Array(&perms))
	if err != nil {
		return role, translateNotFound("roles", err)
	}
	role.Perms = permission.NewSet(perms...)
	return role, nil
}
