package models

import (
	"time"

	"github.com/google/uuid"
)

type EventSession struct {
	ID        uuid.UUID `json:"id"`
	EventID   uuid.UUID `json:"event_id"`
	Title     string    `json:"title"`
	StartsAt  time.Time `json:"starts_at"`
	EndsAt    time.Time `json:"ends_at"`
	Location  string    `json:"location"`
	Speaker   string    `json:"speaker"`
	SortOrder int       `json:"sort_order"`
}
