package repositories

import (
	"context"
	"database/sql"

	"github.com/google/uuid"
	"github.com/lib/pq"

	"eventin/internal/lib/permission"
	"eventin/internal/models"
)

const adminRoleSelect = `
	SELECT r.id, r.key, r.name, r.description, r.is_system, r.is_superuser, r.created_at, r.updated_at,
	       (SELECT count(*) FROM users u WHERE u.role_id = r.id),
	       COALESCE((SELECT array_agg(permission_key ORDER BY permission_key) FROM role_permissions rp WHERE rp.role_id = r.id), '{}')
	FROM roles r`

func scanAdminRole(s rowScanner) (models.AdminRole, error) {
	var role models.AdminRole
	err := s.Scan(&role.ID, &role.Key, &role.Name, &role.Description, &role.IsSystem, &role.IsSuperuser,
		&role.CreatedAt, &role.UpdatedAt, &role.UserCount, pq.Array(&role.Permissions))
	if role.IsSuperuser {
		role.Permissions = permission.NewSet(permission.AllKeys()...).Keys()
	}
	return role, err
}

// ListRoles returns every role, system roles first.
func (r *AccessRepository) ListRoles(ctx context.Context) ([]models.AdminRole, error) {
	rows, err := r.queryContext(ctx, adminRoleSelect+` ORDER BY r.is_system DESC, r.name, r.id`)
	if err != nil {
		return nil, err
	}
	return collectRows(rows, scanAdminRole)
}

// GetRole returns one role with its matrix and user count.
func (r *AccessRepository) GetRole(ctx context.Context, id uuid.UUID) (models.AdminRole, error) {
	role, err := scanAdminRole(r.queryRowContext(ctx, adminRoleSelect+` WHERE r.id = $1`, id))
	return role, translateNotFound("roles", err)
}

// RoleInput is a custom role's editable fields. On update nil fields stay.
type RoleInput struct {
	Key         *string
	Name        *string
	Description *string
}

// roleSnapshot is what the audit log records for a role.
type roleSnapshot struct {
	Key         string   `json:"key"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Permissions []string `json:"permissions,omitempty"`
}

const errRoleKeyTaken = "Kunci peran sudah dipakai."

// CreateRole adds a custom role with an initial matrix the actor may grant.
func (r *AccessRepository) CreateRole(ctx context.Context, actor permission.Access, meta AuditMeta, in RoleInput, perms []string) (uuid.UUID, error) {
	if err := permission.CanGrant(actor, perms...); err != nil {
		return uuid.Nil, err
	}
	var id uuid.UUID
	err := r.inTx(ctx, func(tx *sql.Tx) error {
		err := tx.QueryRowContext(ctx, `
			INSERT INTO roles (key, name, description) VALUES ($1, $2, COALESCE($3, '')) RETURNING id`,
			in.Key, in.Name, in.Description).Scan(&id)
		if err != nil {
			return translateUnique(err, errRoleKeyTaken)
		}
		keys := permission.NewSet(perms...).Keys()
		if err := insertRolePermissions(ctx, tx, id, keys); err != nil {
			return err
		}
		after, err := lockRoleSnapshot(ctx, tx, id)
		if err != nil {
			return err
		}
		after.Permissions = keys
		return insertAudit(ctx, tx, meta, auditRoleCreate, auditTargetRole, id, nil, after)
	})
	return id, err
}

// UpdateRole changes a role's key, name or description.
func (r *AccessRepository) UpdateRole(ctx context.Context, actor permission.Access, meta AuditMeta, id uuid.UUID, in RoleInput) error {
	return r.inTx(ctx, func(tx *sql.Tx) error {
		before, err := lockRoleSnapshot(ctx, tx, id)
		if err != nil {
			return err
		}
		role, err := loadRole(ctx, tx, id)
		if err != nil {
			return err
		}
		if err := permission.CanEditRole(actor, role, deref(in.Key)); err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `
			UPDATE roles SET key = COALESCE($2, key), name = COALESCE($3, name),
			       description = COALESCE($4, description), updated_at = now()
			WHERE id = $1`, id, in.Key, in.Name, in.Description)
		if err != nil {
			return translateUnique(err, errRoleKeyTaken)
		}
		after, err := lockRoleSnapshot(ctx, tx, id)
		if err != nil {
			return err
		}
		return insertAudit(ctx, tx, meta, auditRoleUpdate, auditTargetRole, id, before, after)
	})
}

// DeleteRole removes a custom role no user holds.
func (r *AccessRepository) DeleteRole(ctx context.Context, meta AuditMeta, id uuid.UUID) error {
	return r.inTx(ctx, func(tx *sql.Tx) error {
		before, err := lockRoleSnapshot(ctx, tx, id)
		if err != nil {
			return err
		}
		role, err := loadRole(ctx, tx, id)
		if err != nil {
			return err
		}
		var users int
		if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM users WHERE role_id = $1`, id).Scan(&users); err != nil {
			return err
		}
		if err := permission.CanDeleteRole(role, users); err != nil {
			return err
		}
		// users.role_id is ON DELETE RESTRICT: a user assigned meanwhile
		// still blocks the delete.
		if _, err := tx.ExecContext(ctx, `DELETE FROM roles WHERE id = $1`, id); err != nil {
			return translateForeignKey(err, permission.ErrRoleInUse.Message)
		}
		before.Permissions = role.Perms.Keys()
		return insertAudit(ctx, tx, meta, auditRoleDelete, auditTargetRole, id, before, nil)
	})
}

// SetRolePermissions replaces a role's matrix and drops every cached access
// on this instance, since any user may hold the role.
func (r *AccessRepository) SetRolePermissions(ctx context.Context, actor permission.Access, meta AuditMeta, id uuid.UUID, perms []string) error {
	err := r.inTx(ctx, func(tx *sql.Tx) error {
		if _, err := lockRoleSnapshot(ctx, tx, id); err != nil {
			return err
		}
		role, err := loadRole(ctx, tx, id)
		if err != nil {
			return err
		}
		next := permission.NewSet(perms...)
		if err := permission.CanSetPermissions(actor, role, next); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM role_permissions WHERE role_id = $1`, id); err != nil {
			return err
		}
		if err := insertRolePermissions(ctx, tx, id, next.Keys()); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE roles SET updated_at = now() WHERE id = $1`, id); err != nil {
			return err
		}
		return insertAudit(ctx, tx, meta, auditRolePermissions, auditTargetRole, id,
			roleSnapshot{Key: role.Key, Permissions: role.Perms.Keys()},
			roleSnapshot{Key: role.Key, Permissions: next.Keys()})
	})
	if err == nil {
		r.InvalidateAll()
	}
	return err
}

// lockRoleSnapshot locks a role row and returns its editable fields.
func lockRoleSnapshot(ctx context.Context, tx *sql.Tx, id uuid.UUID) (roleSnapshot, error) {
	var s roleSnapshot
	err := tx.QueryRowContext(ctx, `SELECT key, name, description FROM roles WHERE id = $1 FOR UPDATE`, id).
		Scan(&s.Key, &s.Name, &s.Description)
	return s, translateNotFound("roles", err)
}

func insertRolePermissions(ctx context.Context, tx *sql.Tx, id uuid.UUID, keys []string) error {
	if len(keys) == 0 {
		return nil
	}
	_, err := tx.ExecContext(ctx, `
		INSERT INTO role_permissions (role_id, permission_key) SELECT $1, unnest($2::text[])`,
		id, pq.Array(keys))
	return err
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
