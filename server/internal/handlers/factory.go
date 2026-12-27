package handlers

import "eventin/internal/app"

type Handlers struct {
	Organizer *organizerHandler
	Event     *EventHandler
	Health    *healthHandler
	Category  *categoryHandler
	Me        *meHandler
}

func New(app *app.Application) *Handlers {
	return &Handlers{
		Health:    &healthHandler{app: app},
		Event:     &EventHandler{app: app},
		Organizer: &organizerHandler{app: app},
		Category:  &categoryHandler{app: app},
		Me:        &meHandler{app: app},
	}
}
