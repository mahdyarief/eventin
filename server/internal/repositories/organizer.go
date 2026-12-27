package repositories

import (
	"context"
	"database/sql"
	"errors"

	"eventin/internal/models"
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

func (r *OrganizerRepository) Save(ctx context.Context, profile models.Organizer) error {
	_, err := r.execContext(ctx, `
        INSERT INTO organizer (app_name, name, description, contact)
        VALUES ($1, $2, $3, $4)
        ON CONFLICT (singleton) DO UPDATE SET
            app_name = excluded.app_name,
            name = excluded.name,
            description = excluded.description,
            contact = excluded.contact`,
		profile.AppName, profile.Name, profile.Description, profile.Contact)
	return err
}
