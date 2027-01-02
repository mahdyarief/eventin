// Package authmail sends Authula's account emails in Indonesian, with the same
// site branding and sender as ticket emails.
package authmail

import (
	"context"
	"os"

	authulamodels "github.com/Authula/authula/models"
	emailplugin "github.com/Authula/authula/plugins/email"
	emailconstants "github.com/Authula/authula/plugins/email/constants"
	emailplugintypes "github.com/Authula/authula/plugins/email/types"

	"eventin/internal/lib/emailqueue"
	"eventin/internal/lib/emailtpl"
)

// Mailer is the mail service the account plugins send through. Their HTML is
// the body of the message; Mailer adds the site around it.
type Mailer struct {
	Sender emailqueue.Sender
	// Site returns the branding of the current identity, zero when none is saved.
	Site func(context.Context) emailtpl.TemplateData
}

func (m Mailer) SendEmail(ctx context.Context, to, subject, text, html string) error {
	site := m.Site(ctx)
	if site.OrganizerAppName != "" {
		subject += " — " + site.OrganizerAppName
	}
	return m.Sender.Send(ctx, emailqueue.Message{
		To:      to,
		Subject: subject,
		Text:    text + "\n\n" + emailtpl.SentBy(site),
		HTML:    emailtpl.WrapBrandedHTML(subject, html, site),
	})
}

// plugin takes the place of Authula's email plugin, whose sender name and
// layout are fixed at startup.
type plugin struct {
	*emailplugin.EmailPlugin
	mailer Mailer
}

// NewPlugin returns the plugin to register before the account plugins.
func NewPlugin(mailer Mailer) authulamodels.Plugin {
	return plugin{
		EmailPlugin: emailplugin.New(emailplugintypes.EmailPluginConfig{Enabled: true}),
		mailer:      mailer,
	}
}

// ignoredSettings lists the variables of Authula's own mailer that are set but
// have no effect, because every email goes out through Resend.
func ignoredSettings() []string {
	var set []string
	for _, name := range []string{
		emailconstants.EnvEmailProvider,
		emailconstants.EnvSMTPHost,
		emailconstants.EnvSMTPPort,
		emailconstants.EnvSMTPUser,
		emailconstants.EnvSMTPPass,
	} {
		if os.Getenv(name) != "" {
			set = append(set, name)
		}
	}
	return set
}

func (p plugin) Init(ctx *authulamodels.PluginContext) error {
	if ignored := ignoredSettings(); len(ignored) > 0 {
		ctx.Logger.Warn("email settings ignored: all email is sent through Resend with RESEND_API_KEY and FROM_ADDRESS", "ignored", ignored)
	}
	if err := installTemplates(); err != nil {
		return err
	}
	ctx.ServiceRegistry.Register(authulamodels.ServiceMailer.String(), p.mailer)
	return nil
}
