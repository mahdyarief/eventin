package repositories

import (
	"context"
	"fmt"
	"sort"
	"strings"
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
	s.slug, s.title, s.description,
	s.certificate_threshold_percent, s.certificate_enabled,
	s.certificate_signer_name, s.certificate_signer_title, s.theme_color,
	(SELECT count(*) FROM event_series_items i WHERE i.series_id = s.id) AS events_count,
	(SELECT count(*) FROM series_certificates c WHERE c.series_id = s.id) AS certificates_count`

func scanEventSeries(row rowScanner) (models.EventSeries, error) {
	var s models.EventSeries
	err := row.Scan(
		&s.ID, &s.CreatedAt, &s.UpdatedAt, &s.DeletedAt,
		&s.Slug, &s.Title, &s.Description,
		&s.CertificateThresholdPercent, &s.CertificateEnabled,
		&s.CertificateSignerName, &s.CertificateSignerTitle, &s.ThemeColor,
		&s.EventsCount, &s.CertificatesCount,
	)
	return s, translateNotFound("seri kajian", err)
}

func scanEventSeriesItem(row rowScanner) (models.EventSeriesItem, error) {
	var item models.EventSeriesItem
	err := row.Scan(
		&item.SeriesID, &item.EventID, &item.Position,
		&item.Slug, &item.Title, &item.StartsAt, &item.Timezone, &item.Status,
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
	series.Events = items
	return series, nil
}

func (r *EventSeriesRepository) ListEvents(ctx context.Context, seriesID uuid.UUID) ([]models.EventSeriesItem, error) {
	rows, err := r.queryContext(ctx, `
		SELECT i.series_id, i.event_id, i.position,
		       e.slug, e.title, e.starts_at, e.timezone, e.status
		FROM event_series_items i
		JOIN events e ON e.id = i.event_id
		WHERE i.series_id = $1
		ORDER BY i.position ASC, e.starts_at ASC`,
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
			id, slug, title, description,
			certificate_threshold_percent, certificate_enabled,
			certificate_signer_name, certificate_signer_title, theme_color
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
		s.ID, s.Slug, s.Title, s.Description,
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
		    certificate_threshold_percent = $5,
		    certificate_enabled = $6,
		    certificate_signer_name = $7,
		    certificate_signer_title = $8,
		    theme_color = $9,
		    updated_at = now()
		WHERE id = $1 AND deleted_at IS NULL`,
		s.ID, s.Slug, s.Title, s.Description,
		s.CertificateThresholdPercent, s.CertificateEnabled,
		s.CertificateSignerName, s.CertificateSignerTitle, s.ThemeColor,
	)
	if err != nil {
		return translateUnique(err, "slug seri sudah digunakan")
	}
	return requireAffected(res, "seri kajian")
}

func (r *EventSeriesRepository) Delete(ctx context.Context, id uuid.UUID) error {
	res, err := r.execContext(ctx, `
		UPDATE event_series
		SET deleted_at = now(), updated_at = now()
		WHERE id = $1 AND deleted_at IS NULL`,
		id,
	)
	if err != nil {
		return err
	}
	return requireAffected(res, "seri kajian")
}

// SetEvents replaces the ordered events linked to a series inside one transaction.
func (r *EventSeriesRepository) SetEvents(ctx context.Context, seriesID uuid.UUID, eventIDs []uuid.UUID) ([]models.EventSeriesItem, error) {
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var exists bool
	if err := tx.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM event_series WHERE id = $1 AND deleted_at IS NULL)`, seriesID).Scan(&exists); err != nil {
		return nil, err
	}
	if !exists {
		return nil, apperr.New(apperr.KindNotFound, "seri kajian tidak ditemukan")
	}

	if _, err := tx.ExecContext(ctx, `DELETE FROM event_series_items WHERE series_id = $1`, seriesID); err != nil {
		return nil, err
	}

	seen := make(map[uuid.UUID]struct{}, len(eventIDs))
	pos := 1
	for _, eventID := range eventIDs {
		if _, dup := seen[eventID]; dup {
			continue
		}
		seen[eventID] = struct{}{}
		_, err := tx.ExecContext(ctx, `
			INSERT INTO event_series_items (series_id, event_id, position)
			VALUES ($1, $2, $3)`,
			seriesID, eventID, pos,
		)
		if err != nil {
			if mapped := translateUnique(err, "salah satu acara sudah terhubung ke seri lain"); mapped != err {
				return nil, mapped
			}
			return nil, translateForeignKey(err, "acara tidak ditemukan")
		}
		pos++
	}

	if _, err := tx.ExecContext(ctx, `UPDATE event_series SET updated_at = now() WHERE id = $1`, seriesID); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return r.ListEvents(ctx, seriesID)
}

type seriesAttendanceRecord struct {
	email     string
	name      string
	eventID   uuid.UUID
	attended  bool
	createdAt time.Time
}

type seriesAttendeeIdentity struct {
	email string
	name  string
}

func newSeriesAttendeeIdentity(email, name string) seriesAttendeeIdentity {
	return seriesAttendeeIdentity{
		email: models.NormalizeEmail(email),
		name:  models.NormalizeAttendeeName(name),
	}
}

func summarizeSeriesAttendance(
	series models.EventSeries,
	totalSessions int,
	records []seriesAttendanceRecord,
	certs []models.SeriesCertificate,
) models.SeriesAttendanceSummary {
	summary := models.SeriesAttendanceSummary{
		SeriesID:                    series.ID,
		Title:                       series.Title,
		TotalSessions:               totalSessions,
		CertificateThresholdPercent: series.CertificateThresholdPercent,
		CertificateEnabled:          series.CertificateEnabled,
		Rows:                        []models.SeriesAttendanceRow{},
	}
	if totalSessions == 0 {
		return summary
	}

	certByIdentity := make(map[seriesAttendeeIdentity]models.SeriesCertificate, len(certs))
	for _, cert := range certs {
		certByIdentity[newSeriesAttendeeIdentity(cert.Email, cert.AttendeeName)] = cert
	}

	type accumulator struct {
		name           string
		attendedEvents map[uuid.UUID]struct{}
	}
	byIdentity := make(map[seriesAttendeeIdentity]*accumulator)
	for _, rec := range records {
		identity := newSeriesAttendeeIdentity(rec.email, rec.name)
		if identity.email == "" {
			continue
		}
		acc, ok := byIdentity[identity]
		if !ok {
			acc = &accumulator{attendedEvents: make(map[uuid.UUID]struct{})}
			byIdentity[identity] = acc
		}
		if name := strings.TrimSpace(rec.name); name != "" && acc.name == "" {
			acc.name = name
		}
		if rec.attended {
			acc.attendedEvents[rec.eventID] = struct{}{}
		}
	}

	result := make([]models.SeriesAttendanceRow, 0, len(byIdentity))
	for identity, acc := range byIdentity {
		attendedIDs := make([]string, 0, len(acc.attendedEvents))
		for id := range acc.attendedEvents {
			attendedIDs = append(attendedIDs, id.String())
		}
		sort.Strings(attendedIDs)

		attendedCount := len(attendedIDs)
		percent := models.ComputeAttendancePercent(attendedCount, totalSessions)
		eligible := models.IsEligibleForCertificate(attendedCount, totalSessions, series.CertificateThresholdPercent)
		if eligible {
			summary.EligibleCount++
		}

		row := models.SeriesAttendanceRow{
			Email:             identity.email,
			Name:              acc.name,
			AttendedCount:     attendedCount,
			TotalSessions:     totalSessions,
			AttendancePercent: percent,
			Eligible:          eligible,
			AttendedEventIDs:  attendedIDs,
		}
		if cert, ok := certByIdentity[identity]; ok {
			certID := cert.ID
			issuedAt := cert.IssuedAt
			row.CertificateID = &certID
			row.CertificateNumber = cert.CertificateNumber
			row.IssuedAt = &issuedAt
			summary.IssuedCount++
		}
		result = append(result, row)
	}

	sort.Slice(result, func(i, j int) bool {
		if result[i].AttendedCount != result[j].AttendedCount {
			return result[i].AttendedCount > result[j].AttendedCount
		}
		if result[i].Name != result[j].Name {
			return result[i].Name < result[j].Name
		}
		return result[i].Email < result[j].Email
	})
	summary.Rows = result
	return summary
}

// AttendanceSummary calculates cross-event attendance grouped by normalized email and attendee name.
func (r *EventSeriesRepository) AttendanceSummary(ctx context.Context, seriesID uuid.UUID) (models.SeriesAttendanceSummary, error) {
	series, err := r.Get(ctx, seriesID)
	if err != nil {
		return models.SeriesAttendanceSummary{}, err
	}

	activeEvents := make([]models.EventSeriesItem, 0, len(series.Events))
	for _, item := range series.Events {
		if item.Status != models.EventStatusCancelled {
			activeEvents = append(activeEvents, item)
		}
	}
	totalSessions := len(activeEvents)
	if totalSessions == 0 {
		return summarizeSeriesAttendance(series, 0, nil, nil), nil
	}

	rows, err := r.queryContext(ctx, `
		SELECT lower(trim(r.email)) AS norm_email,
		       r.name,
		       r.event_id,
		       (c.ticket_id IS NOT NULL AND c.status IN ('checked_in', 'checked_out')) AS attended,
		       r.created_at
		FROM event_series_items i
		JOIN events e ON e.id = i.event_id
		JOIN registrations r ON r.event_id = i.event_id
		JOIN tickets t ON t.registration_id = r.id
		LEFT JOIN checkins c ON c.ticket_id = t.id
		WHERE i.series_id = $1
		  AND e.status <> 'cancelled'
		  AND r.cancelled_at IS NULL
		  AND t.revoked_at IS NULL
		ORDER BY r.created_at ASC`,
		seriesID,
	)
	if err != nil {
		return models.SeriesAttendanceSummary{}, err
	}
	records, err := collectRows(rows, func(row rowScanner) (seriesAttendanceRecord, error) {
		var rec seriesAttendanceRecord
		err := row.Scan(&rec.email, &rec.name, &rec.eventID, &rec.attended, &rec.createdAt)
		return rec, err
	})
	if err != nil {
		return models.SeriesAttendanceSummary{}, err
	}

	certs, err := r.ListCertificates(ctx, seriesID)
	if err != nil {
		return models.SeriesAttendanceSummary{}, err
	}
	return summarizeSeriesAttendance(series, totalSessions, records, certs), nil
}

// IssueCertificates persists certificates for all eligible attendees in a series.
func (r *EventSeriesRepository) IssueCertificates(ctx context.Context, seriesID uuid.UUID) ([]models.SeriesCertificate, error) {
	series, err := r.Get(ctx, seriesID)
	if err != nil {
		return nil, err
	}
	if !series.CertificateEnabled {
		return nil, apperr.New(apperr.KindBadRequest, "Penerbitan sertifikat sedang dinonaktifkan untuk seri ini.")
	}
	summary, err := r.AttendanceSummary(ctx, seriesID)
	if err != nil {
		return nil, err
	}
	if summary.TotalSessions == 0 {
		return nil, apperr.New(apperr.KindBadRequest, "Belum ada pertemuan aktif yang terhubung ke seri ini.")
	}

	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	now := time.Now().UTC()
	for _, row := range summary.Rows {
		if !row.Eligible {
			continue
		}
		certID, err := uuid.NewV7()
		if err != nil {
			return nil, err
		}
		number := models.FormatCertificateNumber(series.Slug, now, certID)
		_, err = tx.ExecContext(ctx, `
			INSERT INTO series_certificates (
				id, series_id, email, attendee_name,
				attended_count, total_sessions, attendance_percent,
				certificate_number, issued_at
			) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
			ON CONFLICT (series_id, lower(trim(email)), lower(regexp_replace(trim(attendee_name), '\s+', ' ', 'g'))) DO UPDATE
			SET attended_count = EXCLUDED.attended_count,
			    total_sessions = EXCLUDED.total_sessions,
			    attendance_percent = EXCLUDED.attendance_percent`,
			certID, seriesID, models.NormalizeEmail(row.Email), strings.TrimSpace(row.Name),
			row.AttendedCount, row.TotalSessions, row.AttendancePercent,
			number, now,
		)
		if err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return r.ListCertificates(ctx, seriesID)
}

func (r *EventSeriesRepository) ListCertificates(ctx context.Context, seriesID uuid.UUID) ([]models.SeriesCertificate, error) {
	rows, err := r.queryContext(ctx, `
		SELECT id, series_id, email, attendee_name,
		       attended_count, total_sessions, attendance_percent,
		       certificate_number, issued_at
		FROM series_certificates
		WHERE series_id = $1
		ORDER BY issued_at DESC, attendee_name ASC`,
		seriesID,
	)
	if err != nil {
		return nil, err
	}
	return collectRows(rows, scanSeriesCertificate)
}

func (r *EventSeriesRepository) GetCertificate(ctx context.Context, seriesID, certificateID uuid.UUID) (models.SeriesCertificate, error) {
	row := r.queryRowContext(ctx, `
		SELECT id, series_id, email, attendee_name,
		       attended_count, total_sessions, attendance_percent,
		       certificate_number, issued_at
		FROM series_certificates
		WHERE series_id = $1 AND id = $2`,
		seriesID, certificateID,
	)
	return scanSeriesCertificate(row)
}
