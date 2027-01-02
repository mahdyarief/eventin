package handlers

import (
	"testing"

	"eventin/internal/lib/emailtpl"
	"eventin/internal/models"
)

func TestEmailBranding(t *testing.T) {
	const origin = "https://situs.example/"
	if got := EmailBranding(nil, origin); got != (emailtpl.TemplateData{}) {
		t.Errorf("no identity: %+v", got)
	}
	org := models.Organizer{AppName: "Kajian Uji", Name: "Panitia Uji", Contact: "0812"}
	want := emailtpl.TemplateData{OrganizerAppName: "Kajian Uji", OrganizerName: "Panitia Uji", OrganizerContact: "0812"}
	if got := EmailBranding(&org, origin); got != want {
		t.Errorf("without a logo: %+v", got)
	}
	org.LogoURL = "/api/v1/media/site/a.png"
	want.LogoURL = "https://situs.example/api/v1/media/site/logo"
	if got := EmailBranding(&org, origin); got != want {
		t.Errorf("with a logo: %+v", got)
	}
}
