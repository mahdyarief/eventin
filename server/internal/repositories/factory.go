package repositories

import "database/sql"

type Repositories struct {
	Organizer OrganizerRepository
	Event     EventRepository
	Category  CategoryRepository
	User      UserRepository
}

// New builds every repository over db.
func New(db *sql.DB) Repositories {
	base := BaseRepository{DB: db}

	return Repositories{
		Event:     EventRepository{base},
		Organizer: OrganizerRepository{base},
		Category:  CategoryRepository{base},
		User:      UserRepository{base},
	}
}
