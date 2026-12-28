package httpx

import (
	"context"
	"log/slog"
	"net/http"
	"time"
)

type logContextKey string

const LogContextKey logContextKey = "log_context"

type LogContext struct {
	err error
}

type responseRecorder struct {
	http.ResponseWriter
	status int
}

func (r *responseRecorder) WriteHeader(statusCode int) {
	r.status = statusCode
	r.ResponseWriter.WriteHeader(statusCode)
}

func LoggerMiddleware(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()

			responseWriter := &responseRecorder{ResponseWriter: w, status: http.StatusOK}

			logContext := &LogContext{}

			next.ServeHTTP(responseWriter, r.WithContext(context.WithValue(r.Context(), LogContextKey, logContext)))

			requestId := RequestIDFromCtx(r.Context())

			logAtrr := []any{
				slog.String("method", r.Method),
				slog.String("path", r.URL.Path),
				slog.Duration("duration", time.Duration(time.Since(start).Milliseconds())),
				slog.Int("status", responseWriter.status),
				slog.String("request_id", requestId),
			}

			if logContext.err != nil {
				logAtrr = append(logAtrr, "err", logContext.err.Error())
			}

			logger.Info("http", logAtrr...)
		})
	}
}
