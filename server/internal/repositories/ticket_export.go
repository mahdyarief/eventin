package repositories

import (
	"context"
	"crypto/subtle"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"

	"eventin/internal/lib/apperr"
)

// ExportableTicket holds all fields required to render a ticket PDF or QR PNG.
type ExportableTicket struct {
	RegistrationID uuid.UUID
	AttendeeName   string
	SessionTitle   string
	Area           string
	Gate           string
	Token          string
	Code           string
	CodeHash       []byte
	EventTitle     string
	EventSlug      string
	Speaker        string
	StartsAt       time.Time
	Timezone       string
	HijriDate      string
	EndTimeLabel   string
	Price          int
	Location       string
	ThemeColor     string
}

// TicketForPublicPDF loads an active ticket by event slug and raw token.
func (r *EventRepository) TicketForPublicPDF(ctx context.Context, slug, token, fallbackCode string) (ExportableTicket, error) {
	var t ExportableTicket
	var storedCode sql.NullString
	err := r.queryRowContext(ctx, `SELECT
		r.id, r.name, coalesce(s.title, ''), r.area, COALESCE(NULLIF(r.gate, ''), e.gate),
		t.code, t.code_hash, e.title, e.slug, e.speaker, e.starts_at, e.timezone, e.location, e.theme_color, e.hijri_date, e.end_time_label, e.price
		FROM tickets t
		JOIN registrations r ON r.id = t.registration_id
		JOIN events e ON e.id = r.event_id
		LEFT JOIN event_sessions s ON s.id = r.session_id
		WHERE e.slug = $1
		  AND e.status IN ('published', 'closed', 'cancelled')
		  AND t.token_hash = $2
		  AND t.revoked_at IS NULL
		  AND r.cancelled_at IS NULL`,
		slug, digest(token)).Scan(
		&t.RegistrationID, &t.AttendeeName, &t.SessionTitle, &t.Area, &t.Gate,
		&storedCode, &t.CodeHash, &t.EventTitle, &t.EventSlug, &t.Speaker,
		&t.StartsAt, &t.Timezone, &t.Location, &t.ThemeColor, &t.HijriDate, &t.EndTimeLabel, &t.Price,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return t, apperr.New(apperr.KindNotFound, "Tiket tidak valid untuk acara ini.")
	}
	if err != nil {
		return t, err
	}
	t.Token = token
	t.Code, err = r.decryptTicketField(storedCode.String)
	if err != nil {
		return t, err
	}
	if t.Code == "" {
		candidate := strings.ToUpper(strings.NewReplacer("-", "", " ", "").Replace(strings.TrimSpace(fallbackCode)))
		if candidate != "" && subtle.ConstantTimeCompare(digest(candidate), t.CodeHash) == 1 {
			t.Code = candidate
		}
	}
	return t, nil
}

// TicketForAdminPDF loads an active ticket by event ID and registration ID for managers.
func (r *EventRepository) TicketForAdminPDF(ctx context.Context, eventID, registrationID uuid.UUID) (ExportableTicket, error) {
	var t ExportableTicket
	var storedToken, storedCode sql.NullString
	err := r.queryRowContext(ctx, `SELECT
		r.id, r.name, coalesce(s.title, ''), r.area, COALESCE(NULLIF(r.gate, ''), e.gate),
		t.token, t.code, e.title, e.slug, e.speaker, e.starts_at, e.timezone, e.location, e.theme_color, e.hijri_date, e.end_time_label, e.price
		FROM tickets t
		JOIN registrations r ON r.id = t.registration_id
		JOIN events e ON e.id = r.event_id
		LEFT JOIN event_sessions s ON s.id = r.session_id
		WHERE r.event_id = $1
		  AND r.id = $2
		  AND t.revoked_at IS NULL
		  AND r.cancelled_at IS NULL`,
		eventID, registrationID).Scan(
		&t.RegistrationID, &t.AttendeeName, &t.SessionTitle, &t.Area, &t.Gate,
		&storedToken, &storedCode, &t.EventTitle, &t.EventSlug, &t.Speaker,
		&t.StartsAt, &t.Timezone, &t.Location, &t.ThemeColor, &t.HijriDate, &t.EndTimeLabel, &t.Price,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return t, apperr.New(apperr.KindNotFound, "Tiket aktif tidak ditemukan.")
	}
	if err != nil {
		return t, err
	}
	t.Token, err = r.decryptTicketField(storedToken.String)
	if err != nil {
		return t, err
	}
	t.Code, err = r.decryptTicketField(storedCode.String)
	if err != nil {
		return t, err
	}
	if t.Token == "" {
		return t, apperr.New(apperr.KindConflict, "Tiket lama belum menyimpan kredensial QR. Kirim ulang tiket untuk membuat PDF.")
	}
	return t, nil
}

// ActiveTicketsForExport loads all active exportable tickets for an event ordered by name.
// Returns skipped count for legacy tickets issued before credentials were stored.
func (r *EventRepository) ActiveTicketsForExport(ctx context.Context, eventID uuid.UUID) ([]ExportableTicket, int, error) {
	rows, err := r.queryContext(ctx, `SELECT
		r.id, r.name, coalesce(s.title, ''), r.area, COALESCE(NULLIF(r.gate, ''), e.gate),
		t.token, t.code, e.title, e.slug, e.speaker, e.starts_at, e.timezone, e.location, e.theme_color, e.hijri_date, e.end_time_label, e.price
		FROM tickets t
		JOIN registrations r ON r.id = t.registration_id
		JOIN events e ON e.id = r.event_id
		LEFT JOIN event_sessions s ON s.id = r.session_id
		WHERE r.event_id = $1
		  AND t.revoked_at IS NULL
		  AND r.cancelled_at IS NULL
		  AND r.approval_status = 'approved'
		ORDER BY lower(r.name), r.created_at, r.id`, eventID)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var items []ExportableTicket
	skipped := 0
	for rows.Next() {
		var t ExportableTicket
		var storedToken, storedCode sql.NullString
		if err := rows.Scan(
			&t.RegistrationID, &t.AttendeeName, &t.SessionTitle, &t.Area, &t.Gate,
			&storedToken, &storedCode, &t.EventTitle, &t.EventSlug, &t.Speaker,
			&t.StartsAt, &t.Timezone, &t.Location, &t.ThemeColor, &t.HijriDate, &t.EndTimeLabel, &t.Price,
		); err != nil {
			return nil, 0, err
		}
		t.Token, err = r.decryptTicketField(storedToken.String)
		if err != nil {
			return nil, 0, err
		}
		t.Code, err = r.decryptTicketField(storedCode.String)
		if err != nil {
			return nil, 0, err
		}
		if t.Token == "" {
			skipped++
			continue
		}
		items = append(items, t)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	return items, skipped, nil
}

// BadgeForAdminPDF loads an active registration for on-site name badge PDF rendering.
// Legacy tickets without stored QR token are returned with an empty Token so the badge still prints.
func (r *EventRepository) BadgeForAdminPDF(ctx context.Context, eventID, registrationID uuid.UUID) (ExportableTicket, error) {
	var t ExportableTicket
	var storedToken, storedCode sql.NullString
	err := r.queryRowContext(ctx, `SELECT
		r.id, r.name, coalesce(s.title, ''), r.area, COALESCE(NULLIF(r.gate, ''), e.gate),
		t.token, t.code, e.title, e.slug, e.speaker, e.starts_at, e.timezone, e.location, e.theme_color, e.hijri_date, e.end_time_label, e.price
		FROM tickets t
		JOIN registrations r ON r.id = t.registration_id
		JOIN events e ON e.id = r.event_id
		LEFT JOIN event_sessions s ON s.id = r.session_id
		WHERE r.event_id = $1
		  AND r.id = $2
		  AND t.revoked_at IS NULL
		  AND r.cancelled_at IS NULL
		  AND r.approval_status = 'approved'`,
		eventID, registrationID).Scan(
		&t.RegistrationID, &t.AttendeeName, &t.SessionTitle, &t.Area, &t.Gate,
		&storedToken, &storedCode, &t.EventTitle, &t.EventSlug, &t.Speaker,
		&t.StartsAt, &t.Timezone, &t.Location, &t.ThemeColor, &t.HijriDate, &t.EndTimeLabel, &t.Price,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return t, apperr.New(apperr.KindNotFound, "Peserta aktif tidak ditemukan.")
	}
	if err != nil {
		return t, err
	}
	t.Token, err = r.decryptTicketField(storedToken.String)
	if err != nil {
		return t, err
	}
	t.Code, err = r.decryptTicketField(storedCode.String)
	if err != nil {
		return t, err
	}
	return t, nil
}

// ActiveBadgesForExport loads all active approved attendees for bulk name badge printing.
// Legacy tickets without stored QR token are included with an empty Token.
func (r *EventRepository) ActiveBadgesForExport(ctx context.Context, eventID uuid.UUID) ([]ExportableTicket, error) {
	rows, err := r.queryContext(ctx, `SELECT
		r.id, r.name, coalesce(s.title, ''), r.area, COALESCE(NULLIF(r.gate, ''), e.gate),
		t.token, t.code, e.title, e.slug, e.speaker, e.starts_at, e.timezone, e.location, e.theme_color, e.hijri_date, e.end_time_label, e.price
		FROM tickets t
		JOIN registrations r ON r.id = t.registration_id
		JOIN events e ON e.id = r.event_id
		LEFT JOIN event_sessions s ON s.id = r.session_id
		WHERE r.event_id = $1
		  AND t.revoked_at IS NULL
		  AND r.cancelled_at IS NULL
		  AND r.approval_status = 'approved'
		ORDER BY lower(r.name), r.created_at, r.id`, eventID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []ExportableTicket
	for rows.Next() {
		var t ExportableTicket
		var storedToken, storedCode sql.NullString
		if err := rows.Scan(
			&t.RegistrationID, &t.AttendeeName, &t.SessionTitle, &t.Area, &t.Gate,
			&storedToken, &storedCode, &t.EventTitle, &t.EventSlug, &t.Speaker,
			&t.StartsAt, &t.Timezone, &t.Location, &t.ThemeColor, &t.HijriDate, &t.EndTimeLabel, &t.Price,
		); err != nil {
			return nil, err
		}
		t.Token, err = r.decryptTicketField(storedToken.String)
		if err != nil {
			return nil, err
		}
		t.Code, err = r.decryptTicketField(storedCode.String)
		if err != nil {
			return nil, err
		}
		items = append(items, t)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}
