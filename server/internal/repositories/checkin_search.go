package repositories

import (
	"context"
	"database/sql"
	"errors"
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
	if c.CheckedAt != nil {
		return AttendeeStatusCheckedIn
	}
	return AttendeeStatusNotCheckedIn
}

func checkInAuthorizedTx(ctx context.Context, tx *sql.Tx, eventID, userID uuid.UUID) error {
	var allowed bool
	err := tx.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM users u WHERE u.id=$1 AND
        (u.role='super_user' OR EXISTS(SELECT 1 FROM event_staff WHERE event_id=$2 AND user_id=u.id)))`, userID, eventID).Scan(&allowed)
	if err != nil {
		return err
	}
	if !allowed {
		return apperr.ErrForbidden
	}
	return nil
}

func lockTicketByRegistrationTx(ctx context.Context, tx *sql.Tx, eventID, registrationID uuid.UUID) (uuid.UUID, string, error) {
	var name, approvalStatus string
	var cancelledAt sql.NullTime
	err := tx.QueryRowContext(ctx, `SELECT r.name, r.approval_status, r.cancelled_at
        FROM registrations r JOIN events e ON e.id=r.event_id
        WHERE r.event_id=$1 AND r.id=$2 AND e.status IN ('published','closed')
        FOR UPDATE OF r`, eventID, registrationID).Scan(&name, &approvalStatus, &cancelledAt)
	if errors.Is(err, sql.ErrNoRows) {
		return uuid.Nil, "", apperr.New(apperr.KindNotFound, "Tiket tidak valid untuk acara ini.")
	}
	if err != nil {
		return uuid.Nil, "", err
	}
	if approvalStatus != models.ApprovalStatusApproved {
		return uuid.Nil, "", apperr.New(apperr.KindConflict, "Tiket belum disetujui atau ditolak.")
	}
	if cancelledAt.Valid {
		return uuid.Nil, "", apperr.New(apperr.KindConflict, "Pendaftaran telah dibatalkan.")
	}

	var ticketID uuid.UUID
	var revokedAt sql.NullTime
	err = tx.QueryRowContext(ctx, `SELECT id, revoked_at FROM tickets WHERE registration_id=$1 FOR UPDATE`, registrationID).Scan(&ticketID, &revokedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return uuid.Nil, "", apperr.New(apperr.KindConflict, "Tiket belum diterbitkan.")
	}
	if err != nil {
		return uuid.Nil, "", err
	}
	if revokedAt.Valid {
		return uuid.Nil, "", apperr.New(apperr.KindConflict, "Tiket sudah dicabut.")
	}
	return ticketID, name, nil
}

const checkInSearchQuery = `
 SELECT r.id, r.name, r.phone, coalesce(s.title, ''), r.area,
        COALESCE(NULLIF(r.gate, ''), e.gate),
        r.approval_status, r.cancelled_at, (t.revoked_at IS NOT NULL),
        c.checked_at, coalesce(c.gate, '')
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
     WHEN r.approval_status = 'approved' AND r.cancelled_at IS NULL AND t.revoked_at IS NULL AND c.checked_at IS NULL THEN 0
     WHEN c.checked_at IS NOT NULL THEN 1
     ELSE 2
   END,
   lower(r.name),
   r.id
 LIMIT $5`

func (r *EventRepository) SearchCheckInAttendees(ctx context.Context, eventID, userID uuid.UUID, rawQuery string) ([]models.CheckInCandidate, error) {
	var allowed bool
	err := r.queryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM users u WHERE u.id=$1 AND
        (u.role='super_user' OR EXISTS(SELECT 1 FROM event_staff WHERE event_id=$2 AND user_id=u.id)))`, userID, eventID).Scan(&allowed)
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
			&c.ApprovalStatus, &c.CancelledAt, &c.Revoked, &c.CheckedAt, &c.CheckedInGate,
		)
		if err != nil {
			return c, err
		}
		c.Status = checkInCandidateStatus(c)
		return c, nil
	})
}
