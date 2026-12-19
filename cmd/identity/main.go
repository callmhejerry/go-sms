package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/callmhejerry/go-sms/gen/go_sms/identity/v1/identityv1connect"
	identity_controller "github.com/callmhejerry/go-sms/internal/identity/controller"
	identity_repository "github.com/callmhejerry/go-sms/internal/identity/repository"
	identity_service "github.com/callmhejerry/go-sms/internal/identity/services"
	"github.com/callmhejerry/go-sms/internal/platform/app"
	"github.com/callmhejerry/go-sms/internal/platform/logger"
	"github.com/callmhejerry/go-sms/internal/platform/postgres"
	"github.com/callmhejerry/go-sms/internal/platform/rpc"
)

func main() {
	serviceName := "identity"
	env := os.Getenv("SERVICE_ENV")
	if env == "" {
		env = "dev"
	}

	logger := logger.New(env, os.Stdout, slog.LevelInfo, serviceName)
	slog.SetDefault(logger)

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	pool, err := postgres.New(ctx, "postgres://go-sms:go-sms@localhost:5434/"+serviceName, serviceName)

	if err != nil {
		logger.Error("Failed to connect to postgres", "err", err.Error())
		os.Exit(1)
	}
	defer pool.Close()

	repository := identity_repository.NewIdentityPostgresRepository(pool)
	service := identity_service.New(repository)
	controller := identity_controller.NewGrpcController(service)

	app := app.NewApp(serviceName, ":8080", logger)

	app.Handle(identityv1connect.NewSchoolServiceHandler(controller, rpc.ServerOptions(logger)))

	if err := app.Start(ctx); err != nil {
		logger.Error(serviceName, "err", err.Error())
		os.Exit(1)
	}
}
