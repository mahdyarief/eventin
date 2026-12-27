package models

// Location represents a reusable venue entry with an optional Google Maps link.
type Location struct {
	Base
	SoftDelete
	Name        string `db:"name" json:"name"`
	Address     string `db:"address" json:"address"`
	DefaultGate string `db:"default_gate" json:"default_gate"`
	MapsURL     string `db:"maps_url" json:"maps_url"`
}
