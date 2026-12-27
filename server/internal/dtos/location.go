package dtos

import "eventin/internal/lib/validator"

const (
	maxLocationNameLen    = 250
	maxLocationAddressLen = 500
	maxLocationGateLen    = 150
	maxLocationMapsURLLen = 1000
)

// LocationBody is the create/update payload for a location.
type LocationBody struct {
	Name        string `json:"name"`
	Address     string `json:"address"`
	DefaultGate string `json:"default_gate"`
	MapsURL     string `json:"maps_url"`
}

func (dto LocationBody) Validate(v *validator.MapValidator) {
	v.Field("name").Required().String().MaxLen(maxLocationNameLen)
	v.Field("address").String().MaxLen(maxLocationAddressLen)
	v.Field("default_gate").String().MaxLen(maxLocationGateLen)
	v.Field("maps_url").String().MaxLen(maxLocationMapsURLLen)
}
