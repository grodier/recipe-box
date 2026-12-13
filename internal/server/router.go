package server

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func (s *Server) Handler() http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.GetHead)

	// Refuses form posts from other sites, by Sec-Fetch-Site or Origin.
	cop := http.NewCrossOriginProtection()
	cop.SetDenyHandler(http.HandlerFunc(s.crossOriginDenied))
	r.Use(cop.Handler)

	r.Use(s.sessions.LoadAndSave)
	r.Get("/healthcheck", s.healthcheckHandler)
	r.Get("/static/*", s.staticHandler)

	r.Group(func(r chi.Router) {
		r.Use(s.authenticate)
		r.Get("/signup", s.signupHandler)
		r.Post("/signup", s.signupFormHandler)
		r.Get("/login", s.loginHandler)
		r.Post("/login", s.loginFormHandler)
		r.Post("/logout", s.logoutHandler)

		r.Group(func(r chi.Router) {
			r.Use(s.requireAccount)
			r.Get("/", s.homeHandler)
		})
	})
	return r
}
