package emailqueue

import (
	"context"
	"fmt"
	"net/mail"
	"time"

	"github.com/resend/resend-go/v4"

	"eventin/internal/lib/singleline"
)

// ResendSender delivers queued emails using Resend.
type ResendSender struct {
	apiKey   string
	from     string
	enabled  bool
	siteName func(context.Context) string
}

// NewResendSender returns a Sender backed by Resend. siteName is read for every
// message and names the sender.
func NewResendSender(apiKey, from string, enabled bool, siteName func(context.Context) string) *ResendSender {
	return &ResendSender{apiKey: apiKey, from: from, enabled: enabled, siteName: siteName}
}

// namedSender replaces the display name of from, which stays as configured
// when there is no name or from is not a valid address.
func namedSender(from, name string) string {
	name = singleline.Clean(name)
	address, err := mail.ParseAddress(from)
	if name == "" || err != nil {
		return from
	}
	address.Name = name
	return address.String()
}

// Send delivers msg via Resend with a short bounded timeout.
func (s *ResendSender) Send(ctx context.Context, msg Message) error {
	if !s.enabled {
		return fmt.Errorf("email delivery disabled")
	}
	req := &resend.SendEmailRequest{
		From:    namedSender(s.from, s.siteName(ctx)),
		To:      []string{msg.To},
		Subject: singleline.Clean(msg.Subject),
		Text:    msg.Text,
		Html:    msg.HTML,
	}
	for _, att := range msg.Attachments {
		req.Attachments = append(req.Attachments, &resend.Attachment{
			Filename: att.Filename,
			Content:  att.Content,
		})
	}
	sendCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	_, err := resend.NewClient(s.apiKey).Emails.SendWithContext(sendCtx, req)
	return err
}
