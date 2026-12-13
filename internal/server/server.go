// Package server is the app's HTTP server.
package server

import (
	"context"
	"errors"
	"fmt"
	"html/template"
	"log/slog"
	"net/http"
	"time"

	"github.com/alexedwards/scs/v2"
	"github.com/grodier/recipe-box/internal/assets"
	"github.com/grodier/recipe-box/internal/ui"
	"github.com/grodier/recipe-box/web"
)

const shutdownTimeout = 30 * time.Second

type Config struct {
	Port    int
	Env     string
	Version string
}

type Server struct {
	config    Config
	logger    *slog.Logger
	sessions  *scs.SessionManager
	static    *assets.Assets
	templates *template.Template
}

// New panics if the embedded build or templates don't load: both are compiled
// in, so that's a build error.
func New(cfg Config, logger *slog.Logger, sessions *scs.SessionManager) *Server {
	return &Server{
		config:    cfg,
		logger:    logger,
		sessions:  sessions,
		static:    assets.MustLoad(web.Dist),
		templates: template.Must(template.ParseFS(ui.Templates, "templates/*.html")),
	}
}

// Serve runs until ctx is canceled, then waits up to 30 seconds for requests
// in flight.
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
		return err
	case <-ctx.Done():
	}

	s.logger.Info("shutting down server")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return err
	}
	if err := <-errc; !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	s.logger.Info("server stopped gracefully")
	return nil
}
