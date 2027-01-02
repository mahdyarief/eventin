package main

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"eventin/internal/config"
	"eventin/internal/lib/authmail"
	"eventin/internal/lib/emailqueue"
	"eventin/internal/lib/emailtpl"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

// captureResend answers Resend's API in process and returns the last request.
func captureResend(t *testing.T) *struct{ From, Subject string } {
	t.Helper()
	var sent struct{ From, Subject string }
	original := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = original })
	http.DefaultTransport = roundTripFunc(func(req *http.Request) (*http.Response, error) {
		if err := json.NewDecoder(req.Body).Decode(&sent); err != nil {
			return nil, err
		}
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": {"application/json"}},
			Body:       io.NopCloser(strings.NewReader(`{"id":"uji"}`)),
			Request:    req,
		}, nil
	})
	return &sent
}

// Ticket and account emails share the sender, so both must carry the site name,
// and a name stored with a line break must not make Resend refuse them.
func TestEmailsAreSentUnderTheSiteName(t *testing.T) {
	sent := captureResend(t)
	cfg := config.ConfigAuth{ResendAPIKey: "re_uji", EmailFrom: "Nama Lama <tiket@situs.example>"}
	for _, tc := range []struct{ name, appName, wantFrom, wantAccountSubject string }{
		{"site name", "Kajian Uji", `"Kajian Uji" <tiket@situs.example>`, "Verifikasi — Kajian Uji"},
		{"no identity", "", "Nama Lama <tiket@situs.example>", "Verifikasi"},
		{"stored line break", "Kajian\nUji", `"Kajian Uji" <tiket@situs.example>`, "Verifikasi — Kajian Uji"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			site := func(context.Context) emailtpl.TemplateData {
				return emailtpl.TemplateData{OrganizerAppName: tc.appName}
			}
			sender := newMailSender(cfg, site)
			if err := sender.Send(t.Context(), emailqueue.Message{To: "a@b.id", Subject: "Tiket\r\nBcc: c@d.id"}); err != nil {
				t.Fatal(err)
			}
			if sent.From != tc.wantFrom || sent.Subject != "Tiket  Bcc: c@d.id" {
				t.Errorf("ticket email: from %q, subject %q", sent.From, sent.Subject)
			}
			mailer := authmail.Mailer{Sender: sender, Site: site}
			if err := mailer.SendEmail(t.Context(), "a@b.id", "Verifikasi", "teks", "<p>teks</p>"); err != nil {
				t.Fatal(err)
			}
			if sent.From != tc.wantFrom || sent.Subject != tc.wantAccountSubject {
				t.Errorf("account email: from %q, subject %q", sent.From, sent.Subject)
			}
		})
	}
}
