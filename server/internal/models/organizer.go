package models

// Organizer is the site identity. The image fields have
// their own endpoints and are ignored when a client sends them back.
type Organizer struct {
	AppName     string `json:"app_name"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Contact     string `json:"contact"`
	LogoURL     string `json:"logo_url"`
	IconURL     string `json:"icon_url"`
	HeroURL     string `json:"hero_url"`
	// HeroHidden shows the home page without any picture, the default included.
	HeroHidden bool `json:"hero_hidden"`
}

// OrganizerImage names one uploadable image of the site identity.
type OrganizerImage string

const (
	OrganizerLogo OrganizerImage = "logo"
	OrganizerIcon OrganizerImage = "icon"
	OrganizerHero OrganizerImage = "hero"
)
