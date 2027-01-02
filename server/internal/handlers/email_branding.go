package handlers

import (
	"strings"

	"eventin/internal/lib/emailtpl"
	"eventin/internal/lib/siteimage"
	"eventin/internal/models"
)

// EmailBranding returns what an email shows of org for an installation at
// origin. A nil org (no identity saved) gives neutral branding.
func EmailBranding(org *models.Organizer, origin string) emailtpl.TemplateData {
	if org == nil {
		return emailtpl.TemplateData{}
	}
	data := emailtpl.TemplateData{
		OrganizerAppName: org.AppName,
		OrganizerName:    org.Name,
		OrganizerContact: org.Contact,
	}
	if org.LogoURL != "" {
		// The upload's own URL dies with the next upload; sent emails do not.
		data.LogoURL = strings.TrimRight(origin, "/") + siteimage.CurrentLogoURL
	}
	return data
}
