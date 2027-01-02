package repositories

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"

	"eventin/internal/models"
)

// AuditMeta identifies who made an access change and in which request.
// APIKeyID is set when the request authenticated with an integration key.
type AuditMeta struct {
	ActorID   uuid.UUID
	APIKeyID  *uuid.UUID
	RequestID string
}

// Audit actions and target types written to access_audit_logs.
const (
	auditUserRole        = "user.role"
	auditUserDisable     = "user.disable"
	auditUserEnable      = "user.enable"
	auditRoleCreate      = "role.create"
	auditRoleUpdate      = "role.update"
	auditRoleDelete      = "role.delete"
	auditRolePermissions = "role.permissions"
	auditAPIKeyCreate    = "api_key.create"
	auditAPIKeyRevoke    = "api_key.revoke"
	auditTargetUser      = "user"
	auditTargetRole      = "role"
	auditTargetAPIKey    = "api_key"
)

// inTx runs fn in a transaction, committing only when fn succeeds.
func (r BaseRepository) inTx(ctx context.Context, fn func(*sql.Tx) error) error {
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit()
}

// insertAudit records one change inside the caller's transaction, so the log
// and the change commit or roll back together. A nil before/after is NULL.
func insertAudit(ctx context.Context, tx *sql.Tx, meta AuditMeta, action, targetType string, targetID uuid.UUID, before, after any) error {
	b, err := jsonOrNull(before)
	if err != nil {
		return err
	}
	a, err := jsonOrNull(after)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `
		INSERT INTO access_audit_logs (actor_id, api_key_id, action, target_type, target_id, before, after, request_id)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		meta.ActorID, meta.APIKeyID, action, targetType, targetID, b, a, meta.RequestID)
	return err
}

func jsonOrNull(v any) (any, error) {
	if v == nil {
		return nil, nil
	}
	b, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	return string(b), nil
}

// AuditFilter narrows the audit log; Cursor is the id of the last row of the
// previous page.
type AuditFilter struct {
	TargetID *uuid.UUID
	ActorID  *uuid.UUID
	Cursor   *uuid.UUID
	Limit    int
}

// ListAudit returns audit rows newest first by keyset pagination over
// (created_at, id), with the actor's and target's current names.
func (r *AccessRepository) ListAudit(ctx context.Context, f AuditFilter) ([]models.AccessAuditLog, error) {
	w := newWhere("true")
	if f.TargetID != nil {
		w.add("l.target_id = $%d", *f.TargetID)
	}
	if f.ActorID != nil {
		w.add("l.actor_id = $%d", *f.ActorID)
	}
	if f.Cursor != nil {
		w.add("(l.created_at, l.id) < (SELECT created_at, id FROM access_audit_logs WHERE id = $%d)", *f.Cursor)
	}
	where, args, limit, offset := w.page(ListParams{Limit: f.Limit})

	rows, err := r.queryContext(ctx, fmt.Sprintf(`
		SELECT l.id, l.actor_id, a.name, l.api_key_id, ak.name, l.action, l.target_type, l.target_id,
		       COALESCE(tu.name, tr.name, tak.name, te.title), l.before, l.after, l.request_id, l.created_at
		FROM access_audit_logs l
		LEFT JOIN users a ON a.id = l.actor_id
		LEFT JOIN api_keys ak ON ak.id = l.api_key_id
		LEFT JOIN users tu ON l.target_type = 'user' AND tu.id = l.target_id
		LEFT JOIN roles tr ON l.target_type = 'role' AND tr.id = l.target_id
		LEFT JOIN api_keys tak ON l.target_type = 'api_key' AND tak.id = l.target_id
		LEFT JOIN events te ON l.target_type = 'event' AND te.id = l.target_id
		WHERE %s
		ORDER BY l.created_at DESC, l.id DESC
		LIMIT $%d OFFSET $%d`, where, limit, offset), args...)
	if err != nil {
		return nil, err
	}
	return collectRows(rows, func(s rowScanner) (models.AccessAuditLog, error) {
		var l models.AccessAuditLog
		var before, after []byte
		err := s.Scan(&l.ID, &l.ActorID, &l.ActorName, &l.APIKeyID, &l.APIKeyName, &l.Action, &l.TargetType, &l.TargetID,
			&l.TargetLabel, &before, &after, &l.RequestID, &l.CreatedAt)
		l.Before, l.After = rawOrNil(before), rawOrNil(after)
		return l, err
	})
}

// rawOrNil keeps a NULL jsonb column as JSON null in the response.
func rawOrNil(b []byte) json.RawMessage {
	if b == nil {
		return nil
	}
	return json.RawMessage(b)
}
