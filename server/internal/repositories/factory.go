package repositories

import (
	"database/sql"

	"eventin/internal/lib/ticketcrypto"
)

type Repositories struct {
	Organizer        OrganizerRepository
	Event            EventRepository
	EventSeries      EventSeriesRepository
	Category         CategoryRepository
	Speaker          SpeakerRepository
	Location         LocationRepository
	User             UserRepository
	Access           AccessRepository
	WhatsAppTemplate WhatsAppTemplateRepository
	EmailTemplate    EmailTemplateRepository
	EmailJob         EmailJobRepository
	APIKey           APIKeyRepository
	Webhook          WebhookRepository
	Storefront       StorefrontRepository
}

// New builds every repository over db.
func New(db *sql.DB, ticketCipher *ticketcrypto.Cipher) Repositories {
	base := BaseRepository{DB: db}

	return Repositories{
		Event:            EventRepository{BaseRepository: base, ticketCipher: ticketCipher},
		EventSeries:      EventSeriesRepository{base},
		Organizer:        OrganizerRepository{base},
		Category:         CategoryRepository{base},
		Speaker:          SpeakerRepository{base},
		Location:         LocationRepository{base},
		User:             UserRepository{base},
		Access:           newAccessRepository(base),
		WhatsAppTemplate: WhatsAppTemplateRepository{base},
		EmailTemplate:    EmailTemplateRepository{base},
		EmailJob:         EmailJobRepository{base},
		APIKey:           APIKeyRepository{base},
		Webhook:          WebhookRepository{BaseRepository: base, cipher: ticketCipher},
		Storefront:       StorefrontRepository{base},
	}
}
