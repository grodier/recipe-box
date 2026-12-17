package server

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func (s *Server) Handler() http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.GetHead)

	cop := http.NewCrossOriginProtection()
	cop.SetDenyHandler(http.HandlerFunc(s.crossOriginDenied))
	r.Use(cop.Handler)

	r.Use(s.sessions.LoadAndSave)
	r.Get("/healthcheck", s.healthcheckHandler)
	r.Get("/static/*", s.staticHandler)
	if s.config.Env == "development" {
		r.Get("/dev/parts", s.partsHandler)
	}

	r.Group(func(r chi.Router) {
		r.Use(s.authenticate)
		r.Get("/signup", s.signupHandler)
		r.Post("/signup", s.signupFormHandler)
		r.Get("/login", s.loginHandler)
		r.Post("/login", s.loginFormHandler)
		r.Post("/logout", s.logoutHandler)

		r.Group(func(r chi.Router) {
			r.Use(s.requireAccount, noStore)
			r.Get("/", s.homeHandler)
			r.Get("/spaces/{key}", s.spaceRedirectHandler)
			r.Get("/spaces/{key}/recipes", s.recipesHandler)
			r.Get("/spaces/{key}/recipes/new", s.newRecipeHandler)
			r.Post("/spaces/{key}/recipes/new", s.newRecipeFormHandler)
			r.Get("/spaces/{key}/recipes/{tid}", s.recipeHandler)
			r.Get("/settings", s.settingsHandler)
		})
	})
	return r
}
