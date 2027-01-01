package repositories

import (
	"context"
	"database/sql"
	"strings"

	"github.com/google/uuid"

	"eventin/internal/lib/apperr"
	"eventin/internal/models"
)

type DirectoryFilter struct {
	Search  string
	EventID *uuid.UUID
	Limit   int
	Offset  int
	// AllEvents covers every event instead of those the user manages.
	AllEvents bool
}

func directoryRegistrationStatus(checkedAt, revokedAt *sql.NullTime) string {
	if revokedAt != nil && revokedAt.Valid {
		return AttendeeStatusRevoked
	}
	if checkedAt != nil && checkedAt.Valid {
		return AttendeeStatusCheckedIn
	}
	return AttendeeStatusNotCheckedIn
}

// CanManageAnyAttendees reports whether the user manages at least one event,
// or allEvents (a global permission) is set.
func (r *EventRepository) CanManageAnyAttendees(ctx context.Context, user uuid.UUID, allEvents bool) (bool, error) {
	var allowed bool
	err := r.queryRowContext(ctx, `
		SELECT $2::boolean OR EXISTS (
			SELECT 1 FROM event_staff s
			WHERE s.user_id = $1 AND s.role = 'manager'
		)`, user, allEvents).Scan(&allowed)
	return allowed, err
}

func (r *EventRepository) AttendeeDirectory(ctx context.Context, user uuid.UUID, filter DirectoryFilter) ([]models.DirectoryAttendee, int, error) {
	search := strings.ToLower(strings.TrimSpace(filter.Search))
	var eventID any
	if filter.EventID != nil && *filter.EventID != uuid.Nil {
		eventID = *filter.EventID
	}

	const query = `
		WITH authorized AS (
			SELECT e.id
			FROM events e
			LEFT JOIN event_staff s ON s.event_id = e.id AND s.user_id = $1
			WHERE ($6::boolean OR s.role = 'manager')
			  AND ($2::uuid IS NULL OR e.id = $2::uuid)
		),
		scoped AS (
			SELECT r.id, r.name, r.phone, r.created_at,
			       lower(trim(r.email)) AS norm_email,
			       c.checked_at, t.revoked_at
			FROM registrations r
			JOIN authorized a ON a.id = r.event_id
			JOIN tickets t ON t.registration_id = r.id
			LEFT JOIN checkins c ON c.ticket_id = t.id
		),
		grouped AS (
			SELECT norm_email AS email,
			       (array_agg(name ORDER BY created_at DESC, id DESC))[1] AS name,
			       coalesce(
			           (array_agg(nullif(trim(phone), '') ORDER BY created_at DESC, id DESC)
			               FILTER (WHERE trim(phone) <> ''))[1],
			           ''
			       ) AS phone,
			       count(*)::int AS total_registrations,
			       count(*) FILTER (WHERE checked_at IS NOT NULL)::int AS checked_in_count,
			       count(*) FILTER (WHERE revoked_at IS NOT NULL)::int AS revoked_count,
			       max(created_at) AS last_registered_at
			FROM scoped
			GROUP BY norm_email
		),
		filtered AS (
			SELECT email, name, phone, total_registrations, checked_in_count, revoked_count, last_registered_at
			FROM grouped
			WHERE ($3 = '' OR strpos(lower(name), $3) > 0 OR strpos(email, $3) > 0 OR strpos(lower(phone), $3) > 0)
		)
		SELECT email, name, phone, total_registrations, checked_in_count, revoked_count, last_registered_at,
		       count(*) OVER ()::int AS total_count
		FROM filtered
		ORDER BY last_registered_at DESC, email ASC
		LIMIT $4 OFFSET $5`

	rows, err := r.queryContext(ctx, query, user, eventID, search, filter.Limit, filter.Offset, filter.AllEvents)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]models.DirectoryAttendee, 0)
	total := 0
	for rows.Next() {
		var item models.DirectoryAttendee
		if err := rows.Scan(
			&item.Email,
			&item.Name,
			&item.Phone,
			&item.TotalRegistrations,
			&item.CheckedInCount,
			&item.RevokedCount,
			&item.LastRegisteredAt,
			&total,
		); err != nil {
			return nil, 0, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	if len(items) == 0 && filter.Offset > 0 {
		const countQuery = `
			WITH authorized AS (
				SELECT e.id
				FROM events e
				LEFT JOIN event_staff s ON s.event_id = e.id AND s.user_id = $1
				WHERE ($4::boolean OR s.role = 'manager')
				  AND ($2::uuid IS NULL OR e.id = $2::uuid)
			),
			scoped AS (
				SELECT r.id, r.name, r.phone, r.created_at, lower(trim(r.email)) AS norm_email
				FROM registrations r
				JOIN authorized a ON a.id = r.event_id
			),
			grouped AS (
				SELECT norm_email AS email,
				       (array_agg(name ORDER BY created_at DESC, id DESC))[1] AS name,
				       coalesce(
				           (array_agg(nullif(trim(phone), '') ORDER BY created_at DESC, id DESC)
				               FILTER (WHERE trim(phone) <> ''))[1],
				           ''
				       ) AS phone
				FROM scoped
				GROUP BY norm_email
			)
			SELECT count(*)::int
			FROM grouped
			WHERE ($3 = '' OR strpos(lower(name), $3) > 0 OR strpos(email, $3) > 0 OR strpos(lower(phone), $3) > 0)`
		if err := r.queryRowContext(ctx, countQuery, user, eventID, search, filter.AllEvents).Scan(&total); err != nil {
			return nil, 0, err
		}
	}

	return items, total, nil
}

// AttendeeHistory covers events the user manages, or all when allEvents.
func (r *EventRepository) AttendeeHistory(ctx context.Context, user uuid.UUID, allEvents bool, email string) (models.DirectoryAttendeeDetail, error) {
	normEmail := strings.ToLower(strings.TrimSpace(email))
	const query = `
		SELECT r.id, e.id, e.slug, e.title, e.starts_at, e.timezone, e.hijri_date,
		       r.name, r.phone, r.created_at,
		       c.checked_at, coalesce(c.gate, ''), t.revoked_at
		FROM registrations r
		JOIN events e ON e.id = r.event_id
		LEFT JOIN event_staff s ON s.event_id = e.id AND s.user_id = $1
		JOIN tickets t ON t.registration_id = r.id
		LEFT JOIN checkins c ON c.ticket_id = t.id
		WHERE ($3::boolean OR s.role = 'manager')
		  AND lower(trim(r.email)) = $2
		ORDER BY r.created_at DESC, r.id DESC`

	rows, err := r.queryContext(ctx, query, user, normEmail, allEvents)
	if err != nil {
		return models.DirectoryAttendeeDetail{}, err
	}
	defer rows.Close()

	regs := make([]models.DirectoryRegistration, 0)
	latestName := ""
	latestPhone := ""
	for rows.Next() {
		var reg models.DirectoryRegistration
		var checkedAt, revokedAt sql.NullTime
		if err := rows.Scan(
			&reg.ID,
			&reg.EventID,
			&reg.EventSlug,
			&reg.EventTitle,
			&reg.StartsAt,
			&reg.Timezone,
			&reg.HijriDate,
			&reg.Name,
			&reg.Phone,
			&reg.CreatedAt,
			&checkedAt,
			&reg.Gate,
			&revokedAt,
		); err != nil {
			return models.DirectoryAttendeeDetail{}, err
		}
		if checkedAt.Valid {
			t := checkedAt.Time
			reg.CheckedAt = &t
		}
		if revokedAt.Valid {
			t := revokedAt.Time
			reg.RevokedAt = &t
			reg.Revoked = true
		}
		reg.Status = directoryRegistrationStatus(&checkedAt, &revokedAt)
		if latestName == "" {
			latestName = reg.Name
		}
		if latestPhone == "" && strings.TrimSpace(reg.Phone) != "" {
			latestPhone = reg.Phone
		}
		regs = append(regs, reg)
	}
	if err := rows.Err(); err != nil {
		return models.DirectoryAttendeeDetail{}, err
	}
	if len(regs) == 0 {
		return models.DirectoryAttendeeDetail{}, apperr.New(apperr.KindNotFound, "Data jamaah tidak ditemukan.")
	}

	return models.DirectoryAttendeeDetail{
		Email:         normEmail,
		Name:          latestName,
		Phone:         latestPhone,
		Registrations: regs,
	}, nil
}
