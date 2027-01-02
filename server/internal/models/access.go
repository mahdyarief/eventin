package models

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// AdminUser is one row of the access-management user list.
type AdminUser struct {
	ID               uuid.UUID  `json:"id"`
	Name             string     `json:"name"`
	Email            string     `json:"email"`
	Image            *string    `json:"image"`
	RoleID           uuid.UUID  `json:"role_id"`
	RoleKey          string     `json:"role_key"`
	RoleName         string     `json:"role_name"`
	IsSuperuser      bool       `json:"is_superuser"`
	DisabledAt       *time.Time `json:"disabled_at"`
	EventAssignments int        `json:"event_assignments"`
	CreatedAt        time.Time  `json:"created_at"`
}

// AdminRole is a role with its matrix and how many users hold it. The super
// user role lists the whole catalog because it bypasses the matrix.
type AdminRole struct {
	ID          uuid.UUID `json:"id"`
	Key         string    `json:"key"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	IsSystem    bool      `json:"is_system"`
	IsSuperuser bool      `json:"is_superuser"`
	UserCount   int       `json:"user_count"`
	Permissions []string  `json:"permissions"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// AccessAuditLog is one recorded access change.
type AccessAuditLog struct {
	ID          uuid.UUID       `json:"id"`
	ActorID     *uuid.UUID      `json:"actor_id"`
	ActorName   *string         `json:"actor_name"`
	APIKeyID    *uuid.UUID      `json:"api_key_id"`
	APIKeyName  *string         `json:"api_key_name"`
	Action      string          `json:"action"`
	TargetType  string          `json:"target_type"`
	TargetID    uuid.UUID       `json:"target_id"`
	TargetLabel *string         `json:"target_label"`
	Before      json.RawMessage `json:"before"`
	After       json.RawMessage `json:"after"`
	RequestID   string          `json:"request_id"`
	CreatedAt   time.Time       `json:"created_at"`
}
