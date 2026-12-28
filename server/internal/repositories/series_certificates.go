package repositories

import (
	"context"
	"database/sql"
	"strings"
	"time"

	"github.com/google/uuid"

	"eventin/internal/lib/apperr"
	"eventin/internal/models"
)

type seriesAttendanceRecord struct {
	registrationID uuid.UUID
	email          string
	name           string
	eventID        uuid.UUID
	attended       bool
	createdAt      time.Time
}

type certificateCandidate struct {
	email             string
	name              string
	attendedCount     int
	totalSessions     int
	attendancePercent int
}

// selectCertificateCandidates derives eligible certificate recipients while deferring
// any identity that has multiple active approved registrations for the same event.
func selectCertificateCandidates(
	series models.EventSeries,
	totalSessions int,
	records []seriesAttendanceRecord,
) (candidates []certificateCandidate, deferredConflicts int) {
	if totalSessions == 0 {
		return nil, 0
	}
	regsByIdentityEvent := make(map[seriesAttendeeIdentity]map[uuid.UUID]map[uuid.UUID]struct{})
	for _, rec := range records {
		if rec.registrationID == uuid.Nil {
			continue
		}
		identity := newSeriesAttendeeIdentity(rec.email, rec.name)
		if identity.email == "" {
			continue
		}
		byEvent, ok := regsByIdentityEvent[identity]
		if !ok {
			byEvent = make(map[uuid.UUID]map[uuid.UUID]struct{})
			regsByIdentityEvent[identity] = byEvent
		}
		regs, ok := byEvent[rec.eventID]
		if !ok {
			regs = make(map[uuid.UUID]struct{})
			byEvent[rec.eventID] = regs
		}
		regs[rec.registrationID] = struct{}{}
	}

	summary := summarizeSeriesAttendance(series, totalSessions, records, nil)
	for _, row := range summary.Rows {
		if !row.Eligible {
			continue
		}
		identity := newSeriesAttendeeIdentity(row.Email, row.Name)
		conflicted := false
		for _, regs := range regsByIdentityEvent[identity] {
			if len(regs) > 1 {
				conflicted = true
				break
			}
		}
		if conflicted {
			deferredConflicts++
			continue
		}
		candidates = append(candidates, certificateCandidate{
			email:             row.Email,
			name:              row.Name,
			attendedCount:     row.AttendedCount,
			totalSessions:     row.TotalSessions,
			attendancePercent: row.AttendancePercent,
		})
	}
	return candidates, deferredConflicts
}

// IssueCertificates persists certificates for eligible attendees in a series,
// recomputing eligibility inside a locked transaction, deferring conflicting
// identities, and preserving existing snapshots when a certificate has already been issued.
func (r *EventSeriesRepository) IssueCertificates(ctx context.Context, seriesID uuid.UUID) (models.IssueCertificatesResult, error) {
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return models.IssueCertificatesResult{}, err
	}
	defer tx.Rollback()

	if _, err := lockSeriesForUpdate(ctx, tx, seriesID, nil); err != nil {
		return models.IssueCertificatesResult{}, err
	}

	var series models.EventSeries
	err = tx.QueryRowContext(ctx, `
		SELECT id, slug, title, certificate_threshold_percent, certificate_enabled
		FROM event_series
		WHERE id = $1 AND deleted_at IS NULL`,
		seriesID,
	).Scan(&series.ID, &series.Slug, &series.Title, &series.CertificateThresholdPercent, &series.CertificateEnabled)
	if err != nil {
		return models.IssueCertificatesResult{}, translateNotFound("seri kajian", err)
	}
	if !series.CertificateEnabled {
		return models.IssueCertificatesResult{}, apperr.New(apperr.KindBadRequest, "Penerbitan sertifikat sedang dinonaktifkan untuk seri ini.")
	}

	var totalSessions int
	if err := tx.QueryRowContext(ctx, `
		SELECT count(*)
		FROM event_series_items i
		JOIN events e ON e.id = i.event_id
		WHERE i.series_id = $1
		  AND e.status IN ('published', 'closed', 'archived')`,
		seriesID,
	).Scan(&totalSessions); err != nil {
		return models.IssueCertificatesResult{}, err
	}
	if totalSessions == 0 {
		return models.IssueCertificatesResult{}, apperr.New(apperr.KindBadRequest, "Belum ada pertemuan aktif yang terhubung ke seri ini.")
	}

	rows, err := tx.QueryContext(ctx, `
		SELECT r.id,
		       lower(trim(r.email)) AS norm_email,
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
		  AND e.status IN ('published', 'closed', 'archived')
		  AND r.approval_status = 'approved'
		  AND r.cancelled_at IS NULL
		  AND t.revoked_at IS NULL
		ORDER BY r.created_at ASC`,
		seriesID,
	)
	if err != nil {
		return models.IssueCertificatesResult{}, err
	}
	records, err := collectRows(rows, func(row rowScanner) (seriesAttendanceRecord, error) {
		var rec seriesAttendanceRecord
		err := row.Scan(&rec.registrationID, &rec.email, &rec.name, &rec.eventID, &rec.attended, &rec.createdAt)
		return rec, err
	})
	if err != nil {
		return models.IssueCertificatesResult{}, err
	}

	candidates, _ := selectCertificateCandidates(series, totalSessions, records)

	now := time.Now().UTC()
	issuedCount := 0
	skippedCount := 0
	for _, candidate := range candidates {
		certID, err := uuid.NewV7()
		if err != nil {
			return models.IssueCertificatesResult{}, err
		}
		number := models.FormatCertificateNumber(series.Slug, now, certID)
		res, err := tx.ExecContext(ctx, `
			INSERT INTO series_certificates (
				id, series_id, email, attendee_name,
				attended_count, total_sessions, attendance_percent,
				certificate_number, issued_at
			) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
			ON CONFLICT (series_id, lower(trim(email)), lower(regexp_replace(trim(attendee_name), '\s+', ' ', 'g'))) DO NOTHING`,
			certID, seriesID, models.NormalizeEmail(candidate.email), strings.TrimSpace(candidate.name),
			candidate.attendedCount, candidate.totalSessions, candidate.attendancePercent,
			number, now,
		)
		if err != nil {
			return models.IssueCertificatesResult{}, err
		}
		affected, err := res.RowsAffected()
		if err != nil {
			return models.IssueCertificatesResult{}, err
		}
		if affected > 0 {
			issuedCount++
		} else {
			skippedCount++
		}
	}

	certs, err := listCertificatesTx(ctx, tx, seriesID)
	if err != nil {
		return models.IssueCertificatesResult{}, err
	}
	if err := tx.Commit(); err != nil {
		return models.IssueCertificatesResult{}, err
	}
	return models.IssueCertificatesResult{
		Certificates:      certs,
		IssuedCount:       issuedCount,
		SkippedCount:      skippedCount,
		TotalCertificates: len(certs),
	}, nil
}

func listCertificatesTx(ctx context.Context, tx *sql.Tx, seriesID uuid.UUID) ([]models.SeriesCertificate, error) {
	rows, err := tx.QueryContext(ctx, `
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
