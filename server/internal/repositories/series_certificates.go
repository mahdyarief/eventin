package repositories

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"

	"eventin/internal/lib/apperr"
	"eventin/internal/models"
)

// IssueCertificates persists certificates for eligible attendees in a series,
// preserving existing snapshots when a certificate has already been issued.
func (r *EventSeriesRepository) IssueCertificates(ctx context.Context, seriesID uuid.UUID) (models.IssueCertificatesResult, error) {
	series, err := r.Get(ctx, seriesID)
	if err != nil {
		return models.IssueCertificatesResult{}, err
	}
	if !series.CertificateEnabled {
		return models.IssueCertificatesResult{}, apperr.New(apperr.KindBadRequest, "Penerbitan sertifikat sedang dinonaktifkan untuk seri ini.")
	}
	summary, err := r.AttendanceSummary(ctx, seriesID)
	if err != nil {
		return models.IssueCertificatesResult{}, err
	}
	if summary.TotalSessions == 0 {
		return models.IssueCertificatesResult{}, apperr.New(apperr.KindBadRequest, "Belum ada pertemuan aktif yang terhubung ke seri ini.")
	}

	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return models.IssueCertificatesResult{}, err
	}
	defer tx.Rollback()

	if _, err := lockSeriesForUpdate(ctx, tx, seriesID, nil); err != nil {
		return models.IssueCertificatesResult{}, err
	}

	now := time.Now().UTC()
	issuedCount := 0
	skippedCount := 0
	for _, row := range summary.Rows {
		if !row.Eligible {
			continue
		}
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
			certID, seriesID, models.NormalizeEmail(row.Email), strings.TrimSpace(row.Name),
			row.AttendedCount, row.TotalSessions, row.AttendancePercent,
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
	if err := tx.Commit(); err != nil {
		return models.IssueCertificatesResult{}, err
	}
	certs, err := r.ListCertificates(ctx, seriesID)
	if err != nil {
		return models.IssueCertificatesResult{}, err
	}
	return models.IssueCertificatesResult{
		Certificates:      certs,
		IssuedCount:       issuedCount,
		SkippedCount:      skippedCount,
		TotalCertificates: len(certs),
	}, nil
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
