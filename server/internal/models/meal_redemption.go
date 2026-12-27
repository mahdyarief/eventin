package models

import (
	"time"

	"github.com/google/uuid"
)

const (
	MealRedemptionStatusRedeemed        = "redeemed"
	MealRedemptionStatusAlreadyRedeemed = "already_redeemed"
	MaxMealRedemptionNoteLen            = 300
)

type MealRedemptionResult struct {
	Result          string    `json:"result"`
	RedemptionID    uuid.UUID `json:"redemption_id"`
	RegistrationID  uuid.UUID `json:"registration_id"`
	Name            string    `json:"name"`
	Area            string    `json:"area,omitempty"`
	SessionTitle    string    `json:"session_title,omitempty"`
	Portions        int       `json:"portions"`
	Method          string    `json:"method"`
	RedeemedAt      time.Time `json:"redeemed_at"`
	RedeemedByEmail string    `json:"redeemed_by_email,omitempty"`
	Message         string    `json:"message,omitempty"`
}

type MealRedemptionItem struct {
	ID              uuid.UUID `json:"id"`
	EventID         uuid.UUID `json:"event_id"`
	RegistrationID  uuid.UUID `json:"registration_id"`
	TicketID        uuid.UUID `json:"ticket_id"`
	AttendeeName    string    `json:"attendee_name"`
	Area            string    `json:"area,omitempty"`
	SessionTitle    string    `json:"session_title,omitempty"`
	Portions        int       `json:"portions"`
	Method          string    `json:"method"`
	RedeemedBy      uuid.UUID `json:"redeemed_by"`
	RedeemedByEmail string    `json:"redeemed_by_email"`
	RedeemedAt      time.Time `json:"redeemed_at"`
	Note            string    `json:"note,omitempty"`
}

type MealRedemptionSummary struct {
	EventID                 uuid.UUID `json:"event_id"`
	Enabled                 bool      `json:"enabled"`
	TotalEntitledRecipients int       `json:"total_entitled_recipients"`
	TotalEntitledPortions   int       `json:"total_entitled_portions"`
	RedeemedRecipients      int       `json:"redeemed_recipients"`
	RedeemedPortions        int       `json:"redeemed_portions"`
	RemainingRecipients     int       `json:"remaining_recipients"`
	RemainingPortions       int       `json:"remaining_portions"`
	GeneratedAt             time.Time `json:"generated_at"`
}

type MealRedemptionList struct {
	Summary MealRedemptionSummary `json:"summary"`
	Items   []MealRedemptionItem  `json:"items"`
	Total   int                   `json:"total"`
	Limit   int                   `json:"limit"`
	Offset  int                   `json:"offset"`
}
