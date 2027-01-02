package handlers

import "eventin/internal/app"

type Handlers struct {
	Organizer        *organizerHandler
	Event            *EventHandler
	Series           *seriesHandler
	Health           *healthHandler
	Category         *categoryHandler
	Speaker          *speakerHandler
	Location         *locationHandler
	Me               *meHandler
	WhatsAppTemplate *whatsappTemplateHandler
	EmailTemplate    *emailTemplateHandler
	EmailJob         *emailJobHandler
	AdminAccess      *adminAccessHandler
	Privacy          *privacyHandler
	APIKey           *apiKeyHandler
	Webhook          *webhookHandler
	Installation     *installationHandler
	Storefront       *storefrontHandler
}

func New(app *app.Application) *Handlers {
	return &Handlers{
		Health:           &healthHandler{app: app},
		Event:            &EventHandler{app: app},
		Series:           &seriesHandler{app: app},
		Organizer:        &organizerHandler{app: app},
		Category:         &categoryHandler{app: app},
		Speaker:          &speakerHandler{app: app},
		Location:         &locationHandler{app: app},
		Me:               &meHandler{app: app},
		WhatsAppTemplate: &whatsappTemplateHandler{app: app},
		EmailTemplate:    &emailTemplateHandler{app: app},
		EmailJob:         &emailJobHandler{app: app},
		AdminAccess:      &adminAccessHandler{app: app},
		Privacy:          &privacyHandler{app: app},
		APIKey:           &apiKeyHandler{app: app},
		Webhook:          &webhookHandler{app: app},
		Installation:     &installationHandler{app: app},
		Storefront:       &storefrontHandler{app: app},
	}
}
