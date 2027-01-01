package repositories

import (
	"context"
	"database/sql"
	"errors"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"

	"eventin/internal/lib/apperr"
	"eventin/internal/models"
)

func lockSeriesForUpdate(ctx context.Context, tx *sql.Tx, seriesID uuid.UUID, expectedUpdatedAt *time.Time) (time.Time, error) {
	var updatedAt time.Time
	err := tx.QueryRowContext(ctx,
		`SELECT updated_at FROM event_series WHERE id = $1 AND deleted_at IS NULL FOR UPDATE`,
		seriesID,
	).Scan(&updatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return time.Time{}, apperr.New(apperr.KindNotFound, "seri kajian tidak ditemukan")
	}
	if err != nil {
		return time.Time{}, err
	}
	if expectedUpdatedAt != nil && !updatedAt.UTC().Truncate(time.Microsecond).Equal(expectedUpdatedAt.UTC().Truncate(time.Microsecond)) {
		return time.Time{}, apperr.New(apperr.KindConflict, "Data seri telah berubah. Muat ulang halaman lalu coba kembali.")
	}
	return updatedAt, nil
}

func dedupeUUIDs(ids []uuid.UUID) []uuid.UUID {
	seen := make(map[uuid.UUID]struct{}, len(ids))
	out := make([]uuid.UUID, 0, len(ids))
	for _, id := range ids {
		if id == uuid.Nil {
			continue
		}
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	return out
}

// SetEventCompletion marks or unmarks a linked event as completed within a locked series transaction.
func (r *EventSeriesRepository) SetEventCompletion(ctx context.Context, seriesID, eventID uuid.UUID, completed bool, expectedUpdatedAt *time.Time) error {
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := lockSeriesForUpdate(ctx, tx, seriesID, expectedUpdatedAt); err != nil {
		return err
	}

	var startsAt time.Time
	err = tx.QueryRowContext(ctx, `
		SELECT e.starts_at
		FROM event_series_items i
		JOIN events e ON e.id = i.event_id
		WHERE i.series_id = $1 AND i.event_id = $2`,
		seriesID, eventID,
	).Scan(&startsAt)
	if errors.Is(err, sql.ErrNoRows) {
		return apperr.New(apperr.KindNotFound, "Pertemuan tidak ditemukan dalam seri ini.")
	}
	if err != nil {
		return err
	}

	if completed && time.Now().Before(startsAt) {
		return apperr.New(apperr.KindBadRequest, "Pertemuan hanya dapat ditandai selesai setelah jadwal mulai.")
	}

	if completed {
		_, err = tx.ExecContext(ctx, `
			UPDATE event_series_items
			SET completed_at = COALESCE(completed_at, now())
			WHERE series_id = $1 AND event_id = $2`,
			seriesID, eventID,
		)
	} else {
		_, err = tx.ExecContext(ctx, `
			UPDATE event_series_items
			SET completed_at = NULL
			WHERE series_id = $1 AND event_id = $2`,
			seriesID, eventID,
		)
	}
	if err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE event_series SET updated_at = now() WHERE id = $1`, seriesID); err != nil {
		return err
	}
	return tx.Commit()
}

// MatrixFilter defines optional filtering and pagination parameters for the series attendance matrix.
type MatrixFilter struct {
	Search  string
	EventID *uuid.UUID
	Status  string
	Limit   int
	Offset  int
}

type seriesEvidenceRecord struct {
	registrationID uuid.UUID
	eventID        uuid.UUID
	email          string
	name           string
	approvalStatus string
	cancelled      bool
	revoked        bool
	attended       bool
	createdAt      time.Time
}

func (r *EventSeriesRepository) Matrix(ctx context.Context, seriesID uuid.UUID, filter MatrixFilter) (models.SeriesMatrix, error) {
	series, err := r.Get(ctx, seriesID)
	if err != nil {
		return models.SeriesMatrix{}, err
	}
	if len(series.Events) == 0 {
		return buildSeriesMatrix(series, nil, nil, nil, time.Now().UTC(), filter), nil
	}

	rows, err := r.queryContext(ctx, `
		SELECT r.id,
		       r.event_id,
		       lower(trim(r.email)) AS norm_email,
		       r.name,
		       r.approval_status,
		       (r.cancelled_at IS NOT NULL) AS cancelled,
		       (t.id IS NOT NULL AND t.revoked_at IS NOT NULL) AS revoked,
		       (
		           r.approval_status = 'approved'
		           AND r.cancelled_at IS NULL
		           AND t.id IS NOT NULL
		           AND t.revoked_at IS NULL
		           AND c.ticket_id IS NOT NULL
		           AND c.status IN ('checked_in', 'checked_out')
		       ) AS attended,
		       r.created_at
		FROM event_series_items i
		JOIN registrations r ON r.event_id = i.event_id
		LEFT JOIN tickets t ON t.registration_id = r.id
		LEFT JOIN checkins c ON c.ticket_id = t.id
		WHERE i.series_id = $1
		ORDER BY r.created_at ASC, r.id ASC`,
		seriesID,
	)
	if err != nil {
		return models.SeriesMatrix{}, err
	}
	evidence, err := collectRows(rows, func(row rowScanner) (seriesEvidenceRecord, error) {
		var rec seriesEvidenceRecord
		err := row.Scan(
			&rec.registrationID, &rec.eventID, &rec.email, &rec.name,
			&rec.approvalStatus, &rec.cancelled, &rec.revoked, &rec.attended, &rec.createdAt,
		)
		return rec, err
	})
	if err != nil {
		return models.SeriesMatrix{}, err
	}
	certs, err := r.ListCertificates(ctx, seriesID)
	if err != nil {
		return models.SeriesMatrix{}, err
	}
	return buildSeriesMatrix(series, series.Events, evidence, certs, time.Now().UTC(), filter), nil
}

func buildSeriesMatrixColumns(items []models.EventSeriesItem) ([]models.SeriesMatrixColumn, int, int) {
	cols := make([]models.SeriesMatrixColumn, 0, len(items))
	totalSessions := 0
	completedCount := 0
	for idx, item := range items {
		counted := models.IsCountedSeriesEventStatus(item.Status)
		completed := models.IsSeriesEventCompleted(item.Status, item.CompletedAt)
		if counted {
			totalSessions++
			if completed {
				completedCount++
			}
		}
		cols = append(cols, models.SeriesMatrixColumn{
			EventID:     item.EventID,
			Position:    idx + 1,
			Label:       models.FormatMeetingLabel(idx + 1),
			Slug:        item.Slug,
			Title:       item.Title,
			StartsAt:    item.StartsAt,
			Timezone:    item.Timezone,
			HijriDate:   item.HijriDate,
			Status:      item.Status,
			CompletedAt: item.CompletedAt,
			IsCompleted: completed,
			Counted:     counted,
		})
	}
	return cols, totalSessions, completedCount
}

func isActiveApproved(rec seriesEvidenceRecord) bool {
	return rec.approvalStatus == "approved" && !rec.cancelled && !rec.revoked
}

func pickPrimaryEvidence(recs []seriesEvidenceRecord) (primary *seriesEvidenceRecord, conflict bool) {
	if len(recs) == 0 {
		return nil, false
	}
	activeCount := 0
	for i := range recs {
		rec := &recs[i]
		if !isActiveApproved(*rec) {
			continue
		}
		activeCount++
		if primary == nil || (rec.attended && !primary.attended) {
			primary = rec
		}
	}
	if primary != nil {
		return primary, activeCount > 1
	}
	for i := range recs {
		if recs[i].approvalStatus == "pending" && !recs[i].cancelled {
			return &recs[i], false
		}
	}
	for i := range recs {
		if recs[i].approvalStatus == "rejected" && !recs[i].cancelled {
			return &recs[i], false
		}
	}
	return &recs[0], false
}

func resolveMatrixCell(col models.SeriesMatrixColumn, recs []seriesEvidenceRecord, now time.Time) (models.SeriesMatrixCell, bool) {
	primary, conflict := pickPrimaryEvidence(recs)
	cell := models.SeriesMatrixCell{EventID: col.EventID}
	if primary != nil {
		regID := primary.registrationID
		cell.RegistrationID = &regID
	}

	if col.Status == models.EventStatusDraft {
		cell.Status = models.SeriesCellDraft
		return cell, conflict
	}
	if col.Status == models.EventStatusCancelled {
		cell.Status = models.SeriesCellCancelledEvent
		return cell, conflict
	}
	if primary != nil && isActiveApproved(*primary) {
		cell.RegistrationState = "approved"
		if primary.attended {
			cell.Status = models.SeriesCellAttended
			return cell, conflict
		}
	} else if primary != nil {
		switch {
		case primary.cancelled:
			cell.RegistrationState = "cancelled"
			cell.Status = models.SeriesCellCancelledRegistration
			return cell, conflict
		case primary.revoked:
			cell.RegistrationState = "revoked"
			cell.Status = models.SeriesCellCancelledRegistration
			return cell, conflict
		default:
			cell.RegistrationState = primary.approvalStatus
		}
	} else {
		cell.RegistrationState = "none"
	}

	if col.IsCompleted {
		cell.Status = models.SeriesCellMissed
		cell.Reason = missedReason(cell.RegistrationState)
		return cell, conflict
	}
	if col.StartsAt.After(now) {
		cell.Status = models.SeriesCellUpcoming
		return cell, conflict
	}
	cell.Status = models.SeriesCellOngoing
	return cell, conflict
}

func missedReason(regState string) string {
	switch regState {
	case "none":
		return "not_registered"
	case "pending":
		return "pending_approval"
	case "rejected":
		return "rejected"
	default:
		return "not_checked_in"
	}
}

func matchesMatrixFilter(row models.SeriesMatrixRow, filter MatrixFilter) bool {
	if q := strings.ToLower(strings.TrimSpace(filter.Search)); q != "" {
		if !strings.Contains(strings.ToLower(row.Name), q) && !strings.Contains(strings.ToLower(row.Email), q) {
			return false
		}
	}
	if filter.EventID != nil && *filter.EventID != uuid.Nil {
		cell, ok := row.Cells[filter.EventID.String()]
		if !ok {
			return false
		}
		if filter.Status != "" && cell.Status != filter.Status {
			return false
		}
		return true
	}
	if filter.Status != "" {
		for _, cell := range row.Cells {
			if cell.Status == filter.Status {
				return true
			}
		}
		return false
	}
	return true
}

func buildSeriesMatrix(
	series models.EventSeries,
	items []models.EventSeriesItem,
	evidence []seriesEvidenceRecord,
	certs []models.SeriesCertificate,
	now time.Time,
	filter MatrixFilter,
) models.SeriesMatrix {
	cols, totalSessions, completedCount := buildSeriesMatrixColumns(items)
	matrix := models.SeriesMatrix{
		SeriesID:                    series.ID,
		Title:                       series.Title,
		TotalSessions:               totalSessions,
		CompletedCount:              completedCount,
		RequiredSessions:            models.RequiredSessionsForCertificate(totalSessions, series.CertificateThresholdPercent),
		CertificateThresholdPercent: series.CertificateThresholdPercent,
		CertificateEnabled:          series.CertificateEnabled,
		Columns:                     cols,
		Rows:                        []models.SeriesMatrixRow{},
	}

	certByID := make(map[seriesAttendeeIdentity]models.SeriesCertificate, len(certs))
	for _, cert := range certs {
		certByID[newSeriesAttendeeIdentity(cert.Email, cert.AttendeeName)] = cert
	}

	type personGroup struct {
		personRef uuid.UUID
		name      string
		byEvent   map[uuid.UUID][]seriesEvidenceRecord
	}
	people := make(map[seriesAttendeeIdentity]*personGroup)
	for _, rec := range evidence {
		ident := newSeriesAttendeeIdentity(rec.email, rec.name)
		if ident.email == "" {
			continue
		}
		grp, ok := people[ident]
		if !ok {
			grp = &personGroup{
				personRef: rec.registrationID,
				name:      strings.TrimSpace(rec.name),
				byEvent:   make(map[uuid.UUID][]seriesEvidenceRecord),
			}
			people[ident] = grp
		}
		if grp.name == "" && strings.TrimSpace(rec.name) != "" {
			grp.name = strings.TrimSpace(rec.name)
		}
		grp.byEvent[rec.eventID] = append(grp.byEvent[rec.eventID], rec)
	}

	allRows := make([]models.SeriesMatrixRow, 0, len(people))
	for ident, grp := range people {
		cells := make(map[string]models.SeriesMatrixCell, len(cols))
		attendedCount := 0
		hasConflict := false
		for _, col := range cols {
			cell, conflict := resolveMatrixCell(col, grp.byEvent[col.EventID], now)
			cells[col.EventID.String()] = cell
			if conflict {
				hasConflict = true
			}
			if col.Counted && cell.Status == models.SeriesCellAttended {
				attendedCount++
			}
		}
		progress := models.ComputeSeriesProgress(
			attendedCount, totalSessions, completedCount,
			series.CertificateThresholdPercent, series.CertificateEnabled,
		)
		row := models.SeriesMatrixRow{
			PersonRef:        grp.personRef,
			Email:            ident.email,
			Name:             grp.name,
			IdentityConflict: hasConflict,
			Progress:         progress,
			Eligible:         progress.Eligible,
			Cells:            cells,
		}
		if cert, ok := certByID[ident]; ok {
			certID := cert.ID
			issuedAt := cert.IssuedAt
			row.CertificateID = &certID
			row.CertificateNumber = cert.CertificateNumber
			row.IssuedAt = &issuedAt
		}
		if matchesMatrixFilter(row, filter) {
			allRows = append(allRows, row)
		}
	}

	sort.Slice(allRows, func(i, j int) bool {
		if allRows[i].Progress.AttendedCount != allRows[j].Progress.AttendedCount {
			return allRows[i].Progress.AttendedCount > allRows[j].Progress.AttendedCount
		}
		if allRows[i].Name != allRows[j].Name {
			return allRows[i].Name < allRows[j].Name
		}
		return allRows[i].Email < allRows[j].Email
	})

	matrix.Total = len(allRows)
	start := filter.Offset
	if start < 0 {
		start = 0
	}
	if start >= len(allRows) {
		return matrix
	}
	end := len(allRows)
	if filter.Limit > 0 && start+filter.Limit < end {
		end = start + filter.Limit
	}
	matrix.Rows = allRows[start:end]
	return matrix
}
