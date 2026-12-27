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

// resolveRegistrationAssignment validates session and area quotas inside the caller's
// transaction (which must already hold events FOR UPDATE) and resolves the ticket gate.
func resolveRegistrationAssignmentTx(
	ctx context.Context,
	tx *sql.Tx,
	e models.Event,
	sessionID *uuid.UUID,
	rawArea string,
	requested int,
) (models.TicketAssignment, error) {
	var out models.TicketAssignment
	area, err := normalizeArea(rawArea)
	if err != nil {
		return out, err
	}
	if !e.EnableAreaQuota {
		area = ""
	}
	if err = checkAreaQuota(e, area, requested); err != nil {
		return out, err
	}

	var sessionGate string
	if sessionID != nil && *sessionID != uuid.Nil {
		var s models.EventSession
		err = tx.QueryRowContext(ctx, `
			SELECT id, title, gate, capacity
			FROM event_sessions
			WHERE event_id=$1 AND id=$2`, e.ID, *sessionID,
		).Scan(&s.ID, &s.Title, &s.Gate, &s.Capacity)
		if errors.Is(err, sql.ErrNoRows) {
			return out, apperr.New(apperr.KindBadRequest, "Sesi acara tidak ditemukan.")
		}
		if err != nil {
			return out, err
		}
		var sessionRegistered int
		if err = tx.QueryRowContext(ctx, `
			SELECT count(*) FROM registrations WHERE event_id=$1 AND session_id=$2 AND approval_status='approved' AND cancelled_at IS NULL`, e.ID, s.ID,
		).Scan(&sessionRegistered); err != nil {
			return out, err
		}
		if err = checkSessionQuota(&s, sessionRegistered, requested); err != nil {
			return out, err
		}
		idCopy := s.ID
		out.SessionID = &idCopy
		out.SessionTitle = s.Title
		sessionGate = s.Gate
	}

	out.Area = area
	out.Gate = resolveTicketGate(e.Gate, sessionGate, area, e.IkhwanGate, e.AkhwatGate)
	return out, nil
}
