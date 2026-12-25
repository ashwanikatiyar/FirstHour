// Package app builds every object, connects them, and runs the service.
package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"strconv"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/config"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/constants"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/handler"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/route"
)

// App is the assembled service.
type App struct {
	cfg    config.Config
	log    *slog.Logger
	router http.Handler
}

// New connects every part of the service.
func New(cfg config.Config, log *slog.Logger) *App {
	return &App{
		cfg:    cfg,
		log:    log,
		router: route.New(log, route.Handlers{Health: handler.NewHealth(log)}),
	}
}

// Run serves requests until ctx ends, then lets requests in progress finish.
func (a *App) Run(ctx context.Context) error {
	var listen net.ListenConfig
	listener, err := listen.Listen(ctx, "tcp", net.JoinHostPort("", strconv.Itoa(a.cfg.HTTP.Port)))
	if err != nil {
		return fmt.Errorf("listen: %w", err)
	}
	return a.serve(ctx, listener)
}

func (a *App) serve(ctx context.Context, listener net.Listener) error {
	// No write timeout: live map and relay sockets stay open for minutes.
	server := &http.Server{
		Handler:           a.router,
		ReadHeaderTimeout: constants.HTTPReadHeaderTimeout,
		ReadTimeout:       constants.HTTPReadTimeout,
		IdleTimeout:       constants.HTTPIdleTimeout,
		MaxHeaderBytes:    constants.HTTPMaxHeaderBytes,
		ErrorLog:          slog.NewLogLogger(a.log.Handler(), slog.LevelWarn),
	}

	failed := make(chan error, 1)
	go func() { failed <- server.Serve(listener) }()
	a.log.InfoContext(ctx, "server started", slog.String("address", listener.Addr().String()))

	select {
	case err := <-failed:
		return fmt.Errorf("serve: %w", err)
	case <-ctx.Done():
	}

	a.log.InfoContext(ctx, "server stopping")
	shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), a.cfg.App.ShutdownTimeout)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		return errors.Join(fmt.Errorf("shutdown: %w", err), server.Close())
	}
	return nil
}
