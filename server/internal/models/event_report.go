package models

import (
	"time"

	"github.com/google/uuid"
)

type DailyRegistrationPoint struct {
	Date  string `json:"date"`
	Count int    `json:"count"`
}

type HourlyCheckInPoint struct {
	Hour  string `json:"hour"`
	Date  string `json:"date"`
	Label string `json:"label"`
	Count int    `json:"count"`
}

type EventReport struct {
	EventID               uuid.UUID                `json:"event_id"`
	Timezone              string                   `json:"timezone"`
	Capacity              int                      `json:"capacity"`
	Registered            int                      `json:"registered"`
	CheckedIn             int                      `json:"checked_in"`
	NoShow                int                      `json:"no_show"`
	AttendanceRate        float64                  `json:"attendance_rate"`
	NoShowRate            float64                  `json:"no_show_rate"`
	PageViews             int64                    `json:"page_views"`
	ConversionRate        float64                  `json:"conversion_rate"`
	NewAttendees          int                      `json:"new_attendees"`
	ReturningAttendees    int                      `json:"returning_attendees"`
	NewAttendeeRate       float64                  `json:"new_attendee_rate"`
	ReturningAttendeeRate float64                  `json:"returning_attendee_rate"`
	DailyRegistrations    []DailyRegistrationPoint `json:"daily_registrations"`
	HourlyCheckIns        []HourlyCheckInPoint     `json:"hourly_check_ins"`
	GeneratedAt           time.Time                `json:"generated_at"`
}
