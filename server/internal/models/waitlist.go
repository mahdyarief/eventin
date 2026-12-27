package models

import (
	"time"

	"github.com/google/uuid"
)

const (
	WaitlistStatusWaiting   = "waiting"
	WaitlistStatusOffered   = "offered"
	WaitlistStatusClaimed   = "claimed"
	WaitlistStatusExpired   = "expired"
	WaitlistStatusCancelled = "cancelled"

	DefaultWaitlistOfferHours = 24
	MinWaitlistOfferHours     = 1
	MaxWaitlistOfferHours     = 168
)

type WaitlistJoinRequest struct {
	Name        string         `json:"name"`
	Email       string         `json:"email"`
	Phone       string         `json:"phone"`
	SessionID   *uuid.UUID     `json:"session_id,omitempty"`
	Area        string         `json:"area,omitempty"`
	Answers     map[string]any `json:"answers,omitempty"`
	InviteCode  string         `json:"invite_code,omitempty"`
	InviteToken string         `json:"invite_token,omitempty"`
}

type WaitlistEntry struct {
	ID             uuid.UUID      `json:"id"`
	EventID        uuid.UUID      `json:"event_id"`
	SessionID      *uuid.UUID     `json:"session_id,omitempty"`
	SessionTitle   string         `json:"session_title,omitempty"`
	Area           string         `json:"area,omitempty"`
	Name           string         `json:"name"`
	Email          string         `json:"email"`
	Phone          string         `json:"phone"`
	Answers        map[string]any `json:"answers,omitempty"`
	InviteID       *uuid.UUID     `json:"invite_id,omitempty"`
	Status         string         `json:"status"`
	OfferedAt      *time.Time     `json:"offered_at,omitempty"`
	OfferExpiresAt *time.Time     `json:"offer_expires_at,omitempty"`
	ClaimedAt      *time.Time     `json:"claimed_at,omitempty"`
	RegistrationID *uuid.UUID     `json:"registration_id,omitempty"`
	Position       int            `json:"position,omitempty"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
}

type WaitlistOfferPreview struct {
	Name           string     `json:"name"`
	Email          string     `json:"email"`
	SessionTitle   string     `json:"session_title,omitempty"`
	Area           string     `json:"area,omitempty"`
	Status         string     `json:"status"`
	OfferExpiresAt *time.Time `json:"offer_expires_at,omitempty"`
}

type WaitlistOfferDispatch struct {
	Entry      WaitlistEntry
	ClaimToken string
	EmailSent  bool
}

type WaitlistAdvanceResult struct {
	ExpiredCount int                    `json:"expired_count"`
	OfferedCount int                    `json:"offered_count"`
	Entries      []WaitlistAdvanceOffer `json:"entries"`
}

type WaitlistAdvanceOffer struct {
	ID             uuid.UUID  `json:"id"`
	Name           string     `json:"name"`
	Email          string     `json:"email"`
	OfferExpiresAt *time.Time `json:"offer_expires_at,omitempty"`
	EmailSent      bool       `json:"email_sent"`
}
