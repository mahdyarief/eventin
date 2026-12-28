package repositories

import (
	"context"
	"sort"
	"strings"

	"github.com/google/uuid"

	"eventin/internal/models"
)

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
		RequiredSessions:            models.RequiredSessionsForCertificate(totalSessions, series.CertificateThresholdPercent),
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
		if models.IsCountedSeriesEventStatus(item.Status) {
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
		  AND e.status IN ('published', 'closed', 'archived')
		  AND r.approval_status = 'approved'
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
