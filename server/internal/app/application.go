package app

import (
	"database/sql"
	"log/slog"

	authula "github.com/Authula/authula"

	"eventin/internal/config"
	"eventin/internal/lib/webhooks"
	"eventin/internal/repositories"
)

type Application struct {
	Config       config.Config
	Logger       *slog.Logger
	DB           *sql.DB
	Repositories repositories.Repositories
	Auth         *authula.Auth
	// Webhooks delivers signed events to admin-registered endpoints.
	Webhooks *webhooks.Dispatcher
}
