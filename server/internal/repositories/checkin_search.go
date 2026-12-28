package repositories

import (
	"context"
	"strings"
	"unicode"

	"github.com/google/uuid"

	"eventin/internal/lib/apperr"
	"eventin/internal/lib/whatsapp"
	"eventin/internal/models"
)

const (
	CheckInStatusCancelled = "cancelled"
	checkInSearchLimit     = 25
)

// NormalizePhoneSearch extracts raw digits and Indonesian-normalized digits
// (reusing whatsapp.NormalizePhone so 08... becomes 628...).
func NormalizePhoneSearch(raw string) (normalized, digits string) {
	var b strings.Builder
	for _, r := range raw {
		if unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}
	digits = b.String()
	if digits == "" {
		return "", ""
	}
	return whatsapp.NormalizePhone(digits), digits
}

func checkInCandidateStatus(c models.CheckInCandidate) string {
	if c.ApprovalStatus == models.ApprovalStatusPending {
		return AttendeeStatusPending
	}
	if c.ApprovalStatus == models.ApprovalStatusRejected {
		return AttendeeStatusRejected
	}
	if c.CancelledAt != nil {
		return CheckInStatusCancelled
	}
	if c.Revoked {
		return AttendeeStatusRevoked
	}
	if c.CheckedOutAt != nil {
		return AttendeeStatusCheckedOut
	}
	if c.CheckedAt != nil {
		return AttendeeStatusCheckedIn
	}
	return AttendeeStatusNotCheckedIn
}

const checkInSearchQuery = `
 SELECT r.id, r.name, r.phone, coalesce(s.title, ''), r.area,
        COALESCE(NULLIF(r.gate, ''), e.gate),
        r.approval_status, r.cancelled_at, (t.revoked_at IS NOT NULL),
        CASE WHEN c.status = 'undone' THEN NULL ELSE c.checked_at END,
        CASE WHEN c.status = 'checked_out' THEN c.checked_out_at ELSE NULL END,
        CASE WHEN c.status = 'undone' THEN '' ELSE coalesce(c.gate, '') END,
        coalesce(c.reentry_count, 0)
 FROM registrations r
 JOIN events e ON e.id = r.event_id
 LEFT JOIN tickets t ON t.registration_id = r.id
 LEFT JOIN event_sessions s ON s.id = r.session_id
 LEFT JOIN checkins c ON c.ticket_id = t.id
 CROSS JOIN LATERAL (
   SELECT regexp_replace(r.phone, '[^0-9]', '', 'g') AS raw_digits
 ) raw_phone
 CROSS JOIN LATERAL (
   SELECT raw_phone.raw_digits,
          CASE
            WHEN raw_phone.raw_digits LIKE '0062%' THEN '62' || substr(raw_phone.raw_digits, 5)
            WHEN raw_phone.raw_digits LIKE '620%' THEN '62' || substr(raw_phone.raw_digits, 4)
            WHEN raw_phone.raw_digits LIKE '0%' THEN '62' || substr(raw_phone.raw_digits, 2)
            WHEN raw_phone.raw_digits LIKE '8%' AND length(raw_phone.raw_digits) >= 9 THEN '62' || raw_phone.raw_digits
            ELSE raw_phone.raw_digits
          END AS norm_phone
 ) pd
 WHERE r.event_id = $1
   AND (
     strpos(lower(r.name), $2) > 0
     OR ($3 <> '' AND (strpos(pd.norm_phone, $3) > 0 OR strpos(pd.raw_digits, $4) > 0))
   )
 ORDER BY
   CASE
     WHEN r.approval_status = 'approved' AND r.cancelled_at IS NULL AND t.revoked_at IS NULL AND (c.ticket_id IS NULL OR c.status = 'undone') THEN 0
     WHEN c.status = 'checked_out' THEN 1
     WHEN c.status = 'checked_in' THEN 2
     ELSE 3
   END,
   lower(r.name),
   r.id
 LIMIT $5`

// SearchCheckInAttendees lets through staff of the event, or every caller
// when allEvents (global check-in access) is set.
func (r *EventRepository) SearchCheckInAttendees(ctx context.Context, eventID, userID uuid.UUID, allEvents bool, rawQuery string) ([]models.CheckInCandidate, error) {
	var allowed bool
	err := r.queryRowContext(ctx, `SELECT $3::boolean OR EXISTS (SELECT 1 FROM event_staff WHERE event_id=$2 AND user_id=$1)`,
		userID, eventID, allEvents).Scan(&allowed)
	if err != nil {
		return nil, err
	}
	if !allowed {
		return nil, apperr.ErrForbidden
	}

	nameQuery := strings.ToLower(strings.TrimSpace(rawQuery))
	if nameQuery == "" {
		return []models.CheckInCandidate{}, nil
	}
	normPhone, rawDigits := NormalizePhoneSearch(rawQuery)

	rows, err := r.queryContext(ctx, checkInSearchQuery, eventID, nameQuery, normPhone, rawDigits, checkInSearchLimit)
	if err != nil {
		return nil, err
	}
	return collectRows(rows, func(row rowScanner) (models.CheckInCandidate, error) {
		var c models.CheckInCandidate
		err := row.Scan(
			&c.ID, &c.Name, &c.Phone, &c.SessionTitle, &c.Area, &c.Gate,
			&c.ApprovalStatus, &c.CancelledAt, &c.Revoked, &c.CheckedAt, &c.CheckedOutAt, &c.CheckedInGate, &c.ReentryCount,
		)
		if err != nil {
			return c, err
		}
		c.Status = checkInCandidateStatus(c)
		return c, nil
	})
}
