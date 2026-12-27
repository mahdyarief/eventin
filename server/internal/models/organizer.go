package models

type Organizer struct {
	AppName     string `json:"app_name"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Contact     string `json:"contact"`
}
