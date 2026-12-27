package config

import (
	"errors"
	"log/slog"
	"net/mail"

	configenv "github.com/callmhejerry/go-sms/internal/platform/config_env"
)

type IdentityConfig struct {
	AppEnv      string
	ServiceName string
	LogLevel    slog.Level

	HTTPHost string
	HTTPPort int

	PostgresURL string

	SMTPHost     string
	SMTPPort     int
	SMTPUser     string
	SMTPSender   string
	SMTPPassword string
	SMTPTLSType  string
}

func NewIdentityConfig(lookUpEnv func(string) string) (*IdentityConfig, error) {
	r := configenv.NewConfigReader(lookUpEnv)

	config := &IdentityConfig{
		AppEnv:       r.Required("APP_ENV"),
		ServiceName:  r.Required("SERVICE_NAME"),
		HTTPHost:     r.Required("HTTP_HOST"),
		HTTPPort:     r.Int("HTTP_PORT", 8081),
		PostgresURL:  r.Required("POSTGRES_URL"),
		SMTPHost:     r.Required("SMTP_HOST"),
		SMTPPort:     r.Int("SMTP_PORT", 1025),
		SMTPUser:     r.String("SMTP_USER", ""),
		SMTPPassword: r.String("SMTP_PASSWORD", ""),
		SMTPSender:   r.Required("SMTP_SENDER"),
		SMTPTLSType:  r.String("SMTP_TLS_TYPE", "none"),
	}

	if err := config.LogLevel.UnmarshalText([]byte(r.String("LOG_LEVEL", "info"))); err != nil {
		return nil, err
	}
	if r.Err() != nil {
		return nil, r.Err()
	}

	if err := config.validate(); err != nil {
		return nil, err
	}
	return config, nil
}

func (c *IdentityConfig) validate() error {
	var errs []error

	if err := configenv.ValidateAppEnv(c.AppEnv); err != nil {
		errs = append(errs, err)
	}

	if c.AppEnv == "prod" && c.SMTPTLSType == "none" {
		errs = append(errs, errors.New(`SMTP_TLS_TYPE cannot be "none" for production environment`))
	}

	if c.AppEnv == "prod" && (c.SMTPUser == "" || c.SMTPPassword == "") {
		errs = append(errs, errors.New("SMTP_USERNAME  or SMTP_PASSWORD cannot be empty for production environment"))
	}

	address, err := mail.ParseAddress(c.SMTPSender)
	if err != nil || address.Address == "" {
		errs = append(errs, errors.New("SMTP_SENDER: invalid mail sender email"))
	}

	if len(errs) > 0 {
		return errors.Join(errs...)
	}
	return nil
}
