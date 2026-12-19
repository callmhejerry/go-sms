package app

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"time"
)

type App struct {
	mux    *http.ServeMux
	addr   string
	name   string
	logger *slog.Logger
}

func NewApp(name string, addr string, logger *slog.Logger) *App {
	return &App{
		mux:    http.NewServeMux(),
		addr:   addr,
		name:   name,
		logger: logger,
	}
}

func (s *App) Handle(pattern string, h http.Handler) {
	s.mux.Handle(pattern, h)
}

func (a *App) Start(ctx context.Context) error {
	listener, err := net.Listen("tcp", ":8080")
	if err != nil {
		return fmt.Errorf("listen: %w", err)
	}
	protocols := new(http.Protocols)
	protocols.SetHTTP1(true)
	protocols.SetUnencryptedHTTP2(true)

	srv := http.Server{
		Addr:              a.addr,
		Handler:           a.mux,
		Protocols:         protocols,
		ReadTimeout:       10 * time.Second,
		ReadHeaderTimeout: 5 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       2 * time.Minute,
		ErrorLog:          slog.NewLogLogger(a.logger.Handler(), slog.LevelWarn),
	}
	errChan := make(chan error, 1)
	go func() {
		a.logger.Info("listening", "addr", listener.Addr().String())
		err := srv.Serve(listener)
		errChan <- err
	}()

	select {
	case err := <-errChan:
		return err
	case <-ctx.Done():
	}
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	slog.Info("shutting down server")
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return err
	}
	a.logger.Info("stopped")
	return nil
}
