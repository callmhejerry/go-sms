package config

import (
	"log/slog"

	configenv "github.com/callmhejerry/go-sms/internal/platform/config_env"
)

type GatewayConfig struct {
	AppEnv       string
	ServiceName  string
	LogLevel     slog.Level
	UploadFolder string

	HTTPHost string
	HTTPPort int

	IdentityURL string
}

func LoadGatewayConfig(lookUp func(string) string) (*GatewayConfig, error) {
	r := configenv.NewConfigReader(lookUp)

	config := &GatewayConfig{
		AppEnv:       r.String("APP_ENV", "dev"),
		IdentityURL:  r.Required("IDENTITY_URL"),
		ServiceName:  r.String("SERVICE_NAME", "gateway"),
		UploadFolder: r.String("UPLOAD_FOLDER", "./uploads"),
		HTTPHost:     r.String("HTTP_HOST", "localhost"),
		HTTPPort:     r.Int("HTTP_PORT", 8080),
	}

	config.LogLevel.UnmarshalText([]byte(or(lookUp("LOG_LEVEL"), "info")))

	if r.Err() != nil {
		return nil, r.Err()
	}
	return config, nil
}

func or(this, that string) string {
	if this == "" {
		return that
	}
	return this
}
