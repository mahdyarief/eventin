package repositories

import (
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"eventin/internal/models"
)

func TestNormalizeReportTimezone(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{name: "valid iana timezone", in: "Asia/Jakarta", want: "Asia/Jakarta"},
		{name: "trimmed valid timezone", in: " Asia/Makassar ", want: "Asia/Makassar"},
		{name: "empty defaults to utc", in: "   ", want: "UTC"},
		{name: "invalid defaults to utc", in: "Mars/Olympus", want: "UTC"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := normalizeReportTimezone(tc.in); got != tc.want {
				t.Fatalf("normalizeReportTimezone(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestRoundPercentage(t *testing.T) {
	cases := []struct {
		part, total int
		want        float64
	}{
		{0, 0, 0},
		{0, 10, 0},
		{5, 0, 0},
		{1, 3, 33.3},
		{2, 3, 66.7},
		{10, 10, 100},
	}
	for _, tc := range cases {
		if got := roundPercentage(tc.part, tc.total); got != tc.want {
			t.Fatalf("roundPercentage(%d, %d) = %v, want %v", tc.part, tc.total, got, tc.want)
		}
	}
}

func TestRoundPercentageInt64(t *testing.T) {
	cases := []struct {
		name        string
		part, total int64
		want        float64
	}{
		{name: "both zero", part: 0, total: 0, want: 0},
		{name: "zero part", part: 0, total: 100, want: 0},
		{name: "zero total division guard", part: 12, total: 0, want: 0},
		{name: "negative total", part: 5, total: -10, want: 0},
		{name: "negative part", part: -3, total: 10, want: 0},
		{name: "rounds down", part: 1, total: 3, want: 33.3},
		{name: "rounds up", part: 2, total: 3, want: 66.7},
		{name: "exceeds 100 when registered before tracking", part: 12, total: 10, want: 120},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := roundPercentageInt64(tc.part, tc.total); got != tc.want {
				t.Fatalf("roundPercentageInt64(%d, %d) = %v, want %v", tc.part, tc.total, got, tc.want)
			}
		})
	}
}

func TestBuildEventReport(t *testing.T) {
	eventID := uuid.New()
	now := time.Date(2026, 12, 27, 10, 0, 0, 0, time.UTC)

	t.Run("empty series produces non-nil slices and zero rates", func(t *testing.T) {
		got := buildEventReport(eventID, "Asia/Jakarta", 100, nil, nil, eventReportAudience{}, now)
		if got.DailyRegistrations == nil || got.HourlyCheckIns == nil {
			t.Fatal("expected non-nil empty slices")
		}
		if got.Registered != 0 || got.CheckedIn != 0 || got.NoShow != 0 {
			t.Fatalf("unexpected totals: %+v", got)
		}
		if got.AttendanceRate != 0 || got.NoShowRate != 0 {
			t.Fatalf("unexpected rates: attendance=%v no_show=%v", got.AttendanceRate, got.NoShowRate)
		}
		if got.PageViews != 0 || got.ConversionRate != 0 {
			t.Fatalf("unexpected conversion: views=%d rate=%v", got.PageViews, got.ConversionRate)
		}
		if got.NewAttendees != 0 || got.ReturningAttendees != 0 || got.NewAttendeeRate != 0 || got.ReturningAttendeeRate != 0 {
			t.Fatalf("unexpected audience breakdown: %+v", got)
		}
	})

	t.Run("computes attendance and no-show rates from aggregates", func(t *testing.T) {
		daily := []models.DailyRegistrationPoint{
			{Date: "2026-12-25", Count: 4},
			{Date: "2026-12-26", Count: 6},
		}
		hourly := []models.HourlyCheckInPoint{
			{Hour: "2026-12-27T08:00", Date: "2026-12-27", Label: "08:00", Count: 5},
			{Hour: "2026-12-27T09:00", Date: "2026-12-27", Label: "09:00", Count: 2},
		}
		audience := eventReportAudience{
			PageViews:          40,
			NewAttendees:       6,
			ReturningAttendees: 2,
		}
		got := buildEventReport(eventID, "Asia/Jakarta", 50, daily, hourly, audience, now)
		if got.Registered != 10 || got.CheckedIn != 7 || got.NoShow != 3 {
			t.Fatalf("unexpected totals: %+v", got)
		}
		if got.AttendanceRate != 70 || got.NoShowRate != 30 {
			t.Fatalf("unexpected rates: attendance=%v no_show=%v", got.AttendanceRate, got.NoShowRate)
		}
		if got.PageViews != 40 || got.ConversionRate != 25 {
			t.Fatalf("unexpected conversion: views=%d rate=%v", got.PageViews, got.ConversionRate)
		}
		if got.NewAttendees != 6 || got.ReturningAttendees != 2 || got.NewAttendeeRate != 75 || got.ReturningAttendeeRate != 25 {
			t.Fatalf("unexpected audience breakdown: %+v", got)
		}
		if got.Timezone != "Asia/Jakarta" || got.Capacity != 50 {
			t.Fatalf("unexpected metadata: timezone=%q capacity=%d", got.Timezone, got.Capacity)
		}
	})

	t.Run("handles zero page views and negative audience inputs safely", func(t *testing.T) {
		daily := []models.DailyRegistrationPoint{{Date: "2026-12-26", Count: 3}}
		audience := eventReportAudience{
			PageViews:          -5,
			NewAttendees:       -1,
			ReturningAttendees: 3,
		}
		got := buildEventReport(eventID, "Asia/Jakarta", 10, daily, nil, audience, now)
		if got.PageViews != 0 || got.ConversionRate != 0 {
			t.Fatalf("expected zero views and conversion rate, got views=%d rate=%v", got.PageViews, got.ConversionRate)
		}
		if got.NewAttendees != 0 || got.ReturningAttendees != 3 || got.NewAttendeeRate != 0 || got.ReturningAttendeeRate != 100 {
			t.Fatalf("unexpected audience breakdown: %+v", got)
		}
	})

	t.Run("clamps checked_in to registered if source data diverges", func(t *testing.T) {
		daily := []models.DailyRegistrationPoint{{Date: "2026-12-26", Count: 2}}
		hourly := []models.HourlyCheckInPoint{{Hour: "2026-12-27T08:00", Date: "2026-12-27", Label: "08:00", Count: 5}}
		got := buildEventReport(eventID, "Asia/Jakarta", 10, daily, hourly, eventReportAudience{}, now)
		if got.CheckedIn != 2 || got.NoShow != 0 || got.AttendanceRate != 100 || got.NoShowRate != 0 {
			t.Fatalf("unexpected clamped report: %+v", got)
		}
	})
}

func TestEventReportHourlyCheckInsQueryIncludesCheckedOut(t *testing.T) {
	if !strings.Contains(eventReportHourlyCheckInsQuery, "c.status IN ('checked_in', 'checked_out')") {
		t.Fatalf("hourly check-in report query must count both checked_in and checked_out, got:\n%s", eventReportHourlyCheckInsQuery)
	}
	if strings.Contains(eventReportHourlyCheckInsQuery, "c.status = 'checked_in'") {
		t.Fatalf("hourly check-in report query must not exclude checked_out attendees, got:\n%s", eventReportHourlyCheckInsQuery)
	}
}
