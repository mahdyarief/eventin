package repositories

import (
	"context"

	"github.com/google/uuid"

	"eventin/internal/models"
)

// ListMaterials returns the series syllabus and all linked meetings with their materials (including empty groups).
func (r *EventSeriesRepository) ListMaterials(ctx context.Context, seriesID uuid.UUID) (models.SeriesMaterialsResponse, error) {
	series, err := r.Get(ctx, seriesID)
	if err != nil {
		return models.SeriesMaterialsResponse{}, err
	}

	rows, err := r.queryContext(ctx, `
		SELECT m.id, m.event_id, m.title, m.description, m.material_type, m.access_policy, m.external_url,
		       m.file_name, m.original_name, m.file_size, m.sort_order, m.created_at, m.updated_at
		FROM event_series_items i
		JOIN event_materials m ON m.event_id = i.event_id
		WHERE i.series_id = $1
		ORDER BY i.position ASC, i.event_id ASC, m.sort_order ASC, m.created_at ASC, m.id ASC`,
		seriesID,
	)
	if err != nil {
		return models.SeriesMaterialsResponse{}, err
	}
	materials, err := collectRows(rows, scanEventMaterial)
	if err != nil {
		return models.SeriesMaterialsResponse{}, err
	}

	byEvent := make(map[uuid.UUID][]models.EventMaterial, len(series.Events))
	for _, m := range materials {
		byEvent[m.EventID] = append(byEvent[m.EventID], m)
	}

	groups := make([]models.SeriesMaterialsGroup, 0, len(series.Events))
	for idx, item := range series.Events {
		list := byEvent[item.EventID]
		if list == nil {
			list = []models.EventMaterial{}
		}
		groups = append(groups, models.SeriesMaterialsGroup{
			EventID:   item.EventID,
			Position:  idx + 1,
			Label:     models.FormatMeetingLabel(idx + 1),
			Slug:      item.Slug,
			Title:     item.Title,
			Status:    item.Status,
			Materials: list,
		})
	}

	return models.SeriesMaterialsResponse{
		SeriesID: series.ID,
		Title:    series.Title,
		Syllabus: series.Syllabus,
		Groups:   groups,
	}, nil
}

// HasNonDraftPrivateEvent reports whether the series contains any non-draft private event.
func (r *EventSeriesRepository) HasNonDraftPrivateEvent(ctx context.Context, seriesID uuid.UUID) (bool, error) {
	var found bool
	err := r.queryRowContext(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM event_series_items i
			JOIN events e ON e.id = i.event_id
			WHERE i.series_id = $1
			  AND e.is_private = true
			  AND e.status <> 'draft'
		)`, seriesID).Scan(&found)
	return found, err
}
