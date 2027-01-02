package main

import (
	"context"
	"log/slog"

	"eventin/internal/config"
	"eventin/internal/handlers"
	"eventin/internal/lib/authmail"
	"eventin/internal/lib/emailqueue"
	"eventin/internal/lib/emailtpl"
	"eventin/internal/repositories"
)

// siteBranding reads the identity for every message, so a change in the
// settings applies without a restart. An email still goes out, unbranded, when
// the identity cannot be read.
func siteBranding(cfg config.Config, organizers *repositories.OrganizerRepository, logger *slog.Logger) func(context.Context) emailtpl.TemplateData {
	return func(ctx context.Context) emailtpl.TemplateData {
		org, err := organizers.Get(ctx)
		if err != nil {
			logger.Error("read site identity for email", "err", err)
		}
		return handlers.EmailBranding(org, cfg.TicketOrigin())
	}
}

func newMailSender(cfg config.ConfigAuth, site func(context.Context) emailtpl.TemplateData) *emailqueue.ResendSender {
	return emailqueue.NewResendSender(cfg.ResendAPIKey, cfg.EmailFrom, cfg.EmailEnabled(), func(ctx context.Context) string {
		return site(ctx).OrganizerAppName
	})
}

func newAuthMailer(cfg config.Config, organizers *repositories.OrganizerRepository, logger *slog.Logger) authmail.Mailer {
	site := siteBranding(cfg, organizers, logger)
	return authmail.Mailer{Sender: newMailSender(cfg.Auth, site), Site: site}
}
