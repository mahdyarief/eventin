package repositories

import (
	"context"
	"database/sql"
	"errors"

	"github.com/google/uuid"

	"eventin/internal/lib/apperr"
	"eventin/internal/models"
)

const eventMaterialSelect = `
	SELECT id, event_id, title, description, material_type, access_policy, external_url,
	       file_name, original_name, file_size, sort_order, created_at, updated_at
	FROM event_materials`

func scanEventMaterial(row rowScanner) (models.EventMaterial, error) {
	var m models.EventMaterial
	err := row.Scan(
		&m.ID, &m.EventID, &m.Title, &m.Description, &m.MaterialType, &m.AccessPolicy, &m.ExternalURL,
		&m.FileName, &m.OriginalName, &m.FileSize, &m.SortOrder, &m.CreatedAt, &m.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return m, apperr.New(apperr.KindNotFound, "Materi acara tidak ditemukan.")
	}
	m.HasFile = m.FileName != ""
	return m, err
}

func (r *EventRepository) ListMaterials(ctx context.Context, eventID uuid.UUID) ([]models.EventMaterial, error) {
	rows, err := r.queryContext(ctx, eventMaterialSelect+`
		WHERE event_id = $1
		ORDER BY sort_order ASC, created_at ASC, id ASC`, eventID)
	if err != nil {
		return nil, err
	}
	return collectRows(rows, scanEventMaterial)
}

func (r *EventRepository) GetMaterial(ctx context.Context, eventID, materialID uuid.UUID) (models.EventMaterial, error) {
	row := r.queryRowContext(ctx, eventMaterialSelect+`
		WHERE event_id = $1 AND id = $2`, eventID, materialID)
	return scanEventMaterial(row)
}

func (r *EventRepository) CreateMaterial(ctx context.Context, eventID uuid.UUID, m models.EventMaterial) (models.EventMaterial, error) {
	policy := m.AccessPolicy
	if policy == "" {
		policy = models.MaterialAccessAttended
	}
	row := r.queryRowContext(ctx, `
		INSERT INTO event_materials (
			event_id, title, description, material_type, access_policy, external_url,
			file_name, original_name, file_size, sort_order
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING id, event_id, title, description, material_type, access_policy, external_url,
		          file_name, original_name, file_size, sort_order, created_at, updated_at`,
		eventID, m.Title, m.Description, m.MaterialType, policy, m.ExternalURL,
		m.FileName, m.OriginalName, m.FileSize, m.SortOrder,
	)
	return scanEventMaterial(row)
}

// UpdateMaterial updates a material and returns the previous stored file name if it changed.
func (r *EventRepository) UpdateMaterial(ctx context.Context, eventID, materialID uuid.UUID, m models.EventMaterial) (models.EventMaterial, string, error) {
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return models.EventMaterial{}, "", err
	}
	defer tx.Rollback()

	var previousFile string
	err = tx.QueryRowContext(ctx,
		`SELECT file_name FROM event_materials WHERE event_id = $1 AND id = $2 FOR UPDATE`,
		eventID, materialID,
	).Scan(&previousFile)
	if errors.Is(err, sql.ErrNoRows) {
		return models.EventMaterial{}, "", apperr.New(apperr.KindNotFound, "Materi acara tidak ditemukan.")
	}
	if err != nil {
		return models.EventMaterial{}, "", err
	}

	policy := m.AccessPolicy
	if policy == "" {
		policy = models.MaterialAccessAttended
	}
	row := tx.QueryRowContext(ctx, `
		UPDATE event_materials
		SET title = $3,
		    description = $4,
		    material_type = $5,
		    access_policy = $6,
		    external_url = $7,
		    file_name = $8,
		    original_name = $9,
		    file_size = $10,
		    sort_order = $11,
		    updated_at = clock_timestamp()
		WHERE event_id = $1 AND id = $2
		RETURNING id, event_id, title, description, material_type, access_policy, external_url,
		          file_name, original_name, file_size, sort_order, created_at, updated_at`,
		eventID, materialID, m.Title, m.Description, m.MaterialType, policy, m.ExternalURL,
		m.FileName, m.OriginalName, m.FileSize, m.SortOrder,
	)
	updated, err := scanEventMaterial(row)
	if err != nil {
		return models.EventMaterial{}, "", err
	}
	if err = tx.Commit(); err != nil {
		return models.EventMaterial{}, "", err
	}
	if previousFile == updated.FileName {
		return updated, "", nil
	}
	return updated, previousFile, nil
}

// DeleteMaterial removes a material row and returns its stored file name for disk cleanup.
func (r *EventRepository) DeleteMaterial(ctx context.Context, eventID, materialID uuid.UUID) (string, error) {
	var fileName string
	err := r.queryRowContext(ctx,
		`DELETE FROM event_materials WHERE event_id = $1 AND id = $2 RETURNING file_name`,
		eventID, materialID,
	).Scan(&fileName)
	if errors.Is(err, sql.ErrNoRows) {
		return "", apperr.New(apperr.KindNotFound, "Materi acara tidak ditemukan.")
	}
	return fileName, err
}

// ResolveCheckedInEventForTicket validates that token belongs to an active, non-cancelled
// registration for slug and reports the event ID when the attendee has checked in.
func (r *EventRepository) ResolveCheckedInEventForTicket(ctx context.Context, slug, token string) (uuid.UUID, error) {
	var eventID uuid.UUID
	var checkedIn bool
	err := r.queryRowContext(ctx, `
		SELECT e.id,
		       EXISTS (
		           SELECT 1 FROM checkins c
		           WHERE c.ticket_id = t.id AND c.status <> 'undone'
		       )
		FROM tickets t
		JOIN registrations r ON r.id = t.registration_id
		JOIN events e ON e.id = r.event_id
		WHERE e.slug = $1
		  AND e.status IN ('published', 'closed', 'cancelled')
		  AND t.token_hash = $2
		  AND t.revoked_at IS NULL
		  AND r.cancelled_at IS NULL`,
		slug, digest(token),
	).Scan(&eventID, &checkedIn)
	if errors.Is(err, sql.ErrNoRows) {
		return uuid.Nil, apperr.New(apperr.KindNotFound, "Tiket tidak valid untuk acara ini.")
	}
	if err != nil {
		return uuid.Nil, err
	}
	if !checkedIn {
		return uuid.Nil, apperr.New(apperr.KindForbidden, "Materi hanya dapat diakses oleh jamaah yang sudah check-in.")
	}
	return eventID, nil
}
