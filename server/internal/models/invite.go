package models

import (
	"time"

	"github.com/google/uuid"
)

const (
	ApprovalStatusPending  = "pending"
	ApprovalStatusApproved = "approved"
	ApprovalStatusRejected = "rejected"

	MinInviteMaxUses = 1
	MaxInviteMaxUses = 1000
)

type EventInvite struct {
	ID            uuid.UUID  `json:"id"`
	EventID       uuid.UUID  `json:"event_id"`
	Label         string     `json:"label"`
	Code          string     `json:"code"`
	MaxUses       int        `json:"max_uses"`
	UsedCount     int        `json:"used_count"`
	RemainingUses int        `json:"remaining_uses"`
	ExpiresAt     *time.Time `json:"expires_at,omitempty"`
	RevokedAt     *time.Time `json:"revoked_at,omitempty"`
	Active        bool       `json:"active"`
	CreatedAt     time.Time  `json:"created_at"`
}

type InviteCreateRequest struct {
	Label     string     `json:"label"`
	Code      string     `json:"code,omitempty"`
	MaxUses   int        `json:"max_uses"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
}

type InviteCreateResult struct {
	Invite    EventInvite `json:"invite"`
	Token     string      `json:"token"`
	InviteURL string      `json:"invite_url"`
}

type InvitePreview struct {
	Valid         bool       `json:"valid"`
	Label         string     `json:"label,omitempty"`
	Code          string     `json:"code,omitempty"`
	RemainingUses int        `json:"remaining_uses"`
	ExpiresAt     *time.Time `json:"expires_at,omitempty"`
}

type ApprovalActionRequest struct {
	Note string `json:"note"`
}
