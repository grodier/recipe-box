package server

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func (s *Server) Handler() http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.GetHead)
	r.Use(s.sessions.LoadAndSave)
	r.Get("/", s.homeHandler)
	r.Get("/healthcheck", s.healthcheckHandler)
	r.Get("/static/*", s.staticHandler)
	return r
}
