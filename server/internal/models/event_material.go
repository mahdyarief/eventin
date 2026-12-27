package models

import (
	"time"

	"github.com/google/uuid"
)

const (
	MaterialTypePDF       = "pdf"
	MaterialTypeRecording = "recording"
)

// EventMaterial represents a PDF handout or recording link unlocked after check-in.
type EventMaterial struct {
	ID           uuid.UUID `json:"id"`
	EventID      uuid.UUID `json:"event_id"`
	Title        string    `json:"title"`
	Description  string    `json:"description"`
	MaterialType string    `json:"material_type"`
	ExternalURL  string    `json:"external_url"`
	FileName     string    `json:"-"`
	OriginalName string    `json:"original_name"`
	FileSize     int64     `json:"file_size"`
	HasFile      bool      `json:"has_file"`
	SortOrder    int       `json:"sort_order"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}
