package main

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/callmhejerry/go-sms/cmd/identity/config"
	"github.com/callmhejerry/go-sms/gen/go_sms/identity/v1/identityv1connect"
	identity_controller "github.com/callmhejerry/go-sms/internal/identity/controller"
	identity_repository "github.com/callmhejerry/go-sms/internal/identity/repository"
	identity_service "github.com/callmhejerry/go-sms/internal/identity/services"
	"github.com/callmhejerry/go-sms/internal/platform/app"
	"github.com/callmhejerry/go-sms/internal/platform/logger"
	"github.com/callmhejerry/go-sms/internal/platform/mailer"
	"github.com/callmhejerry/go-sms/internal/platform/postgres"
	"github.com/callmhejerry/go-sms/internal/platform/rpc"
	"github.com/joho/godotenv"
)

func main() {
	env := os.Getenv("APP_ENV")
	if env == "" {
		env = "dev"
		envFile := "./deploy/env/identity/.env"
		if err := godotenv.Load(envFile); err != nil {
			log.Fatalf("dotenv: %s", err.Error())
		}
	}

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	config, err := config.NewIdentityConfig(os.Getenv)
	if err != nil {
		fmt.Printf("Identity config: %s\n", err.Error())
		os.Exit(1)
	}
	logger := logger.New(env, os.Stdout, config.LogLevel, config.ServiceName)
	slog.SetDefault(logger)

	pool, err := postgres.New(ctx, config.PostgresURL, config.ServiceName)

	if err != nil {
		logger.Error("Failed to connect to postgres", "err", err.Error())
		os.Exit(1)
	}
	defer pool.Close()

	schoolRequestRepository := identity_repository.NewIdentityPostgresRepository(pool)
	authRepository := identity_repository.NewAuthRepository(pool)

	mailer, err := mailer.NewMailerService(config.SMTPHost, config.SMTPPort, config.SMTPSender)
	if err != nil {
		logger.Error("Failed to connect to mail server", "err", err.Error())
		os.Exit(1)
	}

	passwordHasher := identity_service.NewPasswordHasher(identity_service.Default, 4)
	schoolRequestService := identity_service.NewSchoolRequestService(schoolRequestRepository)
	authService := identity_service.NewAuthService(
		authRepository,
		passwordHasher,
		time.Now, mailer,
		logger)

	schoolRequestController := identity_controller.NewSchoolRequestGrpcController(schoolRequestService)
	authController := identity_controller.NewAuthGrpcController(authService)

	app := app.NewApp(config.ServiceName, fmt.Sprintf("%s:%d", config.HTTPHost, config.HTTPPort), logger)

	app.Handle(identityv1connect.NewSchoolServiceHandler(schoolRequestController, rpc.ServerOptions(logger, config.ServiceName)))
	app.Handle(identityv1connect.NewAuthServiceHandler(authController, rpc.ServerOptions(logger, config.ServiceName)))

	if err := app.Start(ctx); err != nil {
		logger.Error(config.ServiceName, "err", err.Error())
		os.Exit(1)
	}
}
