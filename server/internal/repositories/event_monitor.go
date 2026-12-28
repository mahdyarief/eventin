package repositories

import (
	"context"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"

	"eventin/internal/models"
)

type monitorTotals struct {
	Registered      int
	WaitlistOffered int
	CheckedIn       int
	CheckedOut      int
}

type gateScanCounts struct {
	Gate            string
	AcceptedScans   int
	DuplicateScans  int
	RejectedScans   int
	CheckedOutScans int
	TotalScans      int
}

type gateCheckInCount struct {
	Gate      string
	CheckedIn int
}

func remainingQuota(capacity, registered int) int {
	return models.ComputeSeatAvailability(capacity, registered, 0).Bookable
}

func everCheckedInCount(checkedIn, checkedOut int) int {
	return checkedIn + checkedOut
}

func notCheckedInCount(registered, checkedIn, checkedOut int) int {
	if registered <= checkedIn+checkedOut {
		return 0
	}
	return registered - checkedIn - checkedOut
}

func normalizeGateName(gate string) string {
	return strings.TrimSpace(gate)
}

func mergeGateStats(checkIns []gateCheckInCount, scans []gateScanCounts) []models.GateMonitorStat {
	byGate := make(map[string]*models.GateMonitorStat)
	getOrCreate := func(raw string) *models.GateMonitorStat {
		name := normalizeGateName(raw)
		if existing, ok := byGate[name]; ok {
			return existing
		}
		stat := &models.GateMonitorStat{Gate: name}
		byGate[name] = stat
		return stat
	}

	for _, c := range checkIns {
		stat := getOrCreate(c.Gate)
		stat.CheckedIn += c.CheckedIn
	}
	for _, s := range scans {
		stat := getOrCreate(s.Gate)
		stat.AcceptedScans += s.AcceptedScans
		stat.DuplicateScans += s.DuplicateScans
		stat.RejectedScans += s.RejectedScans
		stat.CheckedOutScans += s.CheckedOutScans
		stat.TotalScans += s.TotalScans
	}

	result := make([]models.GateMonitorStat, 0, len(byGate))
	for _, stat := range byGate {
		result = append(result, *stat)
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].Gate == "" {
			return false
		}
		if result[j].Gate == "" {
			return true
		}
		return strings.ToLower(result[i].Gate) < strings.ToLower(result[j].Gate)
	})
	return result
}

func finalizeSessionStats(items []models.SessionMonitorStat) []models.SessionMonitorStat {
	if len(items) == 0 {
		return []models.SessionMonitorStat{}
	}
	out := make([]models.SessionMonitorStat, len(items))
	for i, s := range items {
		s.Gate = normalizeGateName(s.Gate)
		s.EverCheckedIn = everCheckedInCount(s.CheckedIn, s.CheckedOut)
		s.NotCheckedIn = notCheckedInCount(s.Registered, s.CheckedIn, s.CheckedOut)
		s.AttendanceRate = roundPercentage(s.EverCheckedIn, s.Registered)
		if s.Capacity != nil {
			rem := models.ComputeSeatAvailability(*s.Capacity, s.Registered, s.WaitlistOffered).Bookable
			s.RemainingQuota = &rem
		}
		out[i] = s
	}
	return out
}

func buildEventMonitor(
	eventID uuid.UUID,
	timezone string,
	capacity int,
	totals monitorTotals,
	sessions []models.SessionMonitorStat,
	gateCheckIns []gateCheckInCount,
	gateScans []gateScanCounts,
	staff []models.StaffMonitorStat,
	generatedAt time.Time,
) models.EventMonitor {
	if staff == nil {
		staff = []models.StaffMonitorStat{}
	}
	seats := models.ComputeSeatAvailability(capacity, totals.Registered, totals.WaitlistOffered)
	everCheckedIn := everCheckedInCount(totals.CheckedIn, totals.CheckedOut)
	return models.EventMonitor{
		EventID:         eventID,
		Timezone:        normalizeReportTimezone(timezone),
		Capacity:        seats.Capacity,
		Registered:      seats.Registered,
		WaitlistOffered: seats.WaitlistOffered,
		CheckedIn:       totals.CheckedIn,
		CheckedOut:      totals.CheckedOut,
		EverCheckedIn:   everCheckedIn,
		NotCheckedIn:    notCheckedInCount(totals.Registered, totals.CheckedIn, totals.CheckedOut),
		RemainingQuota:  seats.Bookable,
		Bookable:        seats.Bookable,
		AttendanceRate:  roundPercentage(everCheckedIn, totals.Registered),
		Sessions:        finalizeSessionStats(sessions),
		Gates:           mergeGateStats(gateCheckIns, gateScans),
		Staff:           staff,
		GeneratedAt:     generatedAt.UTC(),
	}
}

func (r *EventRepository) EventMonitor(ctx context.Context, eventID uuid.UUID, timezone string, capacity int) (models.EventMonitor, error) {
	totals, err := r.queryMonitorTotals(ctx, eventID)
	if err != nil {
		return models.EventMonitor{}, err
	}
	sessions, err := r.querySessionMonitorStats(ctx, eventID)
	if err != nil {
		return models.EventMonitor{}, err
	}
	gateCheckIns, err := r.queryGateCheckInCounts(ctx, eventID)
	if err != nil {
		return models.EventMonitor{}, err
	}
	gateScans, err := r.queryGateScanCounts(ctx, eventID)
	if err != nil {
		return models.EventMonitor{}, err
	}
	staff, err := r.queryStaffMonitorStats(ctx, eventID)
	if err != nil {
		return models.EventMonitor{}, err
	}
	return buildEventMonitor(eventID, timezone, capacity, totals, sessions, gateCheckIns, gateScans, staff, time.Now()), nil
}

func (r *EventRepository) queryMonitorTotals(ctx context.Context, eventID uuid.UUID) (monitorTotals, error) {
	var t monitorTotals
	err := r.DB.QueryRowContext(ctx, `
		SELECT
			count(*)::int,
			count(*) FILTER (WHERE c.status = 'checked_in')::int,
			count(*) FILTER (WHERE c.status = 'checked_out')::int,
			(SELECT count(*)::int FROM waitlist_entries w
			 WHERE w.event_id = $1 AND `+activeWaitlistOfferCondition+`)
		FROM registrations r
		LEFT JOIN tickets t ON t.registration_id = r.id
		LEFT JOIN checkins c ON c.ticket_id = t.id
		WHERE r.event_id = $1
			AND r.approval_status = 'approved'
			AND r.cancelled_at IS NULL
	`, eventID).Scan(&t.Registered, &t.CheckedIn, &t.CheckedOut, &t.WaitlistOffered)
	return t, err
}

func (r *EventRepository) querySessionMonitorStats(ctx context.Context, eventID uuid.UUID) ([]models.SessionMonitorStat, error) {
	rows, err := r.queryContext(ctx, `
		WITH session_regs AS (
			SELECT
				r.session_id,
				count(*)::int AS registered,
				count(*) FILTER (WHERE c.status = 'checked_in')::int AS checked_in,
				count(*) FILTER (WHERE c.status = 'checked_out')::int AS checked_out
			FROM registrations r
			LEFT JOIN tickets t ON t.registration_id = r.id
			LEFT JOIN checkins c ON c.ticket_id = t.id
			WHERE r.event_id = $1
				AND r.approval_status = 'approved'
				AND r.cancelled_at IS NULL
			GROUP BY r.session_id
		),
		session_offers AS (
			SELECT
				w.session_id,
				count(*)::int AS waitlist_offered
			FROM waitlist_entries w
			WHERE w.event_id = $1
				AND `+activeWaitlistOfferCondition+`
			GROUP BY w.session_id
		)
		SELECT
			s.id,
			s.title,
			s.gate,
			s.capacity,
			COALESCE(sr.registered, 0)::int,
			COALESCE(so.waitlist_offered, 0)::int,
			COALESCE(sr.checked_in, 0)::int,
			COALESCE(sr.checked_out, 0)::int
		FROM event_sessions s
		LEFT JOIN session_regs sr ON sr.session_id = s.id
		LEFT JOIN session_offers so ON so.session_id = s.id
		WHERE s.event_id = $1
		UNION ALL
		SELECT
			NULL::uuid,
			'',
			'',
			NULL::int,
			COALESCE((SELECT registered FROM session_regs WHERE session_id IS NULL), 0)::int,
			COALESCE((SELECT waitlist_offered FROM session_offers WHERE session_id IS NULL), 0)::int,
			COALESCE((SELECT checked_in FROM session_regs WHERE session_id IS NULL), 0)::int,
			COALESCE((SELECT checked_out FROM session_regs WHERE session_id IS NULL), 0)::int
		WHERE EXISTS (SELECT 1 FROM session_regs WHERE session_id IS NULL)
		   OR EXISTS (SELECT 1 FROM session_offers WHERE session_id IS NULL)
	`, eventID)
	if err != nil {
		return nil, err
	}
	return collectRows(rows, func(row rowScanner) (models.SessionMonitorStat, error) {
		var s models.SessionMonitorStat
		err := row.Scan(&s.SessionID, &s.Title, &s.Gate, &s.Capacity, &s.Registered, &s.WaitlistOffered, &s.CheckedIn, &s.CheckedOut)
		return s, err
	})
}

func (r *EventRepository) queryGateCheckInCounts(ctx context.Context, eventID uuid.UUID) ([]gateCheckInCount, error) {
	rows, err := r.queryContext(ctx, `
		SELECT
			COALESCE(btrim(c.gate), '') AS gate,
			count(*)::int AS checked_in
		FROM registrations r
		JOIN tickets t ON t.registration_id = r.id
		JOIN checkins c ON c.ticket_id = t.id AND c.status = 'checked_in'
		WHERE r.event_id = $1
			AND r.approval_status = 'approved'
			AND r.cancelled_at IS NULL
		GROUP BY COALESCE(btrim(c.gate), '')
	`, eventID)
	if err != nil {
		return nil, err
	}
	return collectRows(rows, func(row rowScanner) (gateCheckInCount, error) {
		var g gateCheckInCount
		err := row.Scan(&g.Gate, &g.CheckedIn)
		return g, err
	})
}

func (r *EventRepository) queryGateScanCounts(ctx context.Context, eventID uuid.UUID) ([]gateScanCounts, error) {
	rows, err := r.queryContext(ctx, `
		SELECT
			COALESCE(btrim(l.gate), '') AS gate,
			count(*) FILTER (WHERE l.status IN ('accepted', 'reentered'))::int AS accepted_scans,
			count(*) FILTER (WHERE l.status = 'already_checked_in')::int AS duplicate_scans,
			count(*) FILTER (WHERE l.status IN ('denied', 'wrong_session', 'wrong_event', 'revoked', 'reentry_denied'))::int AS rejected_scans,
			count(*) FILTER (WHERE l.status = 'checked_out')::int AS checked_out_scans,
			count(*)::int AS total_scans
		FROM checkin_scan_logs l
		WHERE l.event_id = $1
		GROUP BY COALESCE(btrim(l.gate), '')
	`, eventID)
	if err != nil {
		return nil, err
	}
	return collectRows(rows, func(row rowScanner) (gateScanCounts, error) {
		var g gateScanCounts
		err := row.Scan(&g.Gate, &g.AcceptedScans, &g.DuplicateScans, &g.RejectedScans, &g.CheckedOutScans, &g.TotalScans)
		return g, err
	})
}

func (r *EventRepository) queryStaffMonitorStats(ctx context.Context, eventID uuid.UUID) ([]models.StaffMonitorStat, error) {
	rows, err := r.queryContext(ctx, `
		WITH staff_users AS (
			SELECT user_id FROM event_staff WHERE event_id = $1
			UNION
			SELECT DISTINCT scanned_by AS user_id FROM checkin_scan_logs WHERE event_id = $1
			UNION
			SELECT DISTINCT c.checked_by AS user_id
			FROM registrations r
			JOIN tickets t ON t.registration_id = r.id
			JOIN checkins c ON c.ticket_id = t.id AND c.status = 'checked_in'
			WHERE r.event_id = $1
				AND r.approval_status = 'approved'
				AND r.cancelled_at IS NULL
		),
		checkin_counts AS (
			SELECT c.checked_by AS user_id, count(*)::int AS checked_in
			FROM registrations r
			JOIN tickets t ON t.registration_id = r.id
			JOIN checkins c ON c.ticket_id = t.id AND c.status = 'checked_in'
			WHERE r.event_id = $1
				AND r.approval_status = 'approved'
				AND r.cancelled_at IS NULL
			GROUP BY c.checked_by
		),
		scan_counts AS (
			SELECT
				l.scanned_by AS user_id,
				count(*) FILTER (WHERE l.status IN ('accepted', 'reentered'))::int AS accepted_scans,
				count(*) FILTER (WHERE l.status = 'already_checked_in')::int AS duplicate_scans,
				count(*) FILTER (WHERE l.status IN ('denied', 'wrong_session', 'wrong_event', 'revoked', 'reentry_denied'))::int AS rejected_scans,
				count(*) FILTER (WHERE l.status = 'checked_out')::int AS checked_out_scans,
				count(*)::int AS total_scans,
				max(l.scanned_at) AS last_scan_at
			FROM checkin_scan_logs l
			WHERE l.event_id = $1
			GROUP BY l.scanned_by
		)
		SELECT
			su.user_id,
			u.email,
			COALESCE(es.role, ''),
			COALESCE(es.assigned_gate, ''),
			es.assigned_session_id,
			COALESCE(s.title, ''),
			COALESCE(cc.checked_in, 0)::int,
			COALESCE(sc.accepted_scans, 0)::int,
			COALESCE(sc.duplicate_scans, 0)::int,
			COALESCE(sc.rejected_scans, 0)::int,
			COALESCE(sc.checked_out_scans, 0)::int,
			COALESCE(sc.total_scans, 0)::int,
			sc.last_scan_at
		FROM staff_users su
		JOIN users u ON u.id = su.user_id
		LEFT JOIN event_staff es ON es.event_id = $1 AND es.user_id = su.user_id
		LEFT JOIN event_sessions s ON s.id = es.assigned_session_id
		LEFT JOIN checkin_counts cc ON cc.user_id = su.user_id
		LEFT JOIN scan_counts sc ON sc.user_id = su.user_id
		ORDER BY COALESCE(sc.total_scans, 0) DESC, COALESCE(cc.checked_in, 0) DESC, lower(u.email) ASC
	`, eventID)
	if err != nil {
		return nil, err
	}
	return collectRows(rows, func(row rowScanner) (models.StaffMonitorStat, error) {
		var s models.StaffMonitorStat
		err := row.Scan(
			&s.UserID,
			&s.Email,
			&s.Role,
			&s.AssignedGate,
			&s.AssignedSessionID,
			&s.AssignedSessionTitle,
			&s.CheckedIn,
			&s.AcceptedScans,
			&s.DuplicateScans,
			&s.RejectedScans,
			&s.CheckedOutScans,
			&s.TotalScans,
			&s.LastScanAt,
		)
		return s, err
	})
}
