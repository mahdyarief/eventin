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
	ID uuid.UUID `json:"id"`
	Registration
	CreatedAt time.Time  `json:"created_at"`
	CheckedAt *time.Time `json:"checked_at"`
	Gate      string     `json:"gate"`
	RevokedAt *time.Time `json:"revoked_at"`
	Revoked   bool       `json:"revoked"`
	Status    string     `json:"status"`
}

type AttendeeTicket struct {
	Attendee Attendee `json:"attendee"`
	Ticket   Ticket   `json:"ticket"`
}

type AttendeeImportRow struct {
	Row    int    `json:"row"`
	Name   string `json:"name"`
	Email  string `json:"email"`
	Phone  string `json:"phone"`
	Status string `json:"status"`
	Reason string `json:"reason"`
}

type AttendeeImportSummary struct {
	Filename       string              `json:"filename"`
	TotalRows      int                 `json:"total_rows"`
	ValidCount     int                 `json:"valid_count"`
	ImportedCount  int                 `json:"imported_count"`
	DuplicateCount int                 `json:"duplicate_count"`
	InvalidCount   int                 `json:"invalid_count"`
	OverQuotaCount int                 `json:"over_quota_count"`
	Capacity       int                 `json:"capacity"`
	Registered     int                 `json:"registered"`
	Remaining      int                 `json:"remaining"`
	Rows           []AttendeeImportRow `json:"rows"`
}

type AttendeeBulkItem struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name,omitempty"`
	Email     string    `json:"email,omitempty"`
	Status    string    `json:"status"`
	Reason    string    `json:"reason,omitempty"`
	EmailSent bool      `json:"email_sent,omitempty"`
}

type AttendeeBulkResult struct {
	Action       string             `json:"action"`
	Total        int                `json:"total"`
	SuccessCount int                `json:"success_count"`
	FailedCount  int                `json:"failed_count"`
	Items        []AttendeeBulkItem `json:"items"`
}
