package emailqueue

import (
	"context"
	"fmt"
	"time"

	"github.com/resend/resend-go/v4"
)

// ResendSender delivers queued emails using Resend.
type ResendSender struct {
	apiKey  string
	from    string
	enabled bool
}

// NewResendSender returns a Sender backed by Resend.
func NewResendSender(apiKey, from string, enabled bool) *ResendSender {
	return &ResendSender{apiKey: apiKey, from: from, enabled: enabled}
}

// Send delivers msg via Resend with a short bounded timeout.
func (s *ResendSender) Send(ctx context.Context, msg Message) error {
	if !s.enabled {
		return fmt.Errorf("email delivery disabled")
	}
	req := &resend.SendEmailRequest{
		From:    s.from,
		To:      []string{msg.To},
		Subject: msg.Subject,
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
