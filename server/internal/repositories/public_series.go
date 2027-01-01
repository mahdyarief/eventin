package repositories

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"

	"eventin/internal/lib/apperr"
	"eventin/internal/models"
)

// PublicSeriesRepository serves public-facing series pages and public material access.
type PublicSeriesRepository struct {
	BaseRepository
}

type publicSeriesMeetingRow struct {
	EventID         uuid.UUID
	Position        int
	Slug            string
	Title           string
	Speaker         string
	Location        string
	StartsAt        time.Time
	Timezone        string
	HijriDate       string
	Price           int
	Status          string
	IsPrivate       bool
	CompletedAt     *time.Time
	OpensAt         time.Time
	ClosesAt        time.Time
	Capacity        int
	Registered      int
	WaitlistOffered int
}

// GetPublicBySlug returns a published series without drafts, private series, or restricted URLs.
func (r *PublicSeriesRepository) GetPublicBySlug(ctx context.Context, slug string) (models.PublicSeriesDetail, error) {
	var series portalSeriesRow
	err := r.queryRowContext(ctx, `
		SELECT id, slug, title, description, syllabus, is_public,
		       certificate_enabled, certificate_threshold_percent
		FROM event_series
		WHERE slug = $1 AND deleted_at IS NULL AND is_public = true`,
		slug,
	).Scan(
		&series.ID, &series.Slug, &series.Title, &series.Description, &series.Syllabus,
		&series.IsPublic, &series.CertificateEnabled, &series.CertificateThreshold,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return models.PublicSeriesDetail{}, apperr.New(apperr.KindNotFound, "Seri kajian tidak ditemukan.")
	}
	if err != nil {
		return models.PublicSeriesDetail{}, err
	}

	meetingRows, err := r.listPublicSeriesMeetings(ctx, series.ID)
	if err != nil {
		return models.PublicSeriesDetail{}, err
	}
	// Spec: auto-hide public series if any non-draft linked meeting becomes private.
	for _, ev := range meetingRows {
		if ev.Status != models.EventStatusDraft && ev.IsPrivate {
			return models.PublicSeriesDetail{}, apperr.New(apperr.KindNotFound, "Seri kajian tidak ditemukan.")
		}
	}

	visible := make([]publicSeriesMeetingRow, 0, len(meetingRows))
	eventIDs := make([]uuid.UUID, 0, len(meetingRows))
	for _, ev := range meetingRows {
		if ev.Status == models.EventStatusDraft {
			continue
		}
		visible = append(visible, ev)
		eventIDs = append(eventIDs, ev.EventID)
	}

	materialsByEvent, err := listPortalMaterialsByEvents(ctx, r.BaseRepository, eventIDs)
	if err != nil {
		return models.PublicSeriesDetail{}, err
	}

	now := time.Now().UTC()
	meetings := make([]models.PublicSeriesMeeting, 0, len(visible))
	for idx, ev := range visible {
		phase := models.ResolvePublicMeetingPhase(ev.Status, ev.StartsAt, ev.CompletedAt, now)
		regState, regReason := models.ResolvePublicRegistrationState(
			ev.Status, ev.OpensAt, ev.ClosesAt, now, ev.Registered, ev.WaitlistOffered, ev.Capacity,
		)
		isCompleted := models.IsEventCompleted(ev.Status, ev.CompletedAt)

		mats := make([]models.SeriesMaterialItem, 0, len(materialsByEvent[ev.EventID]))
		for _, mat := range materialsByEvent[ev.EventID] {
			decision := models.EvaluateMaterialAccess(models.MaterialAccessCheckInput{
				Policy:         mat.AccessPolicy,
				EventStatus:    ev.Status,
				EventIsPrivate: ev.IsPrivate,
				EventCompleted: isCompleted,
				InSeries:       true,
				InPublicSeries: true,
			})
			mats = append(mats, models.SeriesMaterialItem{
				ID:           mat.ID,
				Title:        mat.Title,
				MaterialType: mat.MaterialType,
				AccessPolicy: mat.AccessPolicy,
				CanOpen:      decision.Allowed,
				Reason:       decision.Reason,
			})
		}

		meetings = append(meetings, models.PublicSeriesMeeting{
			Position:          idx + 1,
			EventID:           ev.EventID,
			Slug:              ev.Slug,
			Title:             ev.Title,
			Speaker:           ev.Speaker,
			Location:          ev.Location,
			StartsAt:          ev.StartsAt,
			Timezone:          ev.Timezone,
			HijriDate:         ev.HijriDate,
			Price:             ev.Price,
			Status:            ev.Status,
			IsArchived:        ev.Status == models.EventStatusArchived,
			Phase:             phase,
			RegistrationState: regState,
			Reason:            regReason,
			Materials:         mats,
		})
	}

	effectiveVisibility, visibilityReason := models.ResolveSeriesEffectiveVisibility(series.IsPublic, false)
	return models.PublicSeriesDetail{
		ID:                  series.ID,
		Title:               series.Title,
		Slug:                series.Slug,
		Description:         series.Description,
		Syllabus:            series.Syllabus,
		EffectiveVisibility: effectiveVisibility,
		VisibilityReason:    visibilityReason,
		CertificateEnabled:  series.CertificateEnabled,
		ThresholdPercent:    series.CertificateThreshold,
		Meetings:            meetings,
	}, nil
}

// GetPublicMaterialForOpen authorizes and resolves a single public material inside a public series.
func (r *PublicSeriesRepository) GetPublicMaterialForOpen(ctx context.Context, slug string, materialID uuid.UUID) (models.MaterialOpenResult, error) {
	var (
		res       models.MaterialOpenResult
		policy    string
		evStatus  string
		evPrivate bool
		seriesID  uuid.UUID
	)
	err := r.queryRowContext(ctx, `
		SELECT s.id, m.id, m.title, m.material_type, m.external_url, m.file_name, m.original_name,
		       m.access_policy, e.status, e.is_private
		FROM event_materials m
		JOIN events e ON e.id = m.event_id
		JOIN event_series_items i ON i.event_id = e.id
		JOIN event_series s ON s.id = i.series_id
		WHERE s.slug = $1
		  AND s.deleted_at IS NULL
		  AND s.is_public = true
		  AND m.id = $2
		  AND NOT EXISTS (
		      SELECT 1 FROM event_series_items i2
		      JOIN events e2 ON e2.id = i2.event_id
		      WHERE i2.series_id = s.id AND e2.status <> 'draft' AND e2.is_private = true
		  )`,
		slug, materialID,
	).Scan(
		&seriesID, &res.MaterialID, &res.Title, &res.MaterialType,
		&res.ExternalURL, &res.FileName, &res.OriginalName,
		&policy, &evStatus, &evPrivate,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return models.MaterialOpenResult{}, apperr.New(apperr.KindNotFound, "Materi tidak ditemukan.")
	}
	if err != nil {
		return models.MaterialOpenResult{}, err
	}

	decision := models.EvaluateMaterialAccess(models.MaterialAccessCheckInput{
		Policy:         policy,
		EventStatus:    evStatus,
		EventIsPrivate: evPrivate,
		InSeries:       true,
		InPublicSeries: true,
	})
	if !decision.Allowed {
		return models.MaterialOpenResult{}, apperr.New(apperr.KindForbidden, "Materi ini tidak tersedia untuk akses publik.")
	}
	if policy != models.MaterialAccessPublic {
		return models.MaterialOpenResult{}, apperr.New(apperr.KindForbidden, "Materi ini tidak tersedia untuk akses publik.")
	}
	return res, nil
}

func (r *PublicSeriesRepository) listPublicSeriesMeetings(ctx context.Context, seriesID uuid.UUID) ([]publicSeriesMeetingRow, error) {
	rows, err := r.queryContext(ctx, `
		SELECT e.id, i.position, e.slug, e.title, e.speaker, e.location,
		       e.starts_at, e.timezone, e.hijri_date, e.price, e.status, e.is_private, i.completed_at,
		       e.registration_opens_at, e.registration_closes_at, e.capacity,
		       (SELECT count(*) FROM registrations r
		        WHERE r.event_id = e.id AND r.approval_status = 'approved' AND r.cancelled_at IS NULL),
		       (SELECT count(*) FROM waitlist_entries w
		        WHERE w.event_id = e.id AND `+activeWaitlistOfferCondition+`)
		FROM event_series_items i
		JOIN events e ON e.id = i.event_id
		WHERE i.series_id = $1
		ORDER BY i.position ASC, e.id ASC`,
		seriesID,
	)
	if err != nil {
		return nil, err
	}
	return collectRows(rows, func(row rowScanner) (publicSeriesMeetingRow, error) {
		var m publicSeriesMeetingRow
		err := row.Scan(
			&m.EventID, &m.Position, &m.Slug, &m.Title, &m.Speaker, &m.Location,
			&m.StartsAt, &m.Timezone, &m.HijriDate, &m.Price, &m.Status, &m.IsPrivate, &m.CompletedAt,
			&m.OpensAt, &m.ClosesAt, &m.Capacity, &m.Registered, &m.WaitlistOffered,
		)
		return m, err
	})
}

func listPortalMaterialsByEvents(ctx context.Context, base BaseRepository, eventIDs []uuid.UUID) (map[uuid.UUID][]portalMaterialRow, error) {
	result := make(map[uuid.UUID][]portalMaterialRow)
	if len(eventIDs) == 0 {
		return result, nil
	}
	rows, err := base.queryContext(ctx, `
		SELECT id, event_id, title, material_type, access_policy, sort_order
		FROM event_materials
		WHERE event_id = ANY($1)
		ORDER BY sort_order ASC, created_at ASC, id ASC`,
		pq.Array(eventIDs),
	)
	if err != nil {
		return nil, err
	}
	items, err := collectRows(rows, func(row rowScanner) (portalMaterialRow, error) {
		var m portalMaterialRow
		err := row.Scan(&m.ID, &m.EventID, &m.Title, &m.MaterialType, &m.AccessPolicy, &m.SortOrder)
		return m, err
	})
	if err != nil {
		return nil, err
	}
	for _, m := range items {
		result[m.EventID] = append(result[m.EventID], m)
	}
	return result, nil
}
