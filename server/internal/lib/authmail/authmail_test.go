package authmail

import (
	"bytes"
	"context"
	"log/slog"
	"regexp"
	"strings"
	"testing"
	"time"

	emailtemplate "github.com/Authula/authula/core/email/template"
	authulamodels "github.com/Authula/authula/models"
	passwordtypes "github.com/Authula/authula/plugins/email-password/types"
	magiclinktypes "github.com/Authula/authula/plugins/magic-link/types"

	"eventin/internal/lib/emailqueue"
	"eventin/internal/lib/emailtpl"
)

type services map[string]any

func (s services) Register(name string, service any) { s[name] = service }
func (s services) Get(name string) any               { return s[name] }

type recorder struct{ sent emailqueue.Message }

func (r *recorder) Send(_ context.Context, msg emailqueue.Message) error {
	r.sent = msg
	return nil
}

const testLink = "https://situs.example/api/v1/auth/x?token=abc&callback_url=%2Fme"

// Each case renders through Authula's own manager and data, so a renamed
// template or field in an upgrade fails here.
func TestAccountEmailsAreIndonesianAndBranded(t *testing.T) {
	if err := installTemplates(); err != nil {
		t.Fatal(err)
	}
	branded := emailtpl.TemplateData{OrganizerAppName: "Kajian Uji", OrganizerName: "Panitia Uji", LogoURL: "https://situs.example/logo"}
	english := regexp.MustCompile(`(?i)\b(your|please|click|link below|hi|hello|sign in)\b|eventin`)
	for _, tc := range []struct {
		name, subject, wantText string
		link                    bool
		data                    any
	}{
		{"verify_email", "Verifikasi email Anda", "berlaku selama 24 jam", true,
			passwordtypes.VerifyEmailContext{UserEmail: "a@b.id", VerificationLink: testLink, Expiry: 24 * time.Hour}},
		{"password_reset_request", "Atur ulang kata sandi", "berlaku selama 1 jam", true,
			passwordtypes.PasswordResetContext{UserEmail: "a@b.id", ResetLink: testLink, Expiry: time.Hour}},
		{"password_changed", "Kata sandi Anda telah diubah", "Halo a@b.id", false,
			passwordtypes.PasswordChangedContext{UserEmail: "a@b.id"}},
		{"email_change_request", "Konfirmasi perubahan email", "baru@b.id", true,
			passwordtypes.EmailChangeRequestContext{UserEmail: "a@b.id", OldEmail: "a@b.id", NewEmail: "baru@b.id", ChangeLink: testLink, Expiry: time.Hour}},
		{"email_changed", "Email akun Anda telah diubah", "dari a@b.id menjadi baru@b.id", false,
			passwordtypes.EmailChangedNotificationContext{UserEmail: "a@b.id", OldEmail: "a@b.id", NewEmail: "baru@b.id"}},
		{"magic_link_sign_in", "Tautan masuk Anda", "berlaku selama 15 menit", true,
			magiclinktypes.MagicLinkSignInContext{UserEmail: "a@b.id", MagicLink: testLink, Expiry: 15 * time.Minute}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			manager := emailtemplate.NewManager()
			if err := manager.Register(emailtemplate.Definition{Name: tc.name, Subject: "Your email", Text: "Hello", HTML: "Hello"}); err != nil {
				t.Fatal(err)
			}
			subject, text, html, err := manager.Render(tc.name, tc.data)
			if err != nil {
				t.Fatal(err)
			}
			var out recorder
			mailer := Mailer{Sender: &out, Site: func(context.Context) emailtpl.TemplateData { return branded }}
			if err := mailer.SendEmail(t.Context(), "a@b.id", subject, text, html); err != nil {
				t.Fatal(err)
			}
			if out.sent.To != "a@b.id" || out.sent.Subject != tc.subject+" — Kajian Uji" {
				t.Errorf("to %q, subject %q", out.sent.To, out.sent.Subject)
			}
			for _, body := range []string{out.sent.Subject, out.sent.Text, out.sent.HTML} {
				if found := english.FindString(body); found != "" {
					t.Errorf("untranslated or unbranded %q in: %s", found, body)
				}
			}
			if !strings.Contains(out.sent.Text, tc.wantText) || !strings.HasSuffix(out.sent.Text, "dikirim oleh Panitia Uji.") {
				t.Errorf("text: %s", out.sent.Text)
			}
			if !strings.Contains(out.sent.HTML, `alt="Kajian Uji"`) {
				t.Errorf("html has no logo: %s", out.sent.HTML)
			}
			if tc.link && (!strings.Contains(out.sent.Text, testLink) || !strings.Contains(out.sent.HTML, `href="`+strings.ReplaceAll(testLink, "&", "&amp;")+`"`)) {
				t.Errorf("link changed: %s\n%s", out.sent.Text, out.sent.HTML)
			}
		})
	}
}

func TestIgnoredSettings(t *testing.T) {
	for _, name := range []string{"EMAIL_PROVIDER", "SMTP_HOST", "SMTP_PORT", "SMTP_USER", "SMTP_PASS"} {
		t.Setenv(name, "")
	}
	init := func() string {
		var log bytes.Buffer
		ctx := &authulamodels.PluginContext{
			Logger:          slog.New(slog.NewTextHandler(&log, nil)),
			ServiceRegistry: services{},
		}
		if err := NewPlugin(Mailer{}).Init(ctx); err != nil {
			t.Fatal(err)
		}
		return log.String()
	}
	if log := init(); log != "" {
		t.Errorf("warned without any setting: %s", log)
	}
	t.Setenv("SMTP_HOST", "smtp.example")
	t.Setenv("SMTP_PASS", "nilai-rahasia")
	log := init()
	if !strings.Contains(log, "level=WARN") || !strings.Contains(log, "SMTP_HOST SMTP_PASS") || strings.Contains(log, "nilai-rahasia") {
		t.Errorf("log = %s", log)
	}
}

func TestOperatorTemplateWins(t *testing.T) {
	t.Setenv("AUTHULA_TEMPLATE_VERIFY_EMAIL_SUBJECT", "Subjek sendiri")
	if err := installTemplates(); err != nil {
		t.Fatal(err)
	}
	manager := emailtemplate.NewManager()
	if err := manager.Register(emailtemplate.Definition{Name: "verify_email"}); err != nil {
		t.Fatal(err)
	}
	subject, _, _, err := manager.Render("verify_email", passwordtypes.VerifyEmailContext{})
	if err != nil || subject != "Subjek sendiri" {
		t.Fatalf("subject = %q, %v", subject, err)
	}
}
