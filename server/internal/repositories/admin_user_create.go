package repositories

import (
	"context"
	"database/sql"

	"github.com/google/uuid"

	"eventin/internal/lib/permission"
)

const auditUserCreate = "user.create"

// newUserSnapshot is what the audit log records for a created user; the
// password never leaves Authula.
type newUserSnapshot struct {
	Name    string    `json:"name"`
	Email   string    `json:"email"`
	RoleID  uuid.UUID `json:"role_id"`
	RoleKey string    `json:"role_key"`
}

// CheckAssignableRole refuses a role the actor may not hand out (plan §2.4),
// before the account is created.
func (r *AccessRepository) CheckAssignableRole(ctx context.Context, actor permission.Access, roleID uuid.UUID) error {
	return r.inTx(ctx, func(tx *sql.Tx) error {
		_, err := assignableRole(ctx, tx, actor, roleID)
		return err
	})
}

// AssignNewUser gives a just-created mirror row its role, dual-writing
// users.role, and audits the creation in the same transaction. The rule is
// checked again in case the role changed since CheckAssignableRole.
func (r *AccessRepository) AssignNewUser(ctx context.Context, actor permission.Access, meta AuditMeta, uid uuid.UUID, name, email string, roleID uuid.UUID) error {
	err := r.inTx(ctx, func(tx *sql.Tx) error {
		role, err := assignableRole(ctx, tx, actor, roleID)
		if err != nil {
			return err
		}
		res, err := tx.ExecContext(ctx, setRoleQuery, uid, role.ID)
		if err != nil {
			return err
		}
		if err := requireAffected(res, "user"); err != nil {
			return err
		}
		return insertAudit(ctx, tx, meta, auditUserCreate, auditTargetUser, uid, nil,
			newUserSnapshot{Name: name, Email: email, RoleID: role.ID, RoleKey: role.Key})
	})
	r.Invalidate(uid)
	return err
}

func assignableRole(ctx context.Context, tx *sql.Tx, actor permission.Access, roleID uuid.UUID) (permission.Role, error) {
	role, err := loadRole(ctx, tx, roleID)
	if err != nil {
		return role, err
	}
	return role, permission.CanManageUserWith(actor, role)
}
