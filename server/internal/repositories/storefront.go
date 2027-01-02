package repositories

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"eventin/internal/lib/apperr"
	"eventin/internal/lib/storefront"
	"eventin/internal/models"
)

const (
	auditStorefrontUpdate   = "storefront.update"
	auditStorefrontDiscard  = "storefront.discard"
	auditStorefrontPublish  = "storefront.publish"
	auditStorefrontRollback = "storefront.rollback"
	auditStorefrontImport   = "storefront.import"
	auditTargetStorefront   = "storefront"
)

// StorefrontRepository manages versioned storefront configurations and state.
type StorefrontRepository struct {
	BaseRepository
}

type storefrontAuditSnapshot struct {
	Revision          int                `json:"revision"`
	Note              string             `json:"note,omitempty"`
	RestoredFrom      *int               `json:"restored_from,omitempty"`
	DiscardedRevision *int               `json:"discarded_revision,omitempty"`
	LiveRevision      *int               `json:"live_revision,omitempty"`
	PublishedAt       *time.Time         `json:"published_at,omitempty"`
	Config            *storefront.Config `json:"config,omitempty"`
}

func storefrontConflictError(latest int) error {
	return apperr.New(apperr.KindConflict, "Tampilan sudah berubah. Revisi terbaru %d; muat ulang, lalu coba lagi.", latest)
}

func storefrontNotFoundError(number int) error {
	return apperr.New(apperr.KindNotFound, "Revisi %d tidak ditemukan.", number)
}

func storefrontDraftNotFoundError() error {
	return apperr.New(apperr.KindNotFound, "Draf tampilan tidak ditemukan.")
}

func (r *StorefrontRepository) inReadTx(ctx context.Context, fn func(*sql.Tx) error) error {
	tx, err := r.DB.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return err
	}
	defer tx.Rollback()
	return fn(tx)
}

func readStorefrontStateTx(ctx context.Context, tx *sql.Tx, forUpdate bool) (models.StorefrontState, error) {
	query := `SELECT live_number, draft_number FROM storefront_state WHERE singleton = true`
	if forUpdate {
		query += ` FOR UPDATE`
	}
	var state models.StorefrontState
	var live, draft sql.NullInt64
	if err := tx.QueryRowContext(ctx, query).Scan(&live, &draft); err != nil {
		return state, err
	}
	state.LiveNumber = nullIntPtr(live)
	state.DraftNumber = nullIntPtr(draft)
	return state, nil
}

func nullIntPtr(n sql.NullInt64) *int {
	if !n.Valid {
		return nil
	}
	v := int(n.Int64)
	return &v
}

func getStorefrontRevisionTx(ctx context.Context, tx *sql.Tx, number int) (models.StorefrontRevisionRow, error) {
	var row models.StorefrontRevisionRow
	var rawConfig []byte
	var restoredFrom sql.NullInt64
	var createdBy, apiKeyID uuid.NullUUID
	var publishedAt sql.NullTime

	err := tx.QueryRowContext(ctx, `
		SELECT number, id, schema_version, config, note, restored_from,
		       created_by, api_key_id, created_at, published_at
		FROM storefront_revisions
		WHERE number = $1`, number).Scan(
		&row.Number, &row.ID, &row.SchemaVersion, &rawConfig, &row.Note, &restoredFrom,
		&createdBy, &apiKeyID, &row.CreatedAt, &publishedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return row, storefrontNotFoundError(number)
	}
	if err != nil {
		return row, err
	}
	row.Config = json.RawMessage(rawConfig)
	row.RestoredFrom = nullIntPtr(restoredFrom)
	if createdBy.Valid {
		id := createdBy.UUID
		row.CreatedBy = &id
	}
	if apiKeyID.Valid {
		id := apiKeyID.UUID
		row.APIKeyID = &id
	}
	if publishedAt.Valid {
		t := publishedAt.Time
		row.PublishedAt = &t
	}
	return row, nil
}

func loadStorefrontConfigTx(ctx context.Context, tx *sql.Tx, number int) (storefront.Config, error) {
	if number == 0 {
		return storefront.Default(), nil
	}
	row, err := getStorefrontRevisionTx(ctx, tx, number)
	if err != nil {
		return storefront.Config{}, err
	}
	return storefront.Load(row.Config)
}

func nextRevisionNumberTx(ctx context.Context, tx *sql.Tx) (int, error) {
	var next int
	err := tx.QueryRowContext(ctx, `SELECT COALESCE(MAX(number), 0) + 1 FROM storefront_revisions`).Scan(&next)
	return next, err
}

func marshalStorefrontConfig(cfg storefront.Config) ([]byte, error) {
	if cfg.Theme == nil {
		cfg.Theme = map[string]string{}
	}
	return json.Marshal(cfg)
}

func insertStorefrontRevisionTx(ctx context.Context, tx *sql.Tx, meta AuditMeta, number int, cfg storefront.Config, note string, restoredFrom *int, published bool) (uuid.UUID, *time.Time, error) {
	raw, err := marshalStorefrontConfig(cfg)
	if err != nil {
		return uuid.Nil, nil, err
	}
	var id uuid.UUID
	var publishedAt sql.NullTime
	var pubExpr any
	if published {
		pubExpr = time.Now().UTC()
	}
	err = tx.QueryRowContext(ctx, `
		INSERT INTO storefront_revisions (number, schema_version, config, note, restored_from, created_by, api_key_id, published_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, published_at`,
		number, cfg.SchemaVersion, raw, note, restoredFrom, meta.ActorID, meta.APIKeyID, pubExpr,
	).Scan(&id, &publishedAt)
	if err != nil {
		return uuid.Nil, nil, err
	}
	if !publishedAt.Valid {
		return id, nil, nil
	}
	t := publishedAt.Time
	return id, &t, nil
}

func buildStorefrontView(revision int, cfg storefront.Config, state models.StorefrontState) models.StorefrontView {
	theme := make(map[string]string, len(cfg.Theme))
	for k, v := range cfg.Theme {
		theme[k] = v
	}
	modelCfg := models.StorefrontConfig{
		SchemaVersion: cfg.SchemaVersion,
		Theme:         theme,
		SEO: models.StorefrontSEO{
			Title:       cfg.SEO.Title,
			Description: cfg.SEO.Description,
		},
	}
	measured := storefront.Measure(cfg)
	contrast := make([]models.StorefrontContrast, len(measured))
	for i, c := range measured {
		contrast[i] = models.StorefrontContrast{
			Foreground: c.Foreground,
			Background: c.Background,
			Ratio:      c.Ratio,
			Required:   c.Required,
		}
	}
	return models.NewStorefrontView(revision, modelCfg, storefront.Resolve(cfg), contrast, state)
}

// GetLive returns the active live storefront view (revision 0 when unset).
func (r *StorefrontRepository) GetLive(ctx context.Context) (models.StorefrontView, error) {
	var view models.StorefrontView
	err := r.inReadTx(ctx, func(tx *sql.Tx) error {
		state, err := readStorefrontStateTx(ctx, tx, false)
		if err != nil {
			return err
		}
		rev := state.LiveRevision()
		cfg, err := loadStorefrontConfigTx(ctx, tx, rev)
		if err != nil {
			return err
		}
		view = buildStorefrontView(rev, cfg, state)
		return nil
	})
	return view, err
}

// GetDraft returns the current draft view, or 404 when there is no draft.
func (r *StorefrontRepository) GetDraft(ctx context.Context) (models.StorefrontView, error) {
	var view models.StorefrontView
	err := r.inReadTx(ctx, func(tx *sql.Tx) error {
		state, err := readStorefrontStateTx(ctx, tx, false)
		if err != nil {
			return err
		}
		if state.DraftNumber == nil {
			return storefrontDraftNotFoundError()
		}
		cfg, err := loadStorefrontConfigTx(ctx, tx, *state.DraftNumber)
		if err != nil {
			return err
		}
		view = buildStorefrontView(*state.DraftNumber, cfg, state)
		return nil
	})
	return view, err
}

// GetNumber returns a specific revision view (0 for built-in defaults).
func (r *StorefrontRepository) GetNumber(ctx context.Context, number int) (models.StorefrontView, error) {
	var view models.StorefrontView
	err := r.inReadTx(ctx, func(tx *sql.Tx) error {
		state, err := readStorefrontStateTx(ctx, tx, false)
		if err != nil {
			return err
		}
		cfg, err := loadStorefrontConfigTx(ctx, tx, number)
		if err != nil {
			return err
		}
		view = buildStorefrontView(number, cfg, state)
		return nil
	})
	return view, err
}

// UpdateDraft locks storefront_state, applies build onto the current head
// config inside the transaction, stores a new draft revision and audits it.
func (r *StorefrontRepository) UpdateDraft(ctx context.Context, meta AuditMeta, expectedRevision int, note string, build func(base storefront.Config) (storefront.Config, error)) (models.StorefrontView, error) {
	return r.saveDraft(ctx, meta, expectedRevision, note, auditStorefrontUpdate, build)
}

// ImportDraft locks storefront_state, validates the imported document inside
// the transaction, stores it as a new draft revision and audits it.
func (r *StorefrontRepository) ImportDraft(ctx context.Context, meta AuditMeta, expectedRevision int, note string, build func(base storefront.Config) (storefront.Config, error)) (models.StorefrontView, error) {
	return r.saveDraft(ctx, meta, expectedRevision, note, auditStorefrontImport, build)
}

func (r *StorefrontRepository) saveDraft(ctx context.Context, meta AuditMeta, expectedRevision int, note, auditAction string, build func(base storefront.Config) (storefront.Config, error)) (models.StorefrontView, error) {
	var view models.StorefrontView
	err := r.inTx(ctx, func(tx *sql.Tx) error {
		state, err := readStorefrontStateTx(ctx, tx, true)
		if err != nil {
			return err
		}
		head := state.HeadRevision()
		if expectedRevision != head {
			return storefrontConflictError(head)
		}
		base, err := loadStorefrontConfigTx(ctx, tx, head)
		if err != nil {
			return err
		}
		nextCfg, err := build(base)
		if err != nil {
			return err
		}
		nextNum, err := nextRevisionNumberTx(ctx, tx)
		if err != nil {
			return err
		}
		revID, _, err := insertStorefrontRevisionTx(ctx, tx, meta, nextNum, nextCfg, note, nil, false)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE storefront_state SET draft_number = $1 WHERE singleton = true`, nextNum); err != nil {
			return err
		}
		before := storefrontAuditSnapshot{Revision: head, Config: &base}
		after := storefrontAuditSnapshot{Revision: nextNum, Note: note, Config: &nextCfg}
		if err := insertAudit(ctx, tx, meta, auditAction, auditTargetStorefront, revID, before, after); err != nil {
			return err
		}
		state.DraftNumber = &nextNum
		view = buildStorefrontView(nextNum, nextCfg, state)
		return nil
	})
	return view, err
}

// DiscardDraft clears the current draft pointer and audits the discarded row.
func (r *StorefrontRepository) DiscardDraft(ctx context.Context, meta AuditMeta, expectedRevision int) (models.StorefrontView, error) {
	var view models.StorefrontView
	err := r.inTx(ctx, func(tx *sql.Tx) error {
		state, err := readStorefrontStateTx(ctx, tx, true)
		if err != nil {
			return err
		}
		head := state.HeadRevision()
		if expectedRevision != head {
			return storefrontConflictError(head)
		}
		if state.DraftNumber == nil {
			return storefrontDraftNotFoundError()
		}
		draft, err := getStorefrontRevisionTx(ctx, tx, *state.DraftNumber)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE storefront_state SET draft_number = NULL WHERE singleton = true`); err != nil {
			return err
		}
		liveNum := state.LiveRevision()
		discardedNum := draft.Number
		var beforeCfg *storefront.Config
		if loaded, loadErr := storefront.Load(draft.Config); loadErr == nil {
			beforeCfg = &loaded
		}
		before := storefrontAuditSnapshot{Revision: discardedNum, Note: draft.Note, Config: beforeCfg}
		after := storefrontAuditSnapshot{Revision: liveNum, LiveRevision: &liveNum, DiscardedRevision: &discardedNum}
		if err := insertAudit(ctx, tx, meta, auditStorefrontDiscard, auditTargetStorefront, draft.ID, before, after); err != nil {
			return err
		}
		liveCfg, err := loadStorefrontConfigTx(ctx, tx, liveNum)
		if err != nil {
			return err
		}
		state.DraftNumber = nil
		view = buildStorefrontView(liveNum, liveCfg, state)
		return nil
	})
	return view, err
}

// Publish promotes the active draft revision to live after strict validation.
func (r *StorefrontRepository) Publish(ctx context.Context, meta AuditMeta, revision int) (models.StorefrontView, error) {
	var view models.StorefrontView
	err := r.inTx(ctx, func(tx *sql.Tx) error {
		state, err := readStorefrontStateTx(ctx, tx, true)
		if err != nil {
			return err
		}
		if state.DraftNumber == nil || *state.DraftNumber != revision {
			return storefrontConflictError(state.HeadRevision())
		}
		draft, err := getStorefrontRevisionTx(ctx, tx, revision)
		if err != nil {
			return err
		}
		cfg, err := storefront.Parse(draft.Config)
		if err != nil {
			return err
		}
		var publishedAt time.Time
		if err := tx.QueryRowContext(ctx, `
			UPDATE storefront_revisions SET published_at = now()
			WHERE number = $1 RETURNING published_at`, revision).Scan(&publishedAt); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `
			UPDATE storefront_state SET live_number = $1, draft_number = NULL
			WHERE singleton = true`, revision); err != nil {
			return err
		}
		prevLive := state.LiveRevision()
		before := storefrontAuditSnapshot{Revision: prevLive, LiveRevision: &prevLive}
		after := storefrontAuditSnapshot{Revision: revision, LiveRevision: &revision, PublishedAt: &publishedAt, Config: &cfg}
		if err := insertAudit(ctx, tx, meta, auditStorefrontPublish, auditTargetStorefront, draft.ID, before, after); err != nil {
			return err
		}
		state.LiveNumber = &revision
		state.DraftNumber = nil
		view = buildStorefrontView(revision, cfg, state)
		view.PreviousRevision = &prevLive
		return nil
	})
	return view, err
}

// Rollback copies an older revision (or default when revision == 0) into a new
// live revision, discards any active draft and audits the operation.
func (r *StorefrontRepository) Rollback(ctx context.Context, meta AuditMeta, revision, expectedLiveRevision int) (models.StorefrontView, error) {
	var view models.StorefrontView
	err := r.inTx(ctx, func(tx *sql.Tx) error {
		state, err := readStorefrontStateTx(ctx, tx, true)
		if err != nil {
			return err
		}
		prevLive := state.LiveRevision()
		if expectedLiveRevision != prevLive {
			return storefrontConflictError(prevLive)
		}
		cfg, restoredFrom, note, err := loadRollbackSourceTx(ctx, tx, revision)
		if err != nil {
			return err
		}
		nextNum, err := nextRevisionNumberTx(ctx, tx)
		if err != nil {
			return err
		}
		revID, publishedAt, err := insertStorefrontRevisionTx(ctx, tx, meta, nextNum, cfg, note, restoredFrom, true)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `
			UPDATE storefront_state SET live_number = $1, draft_number = NULL
			WHERE singleton = true`, nextNum); err != nil {
			return err
		}
		before := storefrontAuditSnapshot{Revision: prevLive, LiveRevision: &prevLive, DiscardedRevision: state.DraftNumber}
		after := storefrontAuditSnapshot{
			Revision:     nextNum,
			Note:         note,
			RestoredFrom: restoredFrom,
			LiveRevision: &nextNum,
			PublishedAt:  publishedAt,
			Config:       &cfg,
		}
		if err := insertAudit(ctx, tx, meta, auditStorefrontRollback, auditTargetStorefront, revID, before, after); err != nil {
			return err
		}
		state.LiveNumber = &nextNum
		state.DraftNumber = nil
		view = buildStorefrontView(nextNum, cfg, state)
		return nil
	})
	return view, err
}

func loadRollbackSourceTx(ctx context.Context, tx *sql.Tx, revision int) (storefront.Config, *int, string, error) {
	if revision == 0 {
		return storefront.Default(), nil, "Kembali ke bawaan", nil
	}
	row, err := getStorefrontRevisionTx(ctx, tx, revision)
	if err != nil {
		return storefront.Config{}, nil, "", err
	}
	cfg, err := storefront.Parse(row.Config)
	if err != nil {
		return storefront.Config{}, nil, "", err
	}
	restoredFrom := revision
	return cfg, &restoredFrom, fmt.Sprintf("Pulihkan revisi %d", revision), nil
}
