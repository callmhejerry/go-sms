package rpc

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"runtime/debug"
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

			attr := []any{
				slog.Any("procedure", req.Spec().Procedure),
				slog.Duration("duration", time.Since(start)),
				slog.String("request_id", httpx.RequestIDFromCtx(ctx)),
			}
			switch {
			case err != nil:
				if appErr, ok := errors.AsType[*app_error.AppError](err); ok {
					attr = append(attr, slog.Int("code", appErr.Status))
				}
				logger.ErrorContext(ctx, "rpc failed", attr...)
			case !req.Spec().IsClient:
				attr = append(attr, slog.Int("code", 200))
				logger.InfoContext(ctx, "rpc", attr...)
			}
			return response, err
		}
	}
}

func errorChecker() connect.UnaryInterceptorFunc {
	return func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(ctx context.Context, request connect.AnyRequest) (connect.AnyResponse, error) {
			response, err := next(ctx, request)
			if err == nil {
				return response, err
			}
			if apperr, ok := errors.AsType[*app_error.AppError](err); ok {
				return response, apperr
			}
			return response, app_error.Internal(err)
		}
	}
}

func recover(logger *slog.Logger) connect.HandlerOption {
	return connect.WithRecover(func(ctx context.Context, s connect.Spec, h http.Header, a any) error {
		logger.ErrorContext(
			ctx, "panic",
			"procedure", s.Procedure,
			"request_id", httpx.RequestIDFromCtx(ctx),
			"stack", string(debug.Stack()),
			"err", fmt.Sprint(a),
		)
		return app_error.Internal(nil)
	})
}
