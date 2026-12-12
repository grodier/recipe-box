package server

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

// Handler returns the app's routes.
func (s *Server) Handler() http.Handler {
	r := chi.NewRouter()
	// Serves HEAD with the GET handler, for uptime checks and curl -I.
	r.Use(middleware.GetHead)
	r.Get("/", s.homeHandler)
	r.Get("/healthcheck", s.healthcheckHandler)
	r.Get("/static/*", s.staticHandler)
	return r
}
