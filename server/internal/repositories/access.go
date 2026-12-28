package repositories

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"

	"eventin/internal/lib/permission"
)

// accessTTL bounds how long a role or permission change takes to reach a
// request served by another instance.
const accessTTL = 30 * time.Second

// AccessRepository loads users' global permissions and keeps the permission
// catalog and the legacy users.role column in step with the code.
type AccessRepository struct {
	BaseRepository
	cache *accessCache
}

func newAccessRepository(base BaseRepository) AccessRepository {
	return AccessRepository{BaseRepository: base, cache: newAccessCache(accessTTL, time.Now)}
}

// Load returns a user's access from its role, cached for accessTTL. A user
// without a mirror row yields a not-found error. The returned Perms set is
// shared with the cache and must not be modified.
func (r *AccessRepository) Load(ctx context.Context, uid uuid.UUID) (permission.Access, error) {
	if a, ok := r.cache.get(uid); ok {
		return a, nil
	}

	a := permission.Access{UserID: uid}
	var perms []string
	err := r.queryRowContext(ctx, `
		SELECT r.id, r.key, r.name, r.is_superuser, u.disabled_at IS NOT NULL,
		       COALESCE(array_agg(rp.permission_key) FILTER (WHERE rp.permission_key IS NOT NULL), '{}')
		FROM users u
		JOIN roles r ON r.id = u.role_id
		LEFT JOIN role_permissions rp ON rp.role_id = r.id
		WHERE u.id = $1
		GROUP BY r.id, u.disabled_at`, uid,
	).Scan(&a.RoleID, &a.RoleKey, &a.RoleName, &a.IsSuperuser, &a.Disabled, pq.Array(&perms))
	if err != nil {
		return permission.Access{}, translateNotFound("users", err)
	}
	a.Perms = permission.NewSet(perms...)

	r.cache.put(uid, a)
	return a, nil
}

// Invalidate drops a user's cached access on this instance.
func (r *AccessRepository) Invalidate(uid uuid.UUID) {
	r.cache.invalidate(uid)
}

// InvalidateAll drops every cached access on this instance, e.g. after a
// role's permissions change.
func (r *AccessRepository) InvalidateAll() {
	r.cache.clear()
}

// SetRole assigns a role and dual-writes the legacy users.role column, which
// old readers still use: the superuser role maps to super_user, any other
// role to user.
func (r *AccessRepository) SetRole(ctx context.Context, uid, roleID uuid.UUID) error {
	res, err := r.execContext(ctx, setRoleQuery, uid, roleID)
	if err != nil {
		return err
	}
	r.Invalidate(uid)
	return requireAffected(res, "user or role")
}

// setRoleQuery assigns role $2 to user $1, dual-writing users.role.
const setRoleQuery = `
	UPDATE users u
	SET role_id = r.id,
	    role = CASE WHEN r.is_superuser THEN 'super_user' ELSE 'user' END,
	    updated_at = now()
	FROM roles r
	WHERE u.id = $1 AND r.id = $2`

// SyncCatalog upserts permission.Catalog into the permissions table. Keys
// the code no longer knows are kept, not deleted: an older instance booting
// during a rolling deploy would otherwise cascade away newer grants.
func (r *AccessRepository) SyncCatalog(ctx context.Context) error {
	n := len(permission.Catalog)
	keys, modules, labels, descriptions := make([]string, n), make([]string, n), make([]string, n), make([]string, n)
	for i, d := range permission.Catalog {
		keys[i], modules[i], labels[i], descriptions[i] = d.Key, d.Module, d.Label, d.Description
	}

	_, err := r.execContext(ctx, `
		INSERT INTO permissions (key, module, label, description)
		SELECT * FROM unnest($1::text[], $2::text[], $3::text[], $4::text[])
		ON CONFLICT (key) DO UPDATE
		SET module = EXCLUDED.module, label = EXCLUDED.label, description = EXCLUDED.description
		WHERE (permissions.module, permissions.label, permissions.description)
		      IS DISTINCT FROM (EXCLUDED.module, EXCLUDED.label, EXCLUDED.description)`,
		pq.Array(keys), pq.Array(modules), pq.Array(labels), pq.Array(descriptions))
	return err
}
