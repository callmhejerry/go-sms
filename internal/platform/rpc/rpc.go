package rpc

import (
	"log/slog"

	"connectrpc.com/connect"
)

func ServerOptions(logger *slog.Logger) connect.HandlerOption {
	return connect.WithHandlerOptions(
		connect.WithInterceptors(
			requestIdInterceptor(),
			loggingInterceptor(logger),
			errorChecker(),
		),
		recover(logger),
	)
}
