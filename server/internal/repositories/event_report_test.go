package repositories

import (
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

func TestBuildEventReport(t *testing.T) {
	eventID := uuid.New()
	now := time.Date(2026, 12, 27, 10, 0, 0, 0, time.UTC)

	t.Run("empty series produces non-nil slices and zero rates", func(t *testing.T) {
		got := buildEventReport(eventID, "Asia/Jakarta", 100, nil, nil, now)
		if got.DailyRegistrations == nil || got.HourlyCheckIns == nil {
			t.Fatal("expected non-nil empty slices")
		}
		if got.Registered != 0 || got.CheckedIn != 0 || got.NoShow != 0 {
			t.Fatalf("unexpected totals: %+v", got)
		}
		if got.AttendanceRate != 0 || got.NoShowRate != 0 {
			t.Fatalf("unexpected rates: attendance=%v no_show=%v", got.AttendanceRate, got.NoShowRate)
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
		got := buildEventReport(eventID, "Asia/Jakarta", 50, daily, hourly, now)
		if got.Registered != 10 || got.CheckedIn != 7 || got.NoShow != 3 {
			t.Fatalf("unexpected totals: %+v", got)
		}
		if got.AttendanceRate != 70 || got.NoShowRate != 30 {
			t.Fatalf("unexpected rates: attendance=%v no_show=%v", got.AttendanceRate, got.NoShowRate)
		}
		if got.Timezone != "Asia/Jakarta" || got.Capacity != 50 {
			t.Fatalf("unexpected metadata: timezone=%q capacity=%d", got.Timezone, got.Capacity)
		}
	})

	t.Run("clamps checked_in to registered if source data diverges", func(t *testing.T) {
		daily := []models.DailyRegistrationPoint{{Date: "2026-12-26", Count: 2}}
		hourly := []models.HourlyCheckInPoint{{Hour: "2026-12-27T08:00", Date: "2026-12-27", Label: "08:00", Count: 5}}
		got := buildEventReport(eventID, "Asia/Jakarta", 10, daily, hourly, now)
		if got.CheckedIn != 2 || got.NoShow != 0 || got.AttendanceRate != 100 || got.NoShowRate != 0 {
			t.Fatalf("unexpected clamped report: %+v", got)
		}
	})
}
