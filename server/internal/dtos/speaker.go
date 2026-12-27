package dtos

import "eventin/internal/lib/validator"

const (
	maxSpeakerNameLen  = 250
	maxSpeakerTitleLen = 150
	maxSpeakerBioLen   = 1000
)

// SpeakerBody is the create/update payload for a speaker.
type SpeakerBody struct {
	Name  string `json:"name"`
	Title string `json:"title"`
	Bio   string `json:"bio"`
}

func (dto SpeakerBody) Validate(v *validator.MapValidator) {
	v.Field("name").Required().String().MaxLen(maxSpeakerNameLen)
	v.Field("title").String().MaxLen(maxSpeakerTitleLen)
	v.Field("bio").String().MaxLen(maxSpeakerBioLen)
}
