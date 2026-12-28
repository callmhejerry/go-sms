package main

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/callmhejerry/go-sms/cmd/gateway/config"
	"github.com/callmhejerry/go-sms/gen/go_sms/identity/v1/identityv1connect"
	"github.com/callmhejerry/go-sms/internal/gateway/middleware"
	"github.com/callmhejerry/go-sms/internal/gateway/services/auth"
	schoolrequest "github.com/callmhejerry/go-sms/internal/gateway/services/school_request"
	upload_provider "github.com/callmhejerry/go-sms/internal/gateway/services/upload/providers"
	upload_service "github.com/callmhejerry/go-sms/internal/gateway/services/upload/service"
	"github.com/callmhejerry/go-sms/internal/platform/app"
	"github.com/callmhejerry/go-sms/internal/platform/httpx"
	"github.com/callmhejerry/go-sms/internal/platform/logger"
	"github.com/callmhejerry/go-sms/internal/platform/rpc"

	"github.com/joho/godotenv"
)

func main() {
	serviceName := "gateway"
	env := os.Getenv("APP_ENV")

	if env == "dev" || env == "" {
		env = "dev"
		os.Setenv("APP_ENV", env)
		if err := godotenv.Load("./deploy/env/gateway/.env"); err != nil {
			log.Fatalf("Load config: %s", err.Error())
		}
	}

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	config, err := config.LoadGatewayConfig(os.Getenv)
	if err != nil {
		fmt.Println(err)
	}
	logger := logger.New(env, os.Stdout, slog.LevelInfo, serviceName)
	loggerMiddleware := httpx.LoggerMiddleware(logger)
	app := app.NewApp(serviceName, fmt.Sprintf("%s:%d", config.HTTPHost, config.HTTPPort), logger)

	authClient := identityv1connect.NewAuthServiceClient(
		http.DefaultClient, config.IdentityURL, rpc.ClientOptions(logger),
	)
	schoolServiceClient := identityv1connect.NewSchoolServiceClient(
		http.DefaultClient, config.IdentityURL, rpc.ClientOptions(logger))

	localUploadProvider := upload_provider.NewLocalUploadProvider(config.UploadFolder)
	uploadService := upload_service.NewUploadService(localUploadProvider)
	cookieName := CookieName(env == "prod")
	identify := middleware.Identify(authClient, cookieName)

	authHandler := auth.NewAuthHandler(authClient, env == "prod", cookieName)
	schoolRequestHandler := schoolrequest.NewSchoolRequestHandler(schoolServiceClient, uploadService)

	api := http.NewServeMux()
	protectedApi := http.NewServeMux()

	app.Handle("/api/", http.StripPrefix("/api", httpx.RequestIDMiddleware(loggerMiddleware(api))))
	api.Handle("/", identify(protectedApi))

	authHandler.Mount(api, identify)
	schoolRequestHandler.Mount(protectedApi)

	app.Handle("/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.NotFound(w, r)
	}))

	if err := app.Start(ctx); err != nil {
		logger.Error(serviceName, "err", err.Error())
		os.Exit(1)
	}
}

func CookieName(secure bool) string {
	if secure {
		return "__Host-sms-session"
	}
	return "sms_session"
}
