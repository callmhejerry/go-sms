package rpc

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"runtime/debug"
	"strings"
	"time"

	"connectrpc.com/connect"
	"github.com/callmhejerry/go-sms/internal/platform/app_error"
	"github.com/callmhejerry/go-sms/internal/platform/httpx"
)

func requestIdInterceptor() connect.UnaryInterceptorFunc {
	return func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
			requestId := cmp.Or(req.Header().Get(httpx.REQUEST_ID_HEADER), httpx.RequestIDFromCtx(ctx))
			if requestId == "" {
				requestId = httpx.NewRequestID()
			}
			newCtx := httpx.WithRequestID(ctx, requestId)
			req.Header().Set(httpx.REQUEST_ID_HEADER, requestId)
			return next(newCtx, req)
		}
	}
}

func loggingInterceptor(logger *slog.Logger) connect.UnaryInterceptorFunc {
	return func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
			start := time.Now()
			response, err := next(ctx, req)
			code, failed := classifyError(err)

			attr := []any{
				slog.String("procedure", req.Spec().Procedure),
				slog.String("code", code),
				slog.Duration("duration", time.Duration(time.Since(start).Milliseconds())),
				slog.String("request_id", httpx.RequestIDFromCtx(ctx)),
			}

			if failed {
				attr = append(attr, "err", err.Error())
				logger.ErrorContext(ctx, "rpc failed", attr...)
			} else {
				if !req.Spec().IsClient {
					logger.InfoContext(ctx, "rpc", attr...)
				}
			}
			return response, err
		}
	}
}

func classifyError(err error) (string, bool) {
	if err == nil {
		return "ok", false
	}

	var appErr *app_error.AppError

	switch {
	case errors.As(err, &appErr):
		return app_error.ErrorCodeToConnectCode[appErr.Code].String(), true
	case errors.Is(err, context.DeadlineExceeded):
		return connect.CodeDeadlineExceeded.String(), true
	case errors.Is(err, context.Canceled):
		return "request cancelled", false
	default:
		return "", false
	}
}

type stackTrace struct {
	lines []string
}

func (s stackTrace) LogValue() slog.Value {
	return slog.AnyValue(s.lines)
}

// CaptureStack grabs the current stack trace and strips the top internal frames.
func captureStack(skipFrames int) slog.LogValuer {
	raw := strings.ReplaceAll(string(debug.Stack()), "\t", "  ")
	lines := strings.Split(strings.TrimSpace(raw), "\n")

	// Each stack frame takes 2 lines (function name + file:line), plus 1 header line.
	cut := 1 + (skipFrames * 2)
	if len(lines) > cut {
		lines = append(lines[:1], lines[cut:]...)
	}
	return stackTrace{lines: lines}
}

func recoverInterceptor(logger *slog.Logger, serviceName string) connect.HandlerOption {
	return connect.WithRecover(func(ctx context.Context, s connect.Spec, h http.Header, a any) error {
		logger.ErrorContext(
			ctx, "panic",
			"procedure", s.Procedure,
			"request_id", httpx.RequestIDFromCtx(ctx),
			slog.Any("stack", captureStack(2)),
			"err", fmt.Sprint(a),
		)
		return app_error.Internal(a.(error), serviceName)
	})
}

func deadlineInterceptor(duration time.Duration) connect.UnaryInterceptorFunc {
	return func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(ctx context.Context, request connect.AnyRequest) (connect.AnyResponse, error) {
			deadlineContext, cancel := context.WithTimeout(ctx, duration)
			defer cancel()
			return next(deadlineContext, request)
		}
	}
}

func errorConverterInterceptor() connect.UnaryInterceptorFunc {
	return func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(ctx context.Context, request connect.AnyRequest) (connect.AnyResponse, error) {
			response, err := next(ctx, request)
			if err == nil {
				return response, nil
			}
			if request.Spec().IsClient {
				return response, app_error.FromConnectError(err)
			}
			return response, app_error.ToConnectError(ctx, err)
		}
	}
}
