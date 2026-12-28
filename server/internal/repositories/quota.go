package repositories

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"github.com/google/uuid"

	"eventin/internal/lib/apperr"
	"eventin/internal/models"
)

func normalizeArea(raw string) (string, error) {
	area := strings.ToLower(strings.TrimSpace(raw))
	switch area {
	case "", models.AreaIkhwan, models.AreaAkhwat:
		return area, nil
	default:
		return "", apperr.New(apperr.KindBadRequest, "Pilihan area harus ikhwan atau akhwat.")
	}
}

func resolveTicketGate(eventGate, sessionGate, area, ikhwanGate, akhwatGate string) string {
	switch area {
	case models.AreaIkhwan:
		if strings.TrimSpace(ikhwanGate) != "" {
			return strings.TrimSpace(ikhwanGate)
		}
	case models.AreaAkhwat:
		if strings.TrimSpace(akhwatGate) != "" {
			return strings.TrimSpace(akhwatGate)
		}
	}
	if strings.TrimSpace(sessionGate) != "" {
		return strings.TrimSpace(sessionGate)
	}
	return strings.TrimSpace(eventGate)
}

func areaLabel(area string) string {
	switch area {
	case models.AreaIkhwan:
		return "Ikhwan"
	case models.AreaAkhwat:
		return "Akhwat"
	default:
		return ""
	}
}

func checkAreaQuota(e models.Event, area string, requested int) error {
	if !e.EnableAreaQuota {
		return nil
	}
	if area == "" {
		return apperr.New(apperr.KindBadRequest, "Pilih area ikhwan atau akhwat.")
	}
	var capPtr *int
	var registered int
	switch area {
	case models.AreaIkhwan:
		capPtr = e.IkhwanCapacity
		registered = e.IkhwanRegistered
	case models.AreaAkhwat:
		capPtr = e.AkhwatCapacity
		registered = e.AkhwatRegistered
	default:
		return apperr.New(apperr.KindBadRequest, "Pilihan area harus ikhwan atau akhwat.")
	}
	if capPtr == nil {
		return nil
	}
	remaining := *capPtr - registered
	if remaining <= 0 {
		return apperr.New(apperr.KindConflict, "Kuota area %s sudah penuh.", areaLabel(area))
	}
	if requested > remaining {
		return apperr.New(apperr.KindConflict, "Sisa kuota area %s hanya %d tempat.", areaLabel(area), remaining)
	}
	return nil
}

func checkSessionQuota(session *models.EventSession, registered, requested int) error {
	if session == nil || session.Capacity == nil {
		return nil
	}
	remaining := *session.Capacity - registered
	if remaining <= 0 {
		return apperr.New(apperr.KindConflict, "Kuota sesi %s sudah penuh.", session.Title)
	}
	if requested > remaining {
		return apperr.New(apperr.KindConflict, "Sisa kuota sesi %s hanya %d tempat.", session.Title, remaining)
	}
	return nil
}

func withReservedAreaOffer(e models.Event, area string, offered int) models.Event {
	if offered <= 0 {
		return e
	}
	switch area {
	case models.AreaIkhwan:
		e.IkhwanRegistered += offered
	case models.AreaAkhwat:
		e.AkhwatRegistered += offered
	}
	return e
}

func countActiveWaitlistOffersForAreaTx(ctx context.Context, tx *sql.Tx, eventID uuid.UUID, area string, excludeWaitlistID uuid.UUID) (int, error) {
	var offered int
	err := tx.QueryRowContext(ctx, `
		SELECT count(*) FROM waitlist_entries
		WHERE event_id=$1 AND area=$2 AND status='offered' AND offer_expires_at > now()
		  AND ($3 = '00000000-0000-0000-0000-000000000000'::uuid OR id <> $3)`,
		eventID, area, excludeWaitlistID,
	).Scan(&offered)
	return offered, err
}

func countActiveWaitlistOffersForSessionTx(ctx context.Context, tx *sql.Tx, eventID, sessionID, excludeWaitlistID uuid.UUID) (int, error) {
	var offered int
	err := tx.QueryRowContext(ctx, `
		SELECT count(*) FROM waitlist_entries
		WHERE event_id=$1 AND session_id=$2 AND status='offered' AND offer_expires_at > now()
		  AND ($3 = '00000000-0000-0000-0000-000000000000'::uuid OR id <> $3)`,
		eventID, sessionID, excludeWaitlistID,
	).Scan(&offered)
	return offered, err
}

func resolveAreaCounts(enableAreaQuota bool, rawAreas []string) ([]string, map[string]int, error) {
	areas := make([]string, len(rawAreas))
	counts := make(map[string]int, 2)
	for i, raw := range rawAreas {
		area, err := normalizeArea(raw)
		if err != nil {
			return nil, nil, err
		}
		if !enableAreaQuota {
			area = ""
		}
		if enableAreaQuota && area == "" {
			return nil, nil, apperr.New(apperr.KindBadRequest, "Pilih area ikhwan atau akhwat.")
		}
		areas[i] = area
		counts[area]++
	}
	return areas, counts, nil
}

func resolveSessionForRegistrationTx(
	ctx context.Context,
	tx *sql.Tx,
	eventID uuid.UUID,
	sessionID *uuid.UUID,
	requested int,
	excludeWaitlistID uuid.UUID,
) (models.TicketAssignment, string, error) {
	var out models.TicketAssignment
	if sessionID == nil || *sessionID == uuid.Nil {
		return out, "", nil
	}
	var s models.EventSession
	err := tx.QueryRowContext(ctx, `
		SELECT id, title, gate, capacity
		FROM event_sessions
		WHERE event_id=$1 AND id=$2`, eventID, *sessionID,
	).Scan(&s.ID, &s.Title, &s.Gate, &s.Capacity)
	if errors.Is(err, sql.ErrNoRows) {
		return out, "", apperr.New(apperr.KindBadRequest, "Sesi acara tidak ditemukan.")
	}
	if err != nil {
		return out, "", err
	}
	var sessionRegistered int
	if err = tx.QueryRowContext(ctx, `
		SELECT count(*) FROM registrations WHERE event_id=$1 AND session_id=$2 AND approval_status='approved' AND cancelled_at IS NULL`, eventID, s.ID,
	).Scan(&sessionRegistered); err != nil {
		return out, "", err
	}
	sessionOffered := 0
	if s.Capacity != nil {
		sessionOffered, err = countActiveWaitlistOffersForSessionTx(ctx, tx, eventID, s.ID, excludeWaitlistID)
		if err != nil {
			return out, "", err
		}
	}
	if err = checkSessionQuota(&s, sessionRegistered+sessionOffered, requested); err != nil {
		return out, "", err
	}
	idCopy := s.ID
	out.SessionID = &idCopy
	out.SessionTitle = s.Title
	return out, s.Gate, nil
}

// resolveRegistrationAssignmentTx validates session and area quotas inside the caller's
// transaction (which must already hold events FOR UPDATE), reserves active waitlist offers
// (optionally excluding excludeWaitlistID when claiming an offer), and resolves the ticket gate.
func resolveRegistrationAssignmentTx(
	ctx context.Context,
	tx *sql.Tx,
	e models.Event,
	sessionID *uuid.UUID,
	rawArea string,
	requested int,
	excludeWaitlistID uuid.UUID,
) (models.TicketAssignment, error) {
	var out models.TicketAssignment
	area, err := normalizeArea(rawArea)
	if err != nil {
		return out, err
	}
	if !e.EnableAreaQuota {
		area = ""
	}
	if e.EnableAreaQuota && area != "" {
		areaOffered, err := countActiveWaitlistOffersForAreaTx(ctx, tx, e.ID, area, excludeWaitlistID)
		if err != nil {
			return out, err
		}
		e = withReservedAreaOffer(e, area, areaOffered)
	}
	if err = checkAreaQuota(e, area, requested); err != nil {
		return out, err
	}

	sessionOut, sessionGate, err := resolveSessionForRegistrationTx(ctx, tx, e.ID, sessionID, requested, excludeWaitlistID)
	if err != nil {
		return out, err
	}
	out.SessionID = sessionOut.SessionID
	out.SessionTitle = sessionOut.SessionTitle
	out.Area = area
	out.Gate = resolveTicketGate(e.Gate, sessionGate, area, e.IkhwanGate, e.AkhwatGate)
	return out, nil
}

// resolveFamilyAssignmentsTx validates session and per-area quotas atomically inside the caller's
// transaction (which must already hold events FOR UPDATE), reserves active waitlist offers,
// and resolves a TicketAssignment (area and gate) for each family member.
func resolveFamilyAssignmentsTx(
	ctx context.Context,
	tx *sql.Tx,
	e models.Event,
	sessionID *uuid.UUID,
	rawAreas []string,
	excludeWaitlistID uuid.UUID,
) ([]models.TicketAssignment, error) {
	areas, counts, err := resolveAreaCounts(e.EnableAreaQuota, rawAreas)
	if err != nil {
		return nil, err
	}
	if e.EnableAreaQuota {
		for _, area := range []string{models.AreaIkhwan, models.AreaAkhwat} {
			count := counts[area]
			if count == 0 {
				continue
			}
			areaOffered, err := countActiveWaitlistOffersForAreaTx(ctx, tx, e.ID, area, excludeWaitlistID)
			if err != nil {
				return nil, err
			}
			e = withReservedAreaOffer(e, area, areaOffered)
			if err = checkAreaQuota(e, area, count); err != nil {
				return nil, err
			}
		}
	}

	sessionOut, sessionGate, err := resolveSessionForRegistrationTx(ctx, tx, e.ID, sessionID, len(areas), excludeWaitlistID)
	if err != nil {
		return nil, err
	}

	assignments := make([]models.TicketAssignment, len(areas))
	for i, area := range areas {
		assignments[i] = models.TicketAssignment{
			SessionID:    sessionOut.SessionID,
			SessionTitle: sessionOut.SessionTitle,
			Area:         area,
			Gate:         resolveTicketGate(e.Gate, sessionGate, area, e.IkhwanGate, e.AkhwatGate),
		}
	}
	return assignments, nil
}
