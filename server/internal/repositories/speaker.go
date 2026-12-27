package repositories

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"eventin/internal/models"
)

// SpeakerRepository manages reusable speakers.
type SpeakerRepository struct {
	BaseRepository
}

const speakerColumns = `
	id, created_at, updated_at, deleted_at, name, title, bio`

func scanSpeaker(row rowScanner) (models.Speaker, error) {
	var s models.Speaker
	err := row.Scan(&s.ID, &s.CreatedAt, &s.UpdatedAt, &s.DeletedAt, &s.Name, &s.Title, &s.Bio)
	return s, translateNotFound("speakers", err)
}

func (r *SpeakerRepository) Insert(ctx context.Context, s models.Speaker) error {
	_, err := r.execContext(ctx, `
		INSERT INTO speakers (id, name, title, bio)
		VALUES ($1, $2, $3, $4)`,
		s.ID, s.Name, s.Title, s.Bio,
	)
	return err
}

var speakerSortColumns = map[string]string{
	"name":       "name",
	"title":      "title",
	"created_at": "created_at",
	"updated_at": "updated_at",
}

func speakerFilters(p ListParams) *whereBuilder {
	w := newWhere(`deleted_at IS NULL`)
	w.search(p.Search, "name", "title", "bio")
	return w
}

func (r *SpeakerRepository) List(ctx context.Context, p ListParams) ([]models.Speaker, error) {
	where, args, limit, offset := speakerFilters(p).page(p)

	query := fmt.Sprintf(`
		SELECT %s FROM speakers
		WHERE %s
		ORDER BY %s
		LIMIT $%d OFFSET $%d`,
		speakerColumns, where,
		resolveOrder(p.Sorted, speakerSortColumns, "name ASC"), limit, offset)

	rows, err := r.queryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	return collectRows(rows, scanSpeaker)
}

func (r *SpeakerRepository) Count(ctx context.Context, p ListParams) (int64, error) {
	return r.countRows(ctx, "speakers", speakerFilters(p))
}

func (r *SpeakerRepository) Get(ctx context.Context, id uuid.UUID) (models.Speaker, error) {
	query := fmt.Sprintf(`SELECT %s FROM speakers WHERE id = $1 AND deleted_at IS NULL`, speakerColumns)
	return scanSpeaker(r.queryRowContext(ctx, query, id))
}

func (r *SpeakerRepository) Update(ctx context.Context, s models.Speaker) error {
	res, err := r.execContext(ctx, `
		UPDATE speakers
		SET name = $2, title = $3, bio = $4, updated_at = now()
		WHERE id = $1 AND deleted_at IS NULL`,
		s.ID, s.Name, s.Title, s.Bio,
	)
	if err != nil {
		return err
	}
	return requireAffected(res, "speaker")
}

func (r *SpeakerRepository) Delete(ctx context.Context, id uuid.UUID) error {
	res, err := r.execContext(ctx, `
		UPDATE speakers
		SET deleted_at = now(), updated_at = now()
		WHERE id = $1 AND deleted_at IS NULL`,
		id,
	)
	if err != nil {
		return err
	}
	return requireAffected(res, "speaker")
}

func (r *SpeakerRepository) Restore(ctx context.Context, id uuid.UUID) error {
	res, err := r.execContext(ctx, `
		UPDATE speakers
		SET deleted_at = NULL, updated_at = now()
		WHERE id = $1 AND deleted_at IS NOT NULL`,
		id,
	)
	if err != nil {
		return err
	}
	return requireAffected(res, "speaker")
}

func (r *SpeakerRepository) ForceDelete(ctx context.Context, id uuid.UUID) error {
	res, err := r.execContext(ctx, `DELETE FROM speakers WHERE id = $1`, id)
	if err != nil {
		return translateForeignKey(err, "pemateri masih dirujuk oleh data lain")
	}
	return requireAffected(res, "speaker")
}
