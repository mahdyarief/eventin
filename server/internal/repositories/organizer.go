package repositories

import (
	"context"
	"database/sql"
	"errors"

	"github.com/google/uuid"

	"eventin/internal/models"
)

const (
	auditOrganizerUpdate = "organizer.update"
	auditTargetOrganizer = "organizer"
)

type OrganizerRepository struct{ BaseRepository }

func (r *OrganizerRepository) Get(ctx context.Context) (*models.Organizer, error) {
	var profile models.Organizer
	err := r.queryRowContext(ctx, `
        SELECT app_name, name, description, contact FROM organizer WHERE singleton`).
		Scan(&profile.AppName, &profile.Name, &profile.Description, &profile.Contact)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &profile, nil
}

// Save upserts the singleton organizer profile and audits before/after inside
// the same transaction using uuid.Nil because the table holds one row.
func (r *OrganizerRepository) Save(ctx context.Context, meta AuditMeta, profile models.Organizer) error {
	return r.inTx(ctx, func(tx *sql.Tx) error {
		var prev models.Organizer
		var before any
		err := tx.QueryRowContext(ctx, `
			SELECT app_name, name, description, contact FROM organizer WHERE singleton FOR UPDATE`).
			Scan(&prev.AppName, &prev.Name, &prev.Description, &prev.Contact)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		if err == nil {
			before = prev
		}

		if _, err := tx.ExecContext(ctx, `
			INSERT INTO organizer (app_name, name, description, contact)
			VALUES ($1, $2, $3, $4)
			ON CONFLICT (singleton) DO UPDATE SET
				app_name = excluded.app_name,
				name = excluded.name,
				description = excluded.description,
				contact = excluded.contact`,
			profile.AppName, profile.Name, profile.Description, profile.Contact); err != nil {
			return err
		}
		return insertAudit(ctx, tx, meta, auditOrganizerUpdate, auditTargetOrganizer, uuid.Nil, before, profile)
	})
}
