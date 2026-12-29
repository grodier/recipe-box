package server

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func (s *Server) Handler() http.Handler {
	r := chi.NewRouter()
	r.Use(s.logRequests)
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
			r.Get("/recipes", s.recipesHandler)
			r.Get("/recipes/new", s.addRecipeHandler)
			r.Post("/recipes/new", s.addRecipeFormHandler)
			r.Get("/cooks/new", s.logCookHandler)
			r.Post("/cooks/new", s.logCookFormHandler)
			r.Get("/spaces/new", s.newSpaceHandler)
			r.Post("/spaces/new", s.newSpaceFormHandler)
			r.Route("/spaces/{key}", func(r chi.Router) {
				r.Use(s.loadSpace(keyInAddress))
				r.Get("/", s.spaceHandler)
				r.Post("/default", s.makeDefaultHandler)
				r.Get("/recipes/{tid}", s.recipeHandler)
				r.Get("/recipes/{tid}/edit", s.editRecipeHandler)
				r.Post("/recipes/{tid}/edit", s.editRecipeFormHandler)
				r.Get("/cooks/{tid}", s.cookHandler)
				r.Get("/cooks/{tid}/edit", s.editCookHandler)
				r.Post("/cooks/{tid}/edit", s.editCookFormHandler)
				r.Get("/cooks/{tid}/delete", s.deleteCookHandler)
				r.Post("/cooks/{tid}/delete", s.deleteCookFormHandler)
				r.Post("/cooks/{tid}/stars", s.starsFormHandler)
				r.Get("/cooks/{tid}/note", s.noteHandler)
				r.Post("/cooks/{tid}/note", s.noteFormHandler)
			})
			r.Get("/calendar", s.calendarHandler)
			r.Get("/discover", s.discoverHandler)
			r.Get("/settings", s.settingsHandler)
		})
	})
	r.With(s.authenticate).NotFound(s.notFound)
	// Why: an address only a form posts to, like /logout, isn't a page to open.
	r.With(s.authenticate).MethodNotAllowed(s.notFound)
	return r
}
