package mailer

import (
	"context"
	"fmt"
	"html/template"
	"net/http"

	"github.com/callmhejerry/go-sms/internal/platform/app_error"
	"github.com/wneessen/go-mail"
)

type MailerInterface interface {
	Send(ctx context.Context, to, subject string, body any, data any) *app_error.AppError
}

type MailerService struct {
	from string
	host string
}

func NewMailerService(from string) MailerInterface {
	return &MailerService{from: from}
}

func (m *MailerService) Send(ctx context.Context, to, subject string, body, data any,
) *app_error.AppError {
	message := mail.NewMsg()
	if err := message.From(m.from); err != nil {
		return app_error.Internal(fmt.Errorf("Mail from: %w", err))
	}
	if err := message.To(to); err != nil {
		return app_error.NewAppError(
			"INVALID_RECEIVER_EMAIL",
			"invalid receiver email",
			http.StatusBadRequest, err)
	}

	message.Subject(subject)

	switch body := body.(type) {
	case *template.Template:
		message.SetBodyHTMLTemplate(body, data)
	case string:
		message.SetBodyString(mail.TypeTextHTML, body)
	}

	opts := []mail.Option{}

	client, err := mail.NewClient(m.host, opts...)
	if err != nil {
		return app_error.Internal(fmt.Errorf("Mail client: %w", err))
	}

	if err := client.DialAndSendWithContext(ctx); err != nil {
		return app_error.Internal(fmt.Errorf("Send mail: %w", err))
	}
	return nil
}
