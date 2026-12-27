package repositories

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"eventin/internal/models"
)

// LocationRepository manages reusable locations.
type LocationRepository struct {
	BaseRepository
}

const locationColumns = `
	id, created_at, updated_at, deleted_at, name, address, default_gate, maps_url`

func scanLocation(row rowScanner) (models.Location, error) {
	var l models.Location
	err := row.Scan(&l.ID, &l.CreatedAt, &l.UpdatedAt, &l.DeletedAt, &l.Name, &l.Address, &l.DefaultGate, &l.MapsURL)
	return l, translateNotFound("locations", err)
}

func (r *LocationRepository) Insert(ctx context.Context, l models.Location) error {
	_, err := r.execContext(ctx, `
		INSERT INTO locations (id, name, address, default_gate, maps_url)
		VALUES ($1, $2, $3, $4, $5)`,
		l.ID, l.Name, l.Address, l.DefaultGate, l.MapsURL,
	)
	return err
}

var locationSortColumns = map[string]string{
	"name":         "name",
	"default_gate": "default_gate",
	"created_at":   "created_at",
	"updated_at":   "updated_at",
}

func locationFilters(p ListParams) *whereBuilder {
	w := newWhere(`deleted_at IS NULL`)
	w.search(p.Search, "name", "address", "default_gate")
	return w
}

func (r *LocationRepository) List(ctx context.Context, p ListParams) ([]models.Location, error) {
	where, args, limit, offset := locationFilters(p).page(p)

	query := fmt.Sprintf(`
		SELECT %s FROM locations
		WHERE %s
		ORDER BY %s
		LIMIT $%d OFFSET $%d`,
		locationColumns, where,
		resolveOrder(p.Sorted, locationSortColumns, "name ASC"), limit, offset)

	rows, err := r.queryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	return collectRows(rows, scanLocation)
}

func (r *LocationRepository) Count(ctx context.Context, p ListParams) (int64, error) {
	return r.countRows(ctx, "locations", locationFilters(p))
}

func (r *LocationRepository) Get(ctx context.Context, id uuid.UUID) (models.Location, error) {
	query := fmt.Sprintf(`SELECT %s FROM locations WHERE id = $1 AND deleted_at IS NULL`, locationColumns)
	return scanLocation(r.queryRowContext(ctx, query, id))
}

func (r *LocationRepository) Update(ctx context.Context, l models.Location) error {
	res, err := r.execContext(ctx, `
		UPDATE locations
		SET name = $2, address = $3, default_gate = $4, maps_url = $5, updated_at = now()
		WHERE id = $1 AND deleted_at IS NULL`,
		l.ID, l.Name, l.Address, l.DefaultGate, l.MapsURL,
	)
	if err != nil {
		return err
	}
	return requireAffected(res, "location")
}

func (r *LocationRepository) Delete(ctx context.Context, id uuid.UUID) error {
	res, err := r.execContext(ctx, `
		UPDATE locations
		SET deleted_at = now(), updated_at = now()
		WHERE id = $1 AND deleted_at IS NULL`,
		id,
	)
	if err != nil {
		return err
	}
	return requireAffected(res, "location")
}

func (r *LocationRepository) Restore(ctx context.Context, id uuid.UUID) error {
	res, err := r.execContext(ctx, `
		UPDATE locations
		SET deleted_at = NULL, updated_at = now()
		WHERE id = $1 AND deleted_at IS NOT NULL`,
		id,
	)
	if err != nil {
		return err
	}
	return requireAffected(res, "location")
}

func (r *LocationRepository) ForceDelete(ctx context.Context, id uuid.UUID) error {
	res, err := r.execContext(ctx, `DELETE FROM locations WHERE id = $1`, id)
	if err != nil {
		return translateForeignKey(err, "lokasi masih dirujuk oleh data lain")
	}
	return requireAffected(res, "location")
}
