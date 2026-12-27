package middleware

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/callmhejerry/go-sms/internal/platform/httpx"
)

type responseRecorder struct {
	http.ResponseWriter
	status int
}

func (r *responseRecorder) WriteHeader(statusCode int) {
	r.status = statusCode
	r.ResponseWriter.WriteHeader(statusCode)
}

func LoggerMiddleware(logger *slog.Logger) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			requestID := httpx.NewRequestID()

			w.Header().Set(httpx.REQUEST_ID_HEADER, requestID)
			cxtWithRequestID := httpx.WithRequestID(r.Context(), requestID)
			responseWriter := &responseRecorder{ResponseWriter: w, status: http.StatusOK}

			next.ServeHTTP(responseWriter, r.WithContext(cxtWithRequestID))

			logger.Info("request",
				slog.String("method", r.Method),
				slog.String("path", r.URL.Path),
				slog.Duration("duration", time.Duration(time.Since(start).Milliseconds())),
				slog.Int("status", responseWriter.status),
			)
		})
	}
}
