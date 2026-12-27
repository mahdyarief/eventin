package models

import (
	"time"

	"github.com/google/uuid"
)

const (
	VolunteerStatusActive   = "active"
	VolunteerStatusStandby  = "standby"
	VolunteerStatusInactive = "inactive"
)

type EventVolunteer struct {
	ID         uuid.UUID `json:"id"`
	EventID    uuid.UUID `json:"event_id"`
	Name       string    `json:"name"`
	Phone      string    `json:"phone"`
	Email      string    `json:"email"`
	Role       string    `json:"role"`
	Status     string    `json:"status"`
	Notes      string    `json:"notes"`
	ShiftCount int       `json:"shift_count"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type VolunteerInput struct {
	Name   string `json:"name"`
	Phone  string `json:"phone"`
	Email  string `json:"email"`
	Role   string `json:"role"`
	Status string `json:"status"`
	Notes  string `json:"notes"`
}

type EventVolunteerShift struct {
	ID            uuid.UUID  `json:"id"`
	EventID       uuid.UUID  `json:"event_id"`
	VolunteerID   uuid.UUID  `json:"volunteer_id"`
	VolunteerName string     `json:"volunteer_name"`
	VolunteerRole string     `json:"volunteer_role"`
	SessionID     *uuid.UUID `json:"session_id,omitempty"`
	SessionTitle  string     `json:"session_title"`
	Task          string     `json:"task"`
	Location      string     `json:"location"`
	StartsAt      time.Time  `json:"starts_at"`
	EndsAt        time.Time  `json:"ends_at"`
	Notes         string     `json:"notes"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

type VolunteerShiftInput struct {
	VolunteerID uuid.UUID  `json:"volunteer_id"`
	SessionID   *uuid.UUID `json:"session_id,omitempty"`
	Task        string     `json:"task"`
	Location    string     `json:"location"`
	StartsAt    time.Time  `json:"starts_at"`
	EndsAt      time.Time  `json:"ends_at"`
	Notes       string     `json:"notes"`
}
