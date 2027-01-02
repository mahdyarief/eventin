package models

// Organizer is the site identity. The image URLs are derived from the stored
// files and are ignored when a client sends them back.
type Organizer struct {
	AppName     string `json:"app_name"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Contact     string `json:"contact"`
	LogoURL     string `json:"logo_url"`
	IconURL     string `json:"icon_url"`
}

// OrganizerImage names one uploadable image of the site identity.
type OrganizerImage string

const (
	OrganizerLogo OrganizerImage = "logo"
	OrganizerIcon OrganizerImage = "icon"
)
