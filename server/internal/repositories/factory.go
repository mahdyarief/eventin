package repositories

import "database/sql"

type Repositories struct {
	Organizer        OrganizerRepository
	Event            EventRepository
	EventSeries      EventSeriesRepository
	Category         CategoryRepository
	Speaker          SpeakerRepository
	Location         LocationRepository
	User             UserRepository
	WhatsAppTemplate WhatsAppTemplateRepository
	EmailTemplate    EmailTemplateRepository
	EmailJob         EmailJobRepository
}

// New builds every repository over db.
func New(db *sql.DB) Repositories {
	base := BaseRepository{DB: db}

	return Repositories{
		Event:            EventRepository{base},
		EventSeries:      EventSeriesRepository{base},
		Organizer:        OrganizerRepository{base},
		Category:         CategoryRepository{base},
		Speaker:          SpeakerRepository{base},
		Location:         LocationRepository{base},
		User:             UserRepository{base},
		WhatsAppTemplate: WhatsAppTemplateRepository{base},
		EmailTemplate:    EmailTemplateRepository{base},
		EmailJob:         EmailJobRepository{base},
	}
}
