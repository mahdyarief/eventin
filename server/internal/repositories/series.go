package repositories

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"eventin/internal/lib/apperr"
	"eventin/internal/models"
)

// EventSeriesRepository manages event series, linked events, attendance, and certificates.
type EventSeriesRepository struct {
	BaseRepository
}

const eventSeriesColumns = `
	s.id, s.created_at, s.updated_at, s.deleted_at,
	s.slug, s.title, s.description, s.syllabus, s.is_public,
	s.certificate_threshold_percent, s.certificate_enabled,
	s.certificate_signer_name, s.certificate_signer_title, s.theme_color,
	(SELECT count(*) FROM event_series_items i WHERE i.series_id = s.id) AS events_count,
	(SELECT count(*) FROM series_certificates c WHERE c.series_id = s.id) AS certificates_count,
	EXISTS (
		SELECT 1 FROM event_series_items i2
		JOIN events e2 ON e2.id = i2.event_id
		WHERE i2.series_id = s.id AND e2.status <> 'draft' AND e2.is_private = true
	) AS has_private_non_draft`

func scanEventSeries(row rowScanner) (models.EventSeries, error) {
	var (
		s                  models.EventSeries
		hasPrivateNonDraft bool
	)
	err := row.Scan(
		&s.ID, &s.CreatedAt, &s.UpdatedAt, &s.DeletedAt,
		&s.Slug, &s.Title, &s.Description, &s.Syllabus, &s.IsPublic,
		&s.CertificateThresholdPercent, &s.CertificateEnabled,
		&s.CertificateSignerName, &s.CertificateSignerTitle, &s.ThemeColor,
		&s.EventsCount, &s.CertificatesCount, &hasPrivateNonDraft,
	)
	if err == nil {
		s.EffectiveVisibility, s.VisibilityReason = models.ResolveSeriesEffectiveVisibility(s.IsPublic, hasPrivateNonDraft)
	}
	return s, translateNotFound("seri kajian", err)
}

func scanEventSeriesItem(row rowScanner) (models.EventSeriesItem, error) {
	var item models.EventSeriesItem
	err := row.Scan(
		&item.SeriesID, &item.EventID, &item.Position, &item.CompletedAt,
		&item.Slug, &item.Title, &item.StartsAt, &item.Timezone, &item.HijriDate, &item.Status,
	)
	return item, err
}

func scanSeriesCertificate(row rowScanner) (models.SeriesCertificate, error) {
	var c models.SeriesCertificate
	err := row.Scan(
		&c.ID, &c.SeriesID, &c.Email, &c.AttendeeName,
		&c.AttendedCount, &c.TotalSessions, &c.AttendancePercent,
		&c.CertificateNumber, &c.IssuedAt,
	)
	return c, translateNotFound("sertifikat", err)
}

var eventSeriesSortColumns = map[string]string{
	"title":      "s.title",
	"slug":       "s.slug",
	"created_at": "s.created_at",
	"updated_at": "s.updated_at",
}

func eventSeriesFilters(p ListParams) *whereBuilder {
	w := newWhere(`s.deleted_at IS NULL`)
	w.search(p.Search, "s.title", "s.slug", "s.description")
	return w
}

func (r *EventSeriesRepository) List(ctx context.Context, p ListParams) ([]models.EventSeries, error) {
	where, args, limit, offset := eventSeriesFilters(p).page(p)
	query := fmt.Sprintf(`
		SELECT %s
		FROM event_series s
		WHERE %s
		ORDER BY %s
		LIMIT $%d OFFSET $%d`,
		eventSeriesColumns, where,
		resolveOrder(p.Sorted, eventSeriesSortColumns, "s.created_at DESC"), limit, offset)
	rows, err := r.queryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	return collectRows(rows, scanEventSeries)
}

func (r *EventSeriesRepository) Count(ctx context.Context, p ListParams) (int64, error) {
	return r.countRows(ctx, "event_series s", eventSeriesFilters(p))
}

func (r *EventSeriesRepository) Get(ctx context.Context, id uuid.UUID) (models.EventSeries, error) {
	query := fmt.Sprintf(`SELECT %s FROM event_series s WHERE s.id = $1 AND s.deleted_at IS NULL`, eventSeriesColumns)
	series, err := scanEventSeries(r.queryRowContext(ctx, query, id))
	if err != nil {
		return models.EventSeries{}, err
	}
	items, err := r.ListEvents(ctx, id)
	if err != nil {
		return models.EventSeries{}, err
	}
	series.Events = append(make([]models.EventSeriesItem, 0, len(items)), items...)
	return series, nil
}

func (r *EventSeriesRepository) ListEvents(ctx context.Context, seriesID uuid.UUID) ([]models.EventSeriesItem, error) {
	rows, err := r.queryContext(ctx, `
		SELECT i.series_id, i.event_id, i.position, i.completed_at,
		       e.slug, e.title, e.starts_at, e.timezone, e.hijri_date, e.status
		FROM event_series_items i
		JOIN events e ON e.id = i.event_id
		WHERE i.series_id = $1
		ORDER BY i.position ASC, i.event_id ASC`,
		seriesID,
	)
	if err != nil {
		return nil, err
	}
	return collectRows(rows, scanEventSeriesItem)
}

func (r *EventSeriesRepository) Insert(ctx context.Context, s models.EventSeries) error {
	_, err := r.execContext(ctx, `
		INSERT INTO event_series (
			id, slug, title, description, syllabus, is_public,
			certificate_threshold_percent, certificate_enabled,
			certificate_signer_name, certificate_signer_title, theme_color
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`,
		s.ID, s.Slug, s.Title, s.Description, s.Syllabus, s.IsPublic,
		s.CertificateThresholdPercent, s.CertificateEnabled,
		s.CertificateSignerName, s.CertificateSignerTitle, s.ThemeColor,
	)
	return translateUnique(err, "slug seri sudah digunakan")
}

func (r *EventSeriesRepository) Update(ctx context.Context, s models.EventSeries) error {
	res, err := r.execContext(ctx, `
		UPDATE event_series
		SET slug = $2,
		    title = $3,
		    description = $4,
		    syllabus = $5,
		    is_public = $6,
		    certificate_threshold_percent = $7,
		    certificate_enabled = $8,
		    certificate_signer_name = $9,
		    certificate_signer_title = $10,
		    theme_color = $11,
		    updated_at = now()
		WHERE id = $1 AND deleted_at IS NULL`,
		s.ID, s.Slug, s.Title, s.Description, s.Syllabus, s.IsPublic,
		s.CertificateThresholdPercent, s.CertificateEnabled,
		s.CertificateSignerName, s.CertificateSignerTitle, s.ThemeColor,
	)
	if err != nil {
		return translateUnique(err, "slug seri sudah digunakan")
	}
	return requireAffected(res, "seri kajian")
}

func (r *EventSeriesRepository) ListEventLinks(ctx context.Context) ([]models.EventSeriesLink, error) {
	rows, err := r.queryContext(ctx, `
		SELECT i.event_id, i.series_id, s.title
		FROM event_series_items i
		JOIN event_series s ON s.id = i.series_id
		WHERE s.deleted_at IS NULL`,
	)
	if err != nil {
		return nil, err
	}
	return collectRows(rows, func(row rowScanner) (models.EventSeriesLink, error) {
		var link models.EventSeriesLink
		err := row.Scan(&link.EventID, &link.SeriesID, &link.SeriesTitle)
		return link, err
	})
}

// Delete soft-deletes a series when it has no certificates, completed sessions, or check-ins.
func (r *EventSeriesRepository) Delete(ctx context.Context, id uuid.UUID) error {
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := lockSeriesForUpdate(ctx, tx, id, nil); err != nil {
		return err
	}
	var hasHistory bool
	err = tx.QueryRowContext(ctx, `
		SELECT EXISTS (SELECT 1 FROM series_certificates WHERE series_id = $1)
		    OR EXISTS (SELECT 1 FROM event_series_items WHERE series_id = $1 AND completed_at IS NOT NULL)
		    OR EXISTS (
		        SELECT 1
		        FROM event_series_items i
		        JOIN registrations r ON r.event_id = i.event_id
		        JOIN tickets t ON t.registration_id = r.id
		        JOIN checkins c ON c.ticket_id = t.id
		        WHERE i.series_id = $1 AND c.status IN ('checked_in', 'checked_out')
		    )`, id).Scan(&hasHistory)
	if err != nil {
		return err
	}
	if hasHistory {
		return apperr.New(apperr.KindConflict, "Seri memiliki riwayat sertifikat, sesi selesai, atau check-in. Sembunyikan dari publik sebagai gantinya.")
	}

	res, err := tx.ExecContext(ctx, `
		UPDATE event_series
		SET deleted_at = now(),
		    updated_at = now(),
		    slug = slug || '-deleted-' || substr(replace(id::text, '-', ''), 1, 8)
		WHERE id = $1 AND deleted_at IS NULL`,
		id,
	)
	if err != nil {
		return err
	}
	if err := requireAffected(res, "seri kajian"); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM event_series_items WHERE series_id = $1`, id); err != nil {
		return err
	}
	return tx.Commit()
}

// SetEvents synchronizes ordered events linked to a series inside one transaction,
// preserving completed_at for retained events and rejecting removal of completed or checked-in events.
func (r *EventSeriesRepository) SetEvents(ctx context.Context, seriesID uuid.UUID, eventIDs []uuid.UUID, expectedUpdatedAt *time.Time) ([]models.EventSeriesItem, error) {
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if _, err := lockSeriesForUpdate(ctx, tx, seriesID, expectedUpdatedAt); err != nil {
		return nil, err
	}

	orderedIDs := dedupeUUIDs(eventIDs)
	keepSet := make(map[uuid.UUID]struct{}, len(orderedIDs))
	for _, id := range orderedIDs {
		keepSet[id] = struct{}{}
	}

	existingRows, err := tx.QueryContext(ctx, `SELECT event_id, completed_at FROM event_series_items WHERE series_id = $1`, seriesID)
	if err != nil {
		return nil, err
	}
	removedIDs := make([]uuid.UUID, 0)
	for existingRows.Next() {
		var evID uuid.UUID
		var completedAt *time.Time
		if err := existingRows.Scan(&evID, &completedAt); err != nil {
			existingRows.Close()
			return nil, err
		}
		if _, keep := keepSet[evID]; keep {
			continue
		}
		if completedAt != nil {
			existingRows.Close()
			return nil, apperr.New(apperr.KindConflict, "Pertemuan yang sudah ditandai selesai tidak dapat dilepas dari seri.")
		}
		removedIDs = append(removedIDs, evID)
	}
	if err := existingRows.Err(); err != nil {
		existingRows.Close()
		return nil, err
	}
	existingRows.Close()

	for _, evID := range removedIDs {
		var hasCheckin bool
		err := tx.QueryRowContext(ctx, `
			SELECT EXISTS (
				SELECT 1
				FROM registrations r
				JOIN tickets t ON t.registration_id = r.id
				JOIN checkins c ON c.ticket_id = t.id
				WHERE r.event_id = $1 AND c.status IN ('checked_in', 'checked_out')
			)`, evID).Scan(&hasCheckin)
		if err != nil {
			return nil, err
		}
		if hasCheckin {
			return nil, apperr.New(apperr.KindConflict, "Pertemuan yang memiliki riwayat check-in tidak dapat dilepas dari seri.")
		}
		if _, err := tx.ExecContext(ctx, `
			UPDATE event_materials
			SET access_policy = 'attended', updated_at = clock_timestamp()
			WHERE event_id = $1 AND access_policy <> 'attended'`, evID); err != nil {
			return nil, err
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM event_series_items WHERE series_id = $1 AND event_id = $2`, seriesID, evID); err != nil {
			return nil, err
		}
	}

	for idx, eventID := range orderedIDs {
		if err := ensureEventIsSeriesTx(ctx, tx, eventID); err != nil {
			return nil, err
		}
		_, err := tx.ExecContext(ctx, `
			INSERT INTO event_series_items (series_id, event_id, position)
			VALUES ($1, $2, $3)
			ON CONFLICT (series_id, event_id)
			DO UPDATE SET position = EXCLUDED.position`,
			seriesID, eventID, idx+1,
		)
		if err != nil {
			if mapped := translateUnique(err, "salah satu acara sudah terhubung ke seri lain"); mapped != err {
				return nil, mapped
			}
			return nil, translateForeignKey(err, "acara tidak ditemukan")
		}
	}

	if _, err := tx.ExecContext(ctx, `UPDATE event_series SET updated_at = now() WHERE id = $1`, seriesID); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return r.ListEvents(ctx, seriesID)
}
