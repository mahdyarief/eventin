package repositories

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"

	"github.com/google/uuid"

	"eventin/internal/lib/apperr"
	"eventin/internal/models"
)

const (
	auditEventCreate = "event.create"
	auditEventUpdate = "event.update"
	auditTargetEvent = "event"
)

var (
	errNotDraft = apperr.New(apperr.KindForbidden,
		"Acara ini bukan draf lagi. Kunci ini tidak punya hak `events.edit_published` untuk mengubahnya.")
	errEventChanged = apperr.New(apperr.KindConflict,
		"Acara sudah berubah sejak dibaca. Baca ulang acara, lalu coba lagi.")
)

// EventWrite is what a caller demands of one event write. The zero value adds
// nothing, which is how the panel writes.
type EventWrite struct {
	Audit     *AuditMeta // records the change in the audit log when set
	DraftOnly bool       // refuses any event that is not a draft
	Version   string     // refuses an event changed since this models.Event.Version
}

// CheckStatus refuses an event in status to a draft-only writer.
func (w EventWrite) CheckStatus(status string) error {
	if w.DraftOnly && status != models.EventStatusDraft {
		return errNotDraft
	}
	return nil
}

// check runs on the locked row, so nothing can publish or change the event
// between it and the write.
func (w EventWrite) check(status, version string) error {
	if err := w.CheckStatus(status); err != nil {
		return err
	}
	if w.Version != "" && w.Version != version {
		return errEventChanged
	}
	return nil
}

type eventRow map[string]json.RawMessage

// snapshot reads the stored row for the audit log, or nil when the write is
// not audited or the event does not exist yet.
func (w EventWrite) snapshot(ctx context.Context, tx *sql.Tx, id uuid.UUID) (eventRow, error) {
	if w.Audit == nil || id == uuid.Nil {
		return nil, nil
	}
	var raw []byte
	if err := tx.QueryRowContext(ctx, `SELECT to_jsonb(e) FROM events e WHERE id = $1`, id).Scan(&raw); err != nil {
		return nil, err
	}
	var row eventRow
	return row, json.Unmarshal(raw, &row)
}

// record audits the columns that differ from before; a write that changed
// nothing leaves no entry.
func (w EventWrite) record(ctx context.Context, tx *sql.Tx, id uuid.UUID, before eventRow) error {
	if w.Audit == nil {
		return nil
	}
	after, err := w.snapshot(ctx, tx, id)
	if err != nil {
		return err
	}
	if before == nil {
		return insertAudit(ctx, tx, *w.Audit, auditEventCreate, auditTargetEvent, id, nil, after)
	}
	for column, value := range after {
		if bytes.Equal(before[column], value) {
			delete(before, column)
			delete(after, column)
		}
	}
	if len(after) == 0 {
		return nil
	}
	return insertAudit(ctx, tx, *w.Audit, auditEventUpdate, auditTargetEvent, id, before, after)
}
