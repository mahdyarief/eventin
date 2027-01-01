package repositories

import (
	"context"
	"database/sql"
	"errors"
	"sort"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"

	"eventin/internal/lib/apperr"
	"eventin/internal/models"
)

// MemberSeriesRepository serves verified-member series cards, details, and certificate ownership checks.
type MemberSeriesRepository struct {
	BaseRepository
}

// ListMemberSeries returns all non-deleted series where email has at least one registration,
// grouped into per-person cards by normalized (email, attendee_name).
func (r *MemberSeriesRepository) ListMemberSeries(ctx context.Context, email string) ([]models.MemberSeriesCard, error) {
	normEmail := models.NormalizeEmail(email)
	if normEmail == "" {
		return []models.MemberSeriesCard{}, nil
	}

	seriesRows, err := r.listSeriesForEmail(ctx, normEmail)
	if err != nil {
		return nil, err
	}
	if len(seriesRows) == 0 {
		return []models.MemberSeriesCard{}, nil
	}

	seriesIDs := make([]uuid.UUID, 0, len(seriesRows))
	for _, s := range seriesRows {
		seriesIDs = append(seriesIDs, s.ID)
	}

	eventsBySeries, allEventIDs, err := listPortalEventsBySeries(ctx, r.BaseRepository, seriesIDs)
	if err != nil {
		return nil, err
	}
	regsBySeries, allRegIDs, err := listPortalRegistrationsForEmail(ctx, r.BaseRepository, seriesIDs, normEmail)
	if err != nil {
		return nil, err
	}
	materialsByEvent, err := listPortalMaterialsByEvents(ctx, r.BaseRepository, allEventIDs)
	if err != nil {
		return nil, err
	}
	accessByReg, err := listMaterialAccessesByRegs(ctx, r.BaseRepository, allRegIDs)
	if err != nil {
		return nil, err
	}
	certsBySeries, err := listSeriesCertsForEmail(ctx, r.BaseRepository, seriesIDs, normEmail)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	cards := make([]models.MemberSeriesCard, 0, len(seriesRows))
	for _, s := range seriesRows {
		regs := regsBySeries[s.ID]
		if len(regs) == 0 {
			continue
		}
		regsByIdentity := groupRegistrationsByIdentity(regs)
		lastAccessByPerson := aggregateLastAccessByIdentity(regsByIdentity, accessByReg)
		card := buildMemberSeriesCard(
			s,
			eventsBySeries[s.ID],
			regsByIdentity,
			materialsByEvent,
			lastAccessByPerson,
			certsBySeries[s.ID],
			now,
		)
		cards = append(cards, card)
	}
	sort.Slice(cards, func(i, j int) bool {
		return cards[i].Title < cards[j].Title
	})
	return cards, nil
}

// GetMemberSeriesDetail validates person_ref ownership against verified email and returns full progress.
func (r *MemberSeriesRepository) GetMemberSeriesDetail(
	ctx context.Context,
	seriesID, personRef uuid.UUID,
	email string,
) (models.MemberSeriesDetail, error) {
	normEmail := models.NormalizeEmail(email)
	series, identity, err := r.resolveVerifiedPerson(ctx, seriesID, personRef, normEmail)
	if err != nil {
		return models.MemberSeriesDetail{}, err
	}

	eventsBySeries, allEventIDs, err := listPortalEventsBySeries(ctx, r.BaseRepository, []uuid.UUID{seriesID})
	if err != nil {
		return models.MemberSeriesDetail{}, err
	}
	regsBySeries, allRegIDs, err := listPortalRegistrationsForEmail(ctx, r.BaseRepository, []uuid.UUID{seriesID}, normEmail)
	if err != nil {
		return models.MemberSeriesDetail{}, err
	}
	personRegs := filterRegsByIdentity(regsBySeries[seriesID], identity)
	if len(personRegs) == 0 {
		return models.MemberSeriesDetail{}, apperr.New(apperr.KindNotFound, "Data peserta seri tidak ditemukan.")
	}

	materialsByEvent, err := listPortalMaterialsByEvents(ctx, r.BaseRepository, allEventIDs)
	if err != nil {
		return models.MemberSeriesDetail{}, err
	}
	accessByReg, err := listMaterialAccessesByRegs(ctx, r.BaseRepository, allRegIDs)
	if err != nil {
		return models.MemberSeriesDetail{}, err
	}
	certsBySeries, err := listSeriesCertsForEmail(ctx, r.BaseRepository, []uuid.UUID{seriesID}, normEmail)
	if err != nil {
		return models.MemberSeriesDetail{}, err
	}

	var certPtr *models.SeriesCertificate
	if c, ok := certsBySeries[seriesID][identity]; ok {
		copyCert := c
		certPtr = &copyCert
	}

	lastAccess := mergeLastAccess(personRegs, accessByReg)
	detail, _, _, _ := buildMemberSeriesPersonDetail(
		series,
		eventsBySeries[seriesID],
		personRegs,
		materialsByEvent,
		lastAccess,
		certPtr,
		time.Now().UTC(),
	)
	return detail, nil
}

// ResolveMemberCertificate verifies ownership and absence of identity conflict before returning certificate data.
func (r *MemberSeriesRepository) ResolveMemberCertificate(
	ctx context.Context,
	seriesID, personRef, certID uuid.UUID,
	email string,
) (portalSeriesRow, models.SeriesCertificate, error) {
	normEmail := models.NormalizeEmail(email)
	series, identity, err := r.resolveVerifiedPerson(ctx, seriesID, personRef, normEmail)
	if err != nil {
		return portalSeriesRow{}, models.SeriesCertificate{}, err
	}

	regsBySeries, _, err := listPortalRegistrationsForEmail(ctx, r.BaseRepository, []uuid.UUID{seriesID}, normEmail)
	if err != nil {
		return portalSeriesRow{}, models.SeriesCertificate{}, err
	}
	personRegs := filterRegsByIdentity(regsBySeries[seriesID], identity)
	if detectIdentityConflict(personRegs) {
		return portalSeriesRow{}, models.SeriesCertificate{}, apperr.New(apperr.KindConflict, "Terdeteksi konflik identitas ganda untuk nama dan email ini.")
	}

	var cert models.SeriesCertificate
	err = r.queryRowContext(ctx, `
		SELECT id, series_id, email, attendee_name,
		       attended_count, total_sessions, attendance_percent,
		       certificate_number, issued_at
		FROM series_certificates
		WHERE series_id = $1
		  AND id = $2
		  AND lower(trim(email)) = $3
		  AND lower(regexp_replace(trim(attendee_name), '\s+', ' ', 'g')) = $4`,
		seriesID, certID, identity.email, identity.name,
	).Scan(
		&cert.ID, &cert.SeriesID, &cert.Email, &cert.AttendeeName,
		&cert.AttendedCount, &cert.TotalSessions, &cert.AttendancePercent,
		&cert.CertificateNumber, &cert.IssuedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return portalSeriesRow{}, models.SeriesCertificate{}, apperr.New(apperr.KindNotFound, "Sertifikat tidak ditemukan.")
	}
	return series, cert, err
}

func (r *MemberSeriesRepository) resolveVerifiedPerson(
	ctx context.Context,
	seriesID, personRef uuid.UUID,
	normEmail string,
) (portalSeriesRow, portalIdentity, error) {
	var (
		series portalSeriesRow
		name   string
		email  string
	)
	err := r.queryRowContext(ctx, `
		SELECT s.id, s.slug, s.title, s.description, s.syllabus, s.is_public,
		       s.certificate_enabled, s.certificate_threshold_percent,
		       s.certificate_signer_name, s.certificate_signer_title, s.theme_color,
		       r.email, r.name
		FROM event_series s
		JOIN event_series_items i ON i.series_id = s.id
		JOIN registrations r ON r.event_id = i.event_id
		WHERE s.id = $1
		  AND s.deleted_at IS NULL
		  AND r.id = $2
		  AND lower(trim(r.email)) = $3`,
		seriesID, personRef, normEmail,
	).Scan(
		&series.ID, &series.Slug, &series.Title, &series.Description, &series.Syllabus,
		&series.IsPublic, &series.CertificateEnabled, &series.CertificateThreshold,
		&series.CertificateSignerName, &series.CertificateSignerTitle, &series.ThemeColor,
		&email, &name,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return portalSeriesRow{}, portalIdentity{}, apperr.New(apperr.KindNotFound, "Data peserta seri tidak ditemukan.")
	}
	if err != nil {
		return portalSeriesRow{}, portalIdentity{}, err
	}
	return series, newPortalIdentity(email, name), nil
}

func (r *MemberSeriesRepository) listSeriesForEmail(ctx context.Context, normEmail string) ([]portalSeriesRow, error) {
	rows, err := r.queryContext(ctx, `
		SELECT DISTINCT s.id, s.slug, s.title, s.description, s.syllabus, s.is_public,
		       s.certificate_enabled, s.certificate_threshold_percent,
		       s.certificate_signer_name, s.certificate_signer_title, s.theme_color
		FROM event_series s
		JOIN event_series_items i ON i.series_id = s.id
		JOIN registrations r ON r.event_id = i.event_id
		WHERE s.deleted_at IS NULL
		  AND lower(trim(r.email)) = $1`,
		normEmail,
	)
	if err != nil {
		return nil, err
	}
	return collectRows(rows, func(row rowScanner) (portalSeriesRow, error) {
		var s portalSeriesRow
		err := row.Scan(
			&s.ID, &s.Slug, &s.Title, &s.Description, &s.Syllabus,
			&s.IsPublic, &s.CertificateEnabled, &s.CertificateThreshold,
			&s.CertificateSignerName, &s.CertificateSignerTitle, &s.ThemeColor,
		)
		return s, err
	})
}

func listPortalEventsBySeries(ctx context.Context, base BaseRepository, seriesIDs []uuid.UUID) (map[uuid.UUID][]portalSeriesEventRow, []uuid.UUID, error) {
	bySeries := make(map[uuid.UUID][]portalSeriesEventRow)
	if len(seriesIDs) == 0 {
		return bySeries, nil, nil
	}
	rows, err := base.queryContext(ctx, `
		SELECT i.series_id, e.id, i.position, e.slug, e.title, e.speaker, e.location,
		       e.starts_at, e.timezone, e.hijri_date, e.price, e.status, e.is_private, i.completed_at
		FROM event_series_items i
		JOIN events e ON e.id = i.event_id
		WHERE i.series_id = ANY($1)
		ORDER BY i.position ASC, e.id ASC`,
		pq.Array(seriesIDs),
	)
	if err != nil {
		return nil, nil, err
	}
	items, err := collectRows(rows, func(row rowScanner) (portalSeriesEventRow, error) {
		var ev portalSeriesEventRow
		err := row.Scan(
			&ev.SeriesID, &ev.EventID, &ev.Position, &ev.Slug, &ev.Title,
			&ev.Speaker, &ev.Location, &ev.StartsAt, &ev.Timezone, &ev.HijriDate, &ev.Price,
			&ev.Status, &ev.IsPrivate, &ev.CompletedAt,
		)
		return ev, err
	})
	if err != nil {
		return nil, nil, err
	}
	eventIDs := make([]uuid.UUID, 0, len(items))
	for _, ev := range items {
		bySeries[ev.SeriesID] = append(bySeries[ev.SeriesID], ev)
		eventIDs = append(eventIDs, ev.EventID)
	}
	return bySeries, eventIDs, nil
}

func listPortalRegistrationsForEmail(
	ctx context.Context,
	base BaseRepository,
	seriesIDs []uuid.UUID,
	normEmail string,
) (map[uuid.UUID][]portalRegistrationRow, []uuid.UUID, error) {
	bySeries := make(map[uuid.UUID][]portalRegistrationRow)
	if len(seriesIDs) == 0 {
		return bySeries, nil, nil
	}
	rows, err := base.queryContext(ctx, `
		SELECT i.series_id, r.id, r.event_id, r.email, r.name,
		       r.approval_status, r.cancelled_at, t.id, t.revoked_at,
		       EXISTS (
		           SELECT 1 FROM checkins c
		           WHERE c.ticket_id = t.id AND c.status IN ('checked_in', 'checked_out')
		       ) AS checked_in,
		       r.created_at
		FROM event_series_items i
		JOIN registrations r ON r.event_id = i.event_id
		LEFT JOIN tickets t ON t.registration_id = r.id
		WHERE i.series_id = ANY($1)
		  AND lower(trim(r.email)) = $2
		ORDER BY r.created_at ASC, r.id ASC`,
		pq.Array(seriesIDs), normEmail,
	)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()

	regIDs := make([]uuid.UUID, 0)
	seen := make(map[uuid.UUID]struct{})
	for rows.Next() {
		var (
			seriesID uuid.UUID
			rec      portalRegistrationRow
		)
		if err := rows.Scan(
			&seriesID, &rec.ID, &rec.EventID, &rec.Email, &rec.Name,
			&rec.ApprovalStatus, &rec.CancelledAt, &rec.TicketID, &rec.TicketRevoked,
			&rec.CheckedIn, &rec.CreatedAt,
		); err != nil {
			return nil, nil, err
		}
		bySeries[seriesID] = append(bySeries[seriesID], rec)
		if _, ok := seen[rec.ID]; !ok {
			seen[rec.ID] = struct{}{}
			regIDs = append(regIDs, rec.ID)
		}
	}
	return bySeries, regIDs, rows.Err()
}

func listSeriesCertsForEmail(
	ctx context.Context,
	base BaseRepository,
	seriesIDs []uuid.UUID,
	normEmail string,
) (map[uuid.UUID]map[portalIdentity]models.SeriesCertificate, error) {
	result := make(map[uuid.UUID]map[portalIdentity]models.SeriesCertificate)
	if len(seriesIDs) == 0 {
		return result, nil
	}
	rows, err := base.queryContext(ctx, `
		SELECT id, series_id, email, attendee_name,
		       attended_count, total_sessions, attendance_percent,
		       certificate_number, issued_at
		FROM series_certificates
		WHERE series_id = ANY($1)
		  AND lower(trim(email)) = $2`,
		pq.Array(seriesIDs), normEmail,
	)
	if err != nil {
		return nil, err
	}
	certs, err := collectRows(rows, scanSeriesCertificate)
	if err != nil {
		return nil, err
	}
	for _, c := range certs {
		if result[c.SeriesID] == nil {
			result[c.SeriesID] = make(map[portalIdentity]models.SeriesCertificate)
		}
		result[c.SeriesID][newPortalIdentity(c.Email, c.AttendeeName)] = c
	}
	return result, nil
}

func groupRegistrationsByIdentity(regs []portalRegistrationRow) map[portalIdentity][]portalRegistrationRow {
	grouped := make(map[portalIdentity][]portalRegistrationRow)
	for _, r := range regs {
		id := newPortalIdentity(r.Email, r.Name)
		grouped[id] = append(grouped[id], r)
	}
	return grouped
}

func filterRegsByIdentity(regs []portalRegistrationRow, target portalIdentity) []portalRegistrationRow {
	out := make([]portalRegistrationRow, 0)
	for _, r := range regs {
		if newPortalIdentity(r.Email, r.Name) == target {
			out = append(out, r)
		}
	}
	return out
}

func listMaterialAccessesByRegs(
	ctx context.Context,
	base BaseRepository,
	regIDs []uuid.UUID,
) (map[uuid.UUID]map[uuid.UUID]time.Time, error) {
	result := make(map[uuid.UUID]map[uuid.UUID]time.Time)
	if len(regIDs) == 0 {
		return result, nil
	}
	rows, err := base.queryContext(ctx, `
		SELECT material_id, registration_id, last_accessed_at
		FROM material_accesses
		WHERE registration_id = ANY($1)`,
		pq.Array(regIDs),
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var (
			materialID uuid.UUID
			regID      uuid.UUID
			lastAt     time.Time
		)
		if err := rows.Scan(&materialID, &regID, &lastAt); err != nil {
			return nil, err
		}
		if result[regID] == nil {
			result[regID] = make(map[uuid.UUID]time.Time)
		}
		result[regID][materialID] = lastAt
	}
	return result, rows.Err()
}

func mergeLastAccess(regs []portalRegistrationRow, accessByReg map[uuid.UUID]map[uuid.UUID]time.Time) map[uuid.UUID]time.Time {
	merged := make(map[uuid.UUID]time.Time)
	for _, r := range regs {
		for matID, ts := range accessByReg[r.ID] {
			if cur, ok := merged[matID]; !ok || ts.After(cur) {
				merged[matID] = ts
			}
		}
	}
	return merged
}

func aggregateLastAccessByIdentity(
	regsByIdentity map[portalIdentity][]portalRegistrationRow,
	accessByReg map[uuid.UUID]map[uuid.UUID]time.Time,
) map[portalIdentity]map[uuid.UUID]time.Time {
	result := make(map[portalIdentity]map[uuid.UUID]time.Time, len(regsByIdentity))
	for id, regs := range regsByIdentity {
		result[id] = mergeLastAccess(regs, accessByReg)
	}
	return result
}
