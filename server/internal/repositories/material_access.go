package repositories

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"

	"eventin/internal/lib/apperr"
	"eventin/internal/models"
)

// MaterialAccessRepository handles authorization checks and upsert logging for material_accesses.
type MaterialAccessRepository struct {
	BaseRepository
}

// Upsert records or refreshes the access timestamp for a (material_id, registration_id) pair.
func (r *MaterialAccessRepository) Upsert(ctx context.Context, materialID, registrationID uuid.UUID) error {
	_, err := r.execContext(ctx, `
		INSERT INTO material_accesses (material_id, registration_id, first_accessed_at, last_accessed_at)
		VALUES ($1, $2, clock_timestamp(), clock_timestamp())
		ON CONFLICT (material_id, registration_id) DO UPDATE
		SET last_accessed_at = clock_timestamp()`,
		materialID, registrationID,
	)
	return err
}

// OpenMemberMaterial validates series ownership, material access policy, and identity conflict,
// then upserts material_accesses and returns the delivery target.
func (r *MaterialAccessRepository) OpenMemberMaterial(
	ctx context.Context,
	seriesID, personRef, materialID uuid.UUID,
	email string,
) (models.MaterialOpenResult, error) {
	normEmail := models.NormalizeEmail(email)
	memberRepo := MemberSeriesRepository{BaseRepository: r.BaseRepository}
	series, identity, err := memberRepo.resolveVerifiedPerson(ctx, seriesID, personRef, normEmail)
	if err != nil {
		return models.MaterialOpenResult{}, err
	}

	var (
		res       models.MaterialOpenResult
		eventID   uuid.UUID
		policy    string
		evStatus  string
		evPrivate bool
		doneAt    sql.NullTime
	)
	err = r.queryRowContext(ctx, `
		SELECT m.id, m.event_id, m.title, m.material_type, m.external_url, m.file_name, m.original_name,
		       m.access_policy, e.status, e.is_private, i.completed_at
		FROM event_materials m
		JOIN events e ON e.id = m.event_id
		JOIN event_series_items i ON i.event_id = e.id
		WHERE i.series_id = $1 AND m.id = $2`,
		seriesID, materialID,
	).Scan(
		&res.MaterialID, &eventID, &res.Title, &res.MaterialType,
		&res.ExternalURL, &res.FileName, &res.OriginalName,
		&policy, &evStatus, &evPrivate, &doneAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return models.MaterialOpenResult{}, apperr.New(apperr.KindNotFound, "Materi tidak ditemukan.")
	}
	if err != nil {
		return models.MaterialOpenResult{}, err
	}

	eventsBySeries, _, err := listPortalEventsBySeries(ctx, r.BaseRepository, []uuid.UUID{seriesID})
	if err != nil {
		return models.MaterialOpenResult{}, err
	}
	regsBySeries, _, err := listPortalRegistrationsForEmail(ctx, r.BaseRepository, []uuid.UUID{seriesID}, normEmail)
	if err != nil {
		return models.MaterialOpenResult{}, err
	}
	personRegs := filterRegsByIdentity(regsBySeries[seriesID], identity)
	eventsByID := make(map[uuid.UUID]portalSeriesEventRow, len(eventsBySeries[seriesID]))
	eventRegs := make([]portalRegistrationRow, 0)
	for _, ev := range eventsBySeries[seriesID] {
		eventsByID[ev.EventID] = ev
	}
	for _, reg := range personRegs {
		if reg.EventID == eventID {
			eventRegs = append(eventRegs, reg)
		}
	}

	bestReg, hasReg, hasValidAttended, _ := pickBestRegistration(eventRegs)
	regState := models.RegistrationStateNone
	if hasReg {
		regState = registrationStateForRow(bestReg)
	}
	var completedAt *time.Time
	if doneAt.Valid {
		t := doneAt.Time
		completedAt = &t
	}
	decision := models.EvaluateMaterialAccess(models.MaterialAccessCheckInput{
		Policy:                        policy,
		EventStatus:                   evStatus,
		EventIsPrivate:                evPrivate,
		EventCompleted:                models.IsEventCompleted(evStatus, completedAt),
		InSeries:                      true,
		InPublicSeries:                series.IsPublic && !hasNonDraftPrivateEvent(eventsBySeries[seriesID]),
		IsAuthenticated:               true,
		HasValidAttendance:            hasValidAttended,
		HasActiveApprovedTicketSeries: hasActiveApprovedTicketInSeries(personRegs, eventsByID),
		TargetRegistrationState:       regState,
		IdentityConflict:              detectIdentityConflict(personRegs),
	})
	if !decision.Allowed {
		return models.MaterialOpenResult{}, materialAccessError(decision.Reason)
	}

	// Prefer the person's registration on this specific event; otherwise fall back to series reference registration.
	targetRegID := personRef
	if hasReg {
		targetRegID = bestReg.ID
	}
	if err := r.Upsert(ctx, materialID, targetRegID); err != nil {
		return models.MaterialOpenResult{}, err
	}
	return res, nil
}

func materialAccessError(reason string) error {
	switch reason {
	case models.ReasonIdentityConflict:
		return apperr.New(apperr.KindConflict, "Terdeteksi konflik identitas ganda untuk nama dan email ini.")
	case models.ReasonDraftEvent, models.ReasonCancelledEvent:
		return apperr.New(apperr.KindNotFound, "Materi tidak tersedia.")
	default:
		return apperr.New(apperr.KindForbidden, "Anda belum memiliki izin untuk membuka materi ini.")
	}
}
