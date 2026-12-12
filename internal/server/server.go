// Package server is the app's HTTP server: its routes, their handlers, and
// serving until shutdown.
package server

import (
	"context"
	"errors"
	"fmt"
	"html/template"
	"log/slog"
	"net/http"
	"time"

	"github.com/grodier/recipe-box/internal/assets"
	"github.com/grodier/recipe-box/internal/ui"
	"github.com/grodier/recipe-box/web"
)

// shutdownTimeout is how long Serve waits for requests in flight once its
// context is canceled.
const shutdownTimeout = 30 * time.Second

// Config is what the server needs from the command line.
type Config struct {
	Port int
	// Env is development or production.
	Env string
	// Version identifies the build; /healthcheck reports it.
	Version string
}

// Server serves the app: the home page, /healthcheck and the frontend build.
type Server struct {
	config    Config
	logger    *slog.Logger
	static    *assets.Assets
	templates *template.Template
}

// New returns a server for the embedded frontend build and templates. It
// panics if they don't load: both are compiled in, so that's a build error.
func New(cfg Config, logger *slog.Logger) *Server {
	return &Server{
		config:    cfg,
		logger:    logger,
		static:    assets.MustLoad(web.Dist),
		templates: template.Must(template.ParseFS(ui.Templates, "templates/*.html")),
	}
}

// Serve listens on the configured port until ctx is canceled, then shuts
// down, waiting up to 30 seconds for requests in flight. It returns early with
// the error if the server fails to start, e.g. the port is in use.
func (s *Server) Serve(ctx context.Context) error {
	srv := &http.Server{
		Addr:              fmt.Sprintf(":%d", s.config.Port),
		Handler:           s.Handler(),
		ErrorLog:          slog.NewLogLogger(s.logger.Handler(), slog.LevelError),
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       time.Minute,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      30 * time.Second,
	}

	s.logger.Info("starting server", "addr", srv.Addr, "env", s.config.Env, "version", s.config.Version)
	errc := make(chan error, 1)
	go func() { errc <- srv.ListenAndServe() }()

	select {
	case err := <-errc:
		// Only Serve calls Shutdown, so this is a failure to start.
		return err
	case <-ctx.Done():
	}

	s.logger.Info("shutting down server")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return err
	}
	// ListenAndServe returns ErrServerClosed as soon as Shutdown starts.
	if err := <-errc; !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	s.logger.Info("server stopped gracefully")
	return nil
}
