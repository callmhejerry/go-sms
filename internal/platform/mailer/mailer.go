package mailer

import (
	"context"
	"fmt"
	"html/template"
	"time"

	"github.com/callmhejerry/go-sms/internal/platform/app_error"
	"github.com/wneessen/go-mail"
)

const (
	invalidReceiverEmail = "INVALID_RECEIVER_EMAIL"
)

type MailerInterface interface {
	Send(ctx context.Context, to, subject string, body any, data any) error
}

type MailerService struct {
	client *mail.Client
	from   string
}

func NewMailerService(host string, port int, from string) (MailerInterface, error) {
	client, err := mail.NewClient(host, mail.WithPort(port), mail.WithTLSPolicy(mail.NoTLS))
	if err != nil {
		return nil, fmt.Errorf("Mail client: %w", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	if err := client.DialWithContext(ctx); err != nil {
		return nil, fmt.Errorf("Mail client: %w", err)
	}
	return &MailerService{from: from, client: client}, nil
}

func (m *MailerService) Send(ctx context.Context, to, subject string, body, data any,
) error {
	message := mail.NewMsg()
	if err := message.From(m.from); err != nil {
		return app_error.Internal(fmt.Errorf("Mail from: %w", err), "mailer")
	}
	if err := message.To(to); err != nil {
		return app_error.NewAppError(
			app_error.InvalidCode,
			invalidReceiverEmail, "mailer", "invalid receiver email", err)
	}

	message.Subject(subject)

	switch body := body.(type) {
	case *template.Template:
		err := message.SetBodyHTMLTemplate(body, data)
		if err != nil {
			return app_error.Internal(err, "mailer")
		}
	case string:
		message.SetBodyString(mail.TypeTextHTML, body)
	}

	if err := m.client.DialAndSendWithContext(ctx, message); err != nil {
		return app_error.Internal(fmt.Errorf("Send mail: %w", err), "mailer")
	}
	return nil
}
