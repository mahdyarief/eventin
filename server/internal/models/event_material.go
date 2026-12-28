package models

import (
	"time"

	"github.com/google/uuid"
)

const (
	MaterialTypePDF       = "pdf"
	MaterialTypeRecording = "recording"

	MaterialAccessPublic   = "public"
	MaterialAccessAttended = "attended"
	MaterialAccessCatchUp  = "catch_up"
)

// IsValidMaterialAccessPolicy reports whether policy is one of the allowed material access levels.
func IsValidMaterialAccessPolicy(policy string) bool {
	switch policy {
	case MaterialAccessPublic, MaterialAccessAttended, MaterialAccessCatchUp:
		return true
	default:
		return false
	}
}

// EventMaterial represents a PDF handout or recording link unlocked according to access_policy.
type EventMaterial struct {
	ID           uuid.UUID `json:"id"`
	EventID      uuid.UUID `json:"event_id"`
	Title        string    `json:"title"`
	Description  string    `json:"description"`
	MaterialType string    `json:"material_type"`
	AccessPolicy string    `json:"access_policy"`
	ExternalURL  string    `json:"external_url"`
	FileName     string    `json:"-"`
	OriginalName string    `json:"original_name"`
	FileSize     int64     `json:"file_size"`
	HasFile      bool      `json:"has_file"`
	SortOrder    int       `json:"sort_order"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}
