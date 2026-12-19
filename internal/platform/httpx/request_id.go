package httpx

import (
	"context"
	"crypto/rand"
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
