package app

import (
	"context"
	"encoding/json"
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
	app := &App{
		mux:    http.NewServeMux(),
		addr:   addr,
		name:   name,
		logger: logger,
	}

	app.mux.HandleFunc("GET /healthz", app.healthz)
	return app
}

func (a *App) healthz(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"status": "ok",
	})
}

func (s *App) Handle(pattern string, h http.Handler) {
	s.mux.Handle(pattern, h)
}

func (a *App) Start(ctx context.Context) error {
	listener, err := net.Listen("tcp", a.addr)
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
