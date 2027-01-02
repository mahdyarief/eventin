package repositories

import (
	"context"
	"database/sql"
	"errors"

	"github.com/google/uuid"

	"eventin/internal/lib/apperr"
	"eventin/internal/lib/siteimage"
	"eventin/internal/models"
)

const (
	auditOrganizerUpdate = "organizer.update"
	auditTargetOrganizer = "organizer"

	organizerColumns = `app_name, name, description, contact, logo_file, icon_file`
)

type OrganizerRepository struct{ BaseRepository }

// storedOrganizer pairs the public profile with its file names.
type storedOrganizer struct {
	profile            models.Organizer
	logoFile, iconFile string
}

func scanOrganizer(row *sql.Row) (storedOrganizer, error) {
	var s storedOrganizer
	err := row.Scan(&s.profile.AppName, &s.profile.Name, &s.profile.Description, &s.profile.Contact, &s.logoFile, &s.iconFile)
	s.profile.LogoURL = siteimage.URL(s.logoFile)
	s.profile.IconURL = siteimage.URL(s.iconFile)
	return s, err
}

func (r *OrganizerRepository) Get(ctx context.Context) (*models.Organizer, error) {
	stored, err := scanOrganizer(r.queryRowContext(ctx, `SELECT `+organizerColumns+` FROM organizer WHERE singleton`))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &stored.profile, nil
}

// Save upserts the text of the singleton organizer profile, leaves its images
// alone and returns the stored result. It audits before/after inside the same
// transaction using uuid.Nil because the table holds one row.
func (r *OrganizerRepository) Save(ctx context.Context, meta AuditMeta, profile models.Organizer) (models.Organizer, error) {
	var saved storedOrganizer
	err := r.inTx(ctx, func(tx *sql.Tx) error {
		var before any
		prev, err := lockOrganizer(ctx, tx)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		if err == nil {
			before = prev.profile
		}

		saved, err = scanOrganizer(tx.QueryRowContext(ctx, `
			INSERT INTO organizer (app_name, name, description, contact)
			VALUES ($1, $2, $3, $4)
			ON CONFLICT (singleton) DO UPDATE SET
				app_name = excluded.app_name,
				name = excluded.name,
				description = excluded.description,
				contact = excluded.contact
			RETURNING `+organizerColumns,
			profile.AppName, profile.Name, profile.Description, profile.Contact))
		if err != nil {
			return err
		}
		return insertAudit(ctx, tx, meta, auditOrganizerUpdate, auditTargetOrganizer, uuid.Nil, before, saved.profile)
	})
	return saved.profile, err
}

// SetImage stores the file name of one site image ("" removes it) and returns
// the updated profile with the file name it replaced.
func (r *OrganizerRepository) SetImage(ctx context.Context, meta AuditMeta, kind models.OrganizerImage, filename string) (profile models.Organizer, previous string, err error) {
	err = r.inTx(ctx, func(tx *sql.Tx) error {
		prev, err := lockOrganizer(ctx, tx)
		if errors.Is(err, sql.ErrNoRows) {
			return apperr.New(apperr.KindConflict, "Simpan nama aplikasi dan nama penyelenggara sebelum mengatur logo atau ikon.")
		}
		if err != nil {
			return err
		}
		logo, icon := prev.logoFile, prev.iconFile
		switch kind {
		case models.OrganizerLogo:
			previous, logo = logo, filename
		case models.OrganizerIcon:
			previous, icon = icon, filename
		}
		saved, err := scanOrganizer(tx.QueryRowContext(ctx, `
			UPDATE organizer SET logo_file = $1, icon_file = $2 WHERE singleton
			RETURNING `+organizerColumns, logo, icon))
		if err != nil {
			return err
		}
		profile = saved.profile
		return insertAudit(ctx, tx, meta, auditOrganizerUpdate, auditTargetOrganizer, uuid.Nil, prev.profile, profile)
	})
	return profile, previous, err
}

func lockOrganizer(ctx context.Context, tx *sql.Tx) (storedOrganizer, error) {
	return scanOrganizer(tx.QueryRowContext(ctx, `SELECT `+organizerColumns+` FROM organizer WHERE singleton FOR UPDATE`))
}
