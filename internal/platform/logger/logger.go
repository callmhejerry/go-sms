package logger

import (
	"io"
	"log/slog"
)

func New(env string, output io.Writer, level slog.Level, service string) *slog.Logger {
	var handler slog.Handler
	if env == "prod" {
		handler = slog.NewJSONHandler(output, &slog.HandlerOptions{
			Level: level,
		})
	} else {
		handler = slog.NewTextHandler(output, &slog.HandlerOptions{
			Level: level,
		})
	}

	logger := slog.New(handler).With("service", service)
	return logger
}
