package httpx

import (
	"context"
	"crypto/rand"
	"net/http"
)

const REQUEST_ID_HEADER = "X-Request-Id"

type requestId struct{}

func WithRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, requestId{}, id)
}

func RequestIDFromCtx(ctx context.Context) string {
	id, _ := ctx.Value(requestId{}).(string)
	return id
}

func NewRequestID() string {
	return rand.Text()
}

func RequestIDMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestID := NewRequestID()

		w.Header().Set(REQUEST_ID_HEADER, requestID)
		cxtWithRequestID := WithRequestID(r.Context(), requestID)

		next.ServeHTTP(w, r.WithContext(cxtWithRequestID))
	})
}
