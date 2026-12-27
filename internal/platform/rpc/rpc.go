package rpc

import (
	"log/slog"
	"time"

	"connectrpc.com/connect"
)

var requestDuration = 2 * time.Second

func ServerOptions(logger *slog.Logger, serviceName string) connect.HandlerOption {
	return connect.WithHandlerOptions(
		connect.WithInterceptors(
			requestIdInterceptor(),
			errorConverterInterceptor(),
			loggingInterceptor(logger),
		),
		recoverInterceptor(logger, serviceName),
	)
}

func ClientOptions(logger *slog.Logger) connect.ClientOption {
	return connect.WithClientOptions(
		connect.WithInterceptors(
			requestIdInterceptor(),
			loggingInterceptor(logger),
			errorConverterInterceptor(),
			deadlineInterceptor(requestDuration),
		),
	)
}
