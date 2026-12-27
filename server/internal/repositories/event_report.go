package repositories

import (
	"context"
	"math"
	"strings"
	"time"

	"github.com/google/uuid"

	"eventin/internal/models"
)

func normalizeReportTimezone(tz string) string {
	trimmed := strings.TrimSpace(tz)
	if trimmed == "" {
		return "UTC"
	}
	if _, err := time.LoadLocation(trimmed); err != nil {
		return "UTC"
	}
	return trimmed
}

func roundPercentageInt64(part, total int64) float64 {
	if part <= 0 || total <= 0 {
		return 0
	}
	return math.Round((float64(part)/float64(total))*1000) / 10
}

func roundPercentage(part, total int) float64 {
	return roundPercentageInt64(int64(part), int64(total))
}

type eventReportAudience struct {
	PageViews          int64
	NewAttendees       int
	ReturningAttendees int
}

func buildEventReport(
	eventID uuid.UUID,
	timezone string,
	capacity int,
	daily []models.DailyRegistrationPoint,
	hourly []models.HourlyCheckInPoint,
	audience eventReportAudience,
	generatedAt time.Time,
) models.EventReport {
	if daily == nil {
		daily = []models.DailyRegistrationPoint{}
	}
	if hourly == nil {
		hourly = []models.HourlyCheckInPoint{}
	}
	registered := 0
	for _, point := range daily {
		registered += point.Count
	}
	checkedIn := 0
	for _, point := range hourly {
		checkedIn += point.Count
	}
	if checkedIn > registered {
		checkedIn = registered
	}
	noShow := registered - checkedIn
	pageViews := max(int64(0), audience.PageViews)
	newAttendees := max(0, audience.NewAttendees)
	returningAttendees := max(0, audience.ReturningAttendees)
	uniqueAttendees := newAttendees + returningAttendees
	return models.EventReport{
		EventID:               eventID,
		Timezone:              normalizeReportTimezone(timezone),
		Capacity:              capacity,
		Registered:            registered,
		CheckedIn:             checkedIn,
		NoShow:                noShow,
		AttendanceRate:        roundPercentage(checkedIn, registered),
		NoShowRate:            roundPercentage(noShow, registered),
		PageViews:             pageViews,
		ConversionRate:        roundPercentageInt64(int64(registered), pageViews),
		NewAttendees:          newAttendees,
		ReturningAttendees:    returningAttendees,
		NewAttendeeRate:       roundPercentage(newAttendees, uniqueAttendees),
		ReturningAttendeeRate: roundPercentage(returningAttendees, uniqueAttendees),
		DailyRegistrations:    daily,
		HourlyCheckIns:        hourly,
		GeneratedAt:           generatedAt.UTC(),
	}
}

const eventReportHourlyCheckInsQuery = `
		SELECT
			to_char(date_trunc('hour', c.checked_at AT TIME ZONE $2), 'YYYY-MM-DD"T"HH24:00') AS hour_key,
			to_char((c.checked_at AT TIME ZONE $2)::date, 'YYYY-MM-DD') AS day,
			to_char(date_trunc('hour', c.checked_at AT TIME ZONE $2), 'HH24:00') AS label,
			count(*)::int AS total
		FROM registrations r
		JOIN tickets t ON t.registration_id = r.id
		JOIN checkins c ON c.ticket_id = t.id AND c.status IN ('checked_in', 'checked_out')
		WHERE r.event_id = $1
			AND r.approval_status = 'approved'
			AND r.cancelled_at IS NULL
		GROUP BY hour_key, day, label
		ORDER BY hour_key ASC
	`

func (r *EventRepository) EventReport(ctx context.Context, eventID uuid.UUID, timezone string, capacity int) (models.EventReport, error) {
	tz := normalizeReportTimezone(timezone)

	dailyRows, err := r.queryContext(ctx, `
		SELECT
			to_char((r.created_at AT TIME ZONE $2)::date, 'YYYY-MM-DD') AS day,
			count(*)::int AS total
		FROM registrations r
		WHERE r.event_id = $1
			AND r.approval_status = 'approved'
			AND r.cancelled_at IS NULL
		GROUP BY day
		ORDER BY day ASC
	`, eventID, tz)
	if err != nil {
		return models.EventReport{}, err
	}
	daily, err := collectRows(dailyRows, func(row rowScanner) (models.DailyRegistrationPoint, error) {
		var p models.DailyRegistrationPoint
		err := row.Scan(&p.Date, &p.Count)
		return p, err
	})
	if err != nil {
		return models.EventReport{}, err
	}

	hourlyRows, err := r.queryContext(ctx, eventReportHourlyCheckInsQuery, eventID, tz)
	if err != nil {
		return models.EventReport{}, err
	}
	hourly, err := collectRows(hourlyRows, func(row rowScanner) (models.HourlyCheckInPoint, error) {
		var p models.HourlyCheckInPoint
		err := row.Scan(&p.Hour, &p.Date, &p.Label, &p.Count)
		return p, err
	})
	if err != nil {
		return models.EventReport{}, err
	}

	audience, err := r.queryReportAudience(ctx, eventID)
	if err != nil {
		return models.EventReport{}, err
	}

	return buildEventReport(eventID, tz, capacity, daily, hourly, audience, time.Now()), nil
}

func (r *EventRepository) queryReportAudience(ctx context.Context, eventID uuid.UUID) (eventReportAudience, error) {
	var audience eventReportAudience
	err := r.DB.QueryRowContext(ctx, `
		SELECT COALESCE(sum(pv.view_count), 0)::bigint
		FROM event_page_views pv
		WHERE pv.event_id = $1
	`, eventID).Scan(&audience.PageViews)
	if err != nil {
		return eventReportAudience{}, err
	}

	err = r.DB.QueryRowContext(ctx, `
		WITH current_identities AS (
			SELECT DISTINCT lower(trim(r.email)) AS identity
			FROM registrations r
			WHERE r.event_id = $1
				AND r.approval_status = 'approved'
				AND r.cancelled_at IS NULL
				AND btrim(r.email) <> ''
		),
		classified AS (
			SELECT
				ci.identity,
				EXISTS (
					SELECT 1
					FROM registrations prev
					JOIN events pe ON pe.id = prev.event_id
					WHERE prev.event_id <> $1
						AND lower(trim(prev.email)) = ci.identity
						AND prev.approval_status = 'approved'
						AND prev.cancelled_at IS NULL
						AND pe.starts_at < cur.starts_at
				) AS is_returning
			FROM current_identities ci
			JOIN events cur ON cur.id = $1
		)
		SELECT
			COALESCE(count(*) FILTER (WHERE NOT is_returning), 0)::int,
			COALESCE(count(*) FILTER (WHERE is_returning), 0)::int
		FROM classified
	`, eventID).Scan(&audience.NewAttendees, &audience.ReturningAttendees)
	if err != nil {
		return eventReportAudience{}, err
	}
	return audience, nil
}
