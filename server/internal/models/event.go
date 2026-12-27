package models

import (
	"time"

	"github.com/google/uuid"
)

type Event struct {
	ID                   uuid.UUID `json:"id"`
	Slug                 string    `json:"slug"`
	Title                string    `json:"title"`
	Speaker              string    `json:"speaker"`
	Location             string    `json:"location"`
	Gate                 string    `json:"gate"`
	StartsAt             time.Time `json:"starts_at"`
	Timezone             string    `json:"timezone"`
	RegistrationOpensAt  time.Time `json:"registration_opens_at"`
	RegistrationClosesAt time.Time `json:"registration_closes_at"`
	Capacity             int       `json:"capacity"`
	Status               string    `json:"status"`
	Registered           int       `json:"registered"`
	CheckedIn            int       `json:"checked_in"`
	Role                 string    `json:"role,omitempty"`
}

type Registration struct {
	Name  string `json:"name"`
	Email string `json:"email"`
	Phone string `json:"phone"`
}

type CheckIn struct {
	Name      string    `json:"name"`
	CheckedAt time.Time `json:"checked_at"`
	Result    string    `json:"result"`
}

type Attendee struct {
	Registration
	CheckedAt *time.Time
	Gate      string
}
