package authmail

import (
	"fmt"
	"os"
	"strings"
)

// Authula takes the text of its emails from AUTHULA_TEMPLATE_* variables and
// has no other way to replace it.
const envPrefix = "AUTHULA_TEMPLATE_"

const (
	button   = `<p style="margin:24px 0;"><a href="%[1]s" target="_blank" rel="noopener noreferrer" style="display:inline-block;background:#0f766e;color:#ffffff;text-decoration:none;font-weight:600;font-size:14px;padding:12px 20px;border-radius:8px;">%[2]s</a></p><p style="font-size:13px;color:#71717a;">Jika tombol tidak berfungsi, buka tautan ini:<br /><span style="word-break:break-all;">%[1]s</span></p>`
	expiry   = `Tautan ini berlaku selama {{if ge .Expiry.Hours 1.0}}{{.Expiry.Hours}} jam{{else}}{{.Expiry.Minutes}} menit{{end}}.`
	greeting = "Halo {{.UserEmail}},"
)

// message is one account email. The link and its button label are empty for a
// plain notification.
type message struct {
	subject, intro, link, action, closing string
}

// messages is keyed by Authula's template name.
var messages = map[string]message{
	"VERIFY_EMAIL": {
		subject: "Verifikasi email Anda",
		intro:   "Konfirmasikan alamat email ini untuk mengaktifkan akun Anda.",
		link:    "{{.VerificationLink}}", action: "Verifikasi email",
		closing: "Abaikan email ini jika Anda tidak membuat akun.",
	},
	"PASSWORD_RESET_REQUEST": {
		subject: "Atur ulang kata sandi",
		intro:   "Kami menerima permintaan untuk mengatur ulang kata sandi akun Anda.",
		link:    "{{.ResetLink}}", action: "Atur ulang kata sandi",
		closing: "Abaikan email ini jika Anda tidak memintanya. Kata sandi Anda tidak berubah.",
	},
	"PASSWORD_CHANGED": {
		subject: "Kata sandi Anda telah diubah",
		intro:   "Kata sandi akun Anda berhasil diubah.",
		closing: "Jika bukan Anda yang mengubahnya, segera minta atur ulang kata sandi dari halaman masuk.",
	},
	"EMAIL_CHANGE_REQUEST": {
		subject: "Konfirmasi perubahan email",
		intro:   "Kami menerima permintaan untuk mengubah email akun Anda menjadi {{.NewEmail}}.",
		link:    "{{.ChangeLink}}", action: "Konfirmasi perubahan email",
		closing: "Abaikan email ini jika Anda tidak memintanya. Email akun Anda tidak berubah.",
	},
	"EMAIL_CHANGED": {
		subject: "Email akun Anda telah diubah",
		intro:   "Email akun Anda telah diubah dari {{.OldEmail}} menjadi {{.NewEmail}}.",
		closing: "Jika bukan Anda yang mengubahnya, segera hubungi penyelenggara.",
	},
	"MAGIC_LINK_SIGN_IN": {
		subject: "Tautan masuk Anda",
		intro:   "Gunakan tautan berikut untuk masuk ke akun Anda.",
		link:    "{{.MagicLink}}", action: "Masuk",
		closing: "Abaikan email ini jika Anda tidak memintanya.",
	},
}

func (m message) text() string {
	parts := []string{greeting, m.intro}
	if m.link != "" {
		parts = append(parts, m.action+":\n"+m.link, expiry)
	}
	return strings.Join(append(parts, m.closing), "\n\n")
}

func (m message) html() string {
	body := "<p>" + greeting + "</p><p>" + m.intro + "</p>"
	if m.link != "" {
		body += fmt.Sprintf(button, m.link, m.action) + "<p>" + expiry + "</p>"
	}
	return body + "<p>" + m.closing + "</p>"
}

// installTemplates makes Authula write its emails in Indonesian. A variable
// the operator already set wins. It must run before Authula starts.
func installTemplates() error {
	for name, m := range messages {
		for part, content := range map[string]string{"SUBJECT": m.subject, "TEXT": m.text(), "HTML": m.html()} {
			key := envPrefix + name + "_" + part
			if os.Getenv(key) != "" {
				continue
			}
			if err := os.Setenv(key, content); err != nil {
				return fmt.Errorf("set %s: %w", key, err)
			}
		}
	}
	return nil
}
