package handlers

import "eventin/internal/app"

type Handlers struct {
	Organizer        *organizerHandler
	Event            *EventHandler
	Health           *healthHandler
	Category         *categoryHandler
	Speaker          *speakerHandler
	Location         *locationHandler
	Me               *meHandler
	WhatsAppTemplate *whatsappTemplateHandler
	EmailTemplate    *emailTemplateHandler
	EmailJob         *emailJobHandler
}

func New(app *app.Application) *Handlers {
	return &Handlers{
		Health:           &healthHandler{app: app},
		Event:            &EventHandler{app: app},
		Organizer:        &organizerHandler{app: app},
		Category:         &categoryHandler{app: app},
		Speaker:          &speakerHandler{app: app},
		Location:         &locationHandler{app: app},
		Me:               &meHandler{app: app},
		WhatsAppTemplate: &whatsappTemplateHandler{app: app},
		EmailTemplate:    &emailTemplateHandler{app: app},
		EmailJob:         &emailJobHandler{app: app},
	}
}
