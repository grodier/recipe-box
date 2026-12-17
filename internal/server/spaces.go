package server

import (
	"context"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/grodier/recipe-box/internal/space"
	"github.com/grodier/recipe-box/internal/tid"
)

// Why: one function decides where you land: your default space's Recipes
// page. Until #56 adds the default space, that is always Personal.
func landingPath() string {
	return recipesPath(space.PersonalKey)
}

func recipesPath(key string) string {
	return "/spaces/" + key + "/recipes"
}

func addRecipePath(key string) string {
	return recipesPath(key) + "/new"
}

func recipePath(key string, id tid.TID) string {
	return recipesPath(key) + "/" + string(id)
}

const spaceContextKey = contextKey("space")

func currentSpace(r *http.Request) space.Space {
	sp, _ := r.Context().Value(spaceContextKey).(space.Space)
	return sp
}

func (s *Server) spaceByKey(r *http.Request, key string) (space.Space, error) {
	if key != space.PersonalKey {
		return space.Space{}, space.ErrNotFound
	}
	a, _ := currentAccount(r)
	return s.spaces.Personal(r.Context(), a.ID)
}

// Why: every page under /spaces/{key} needs the space the address names, and
// answers 404 when the reader isn't in it.
func (s *Server) loadSpace(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sp, err := s.spaceByKey(r, chi.URLParam(r, "key"))
		if errors.Is(err, space.ErrNotFound) {
			http.NotFound(w, r)
			return
		}
		if err != nil {
			s.serverError(w, r, err)
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), spaceContextKey, sp)))
	})
}

func (s *Server) homeHandler(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, landingPath(), http.StatusSeeOther)
}

func (s *Server) spaceRedirectHandler(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, recipesPath(currentSpace(r).Key), http.StatusSeeOther)
}

func (s *Server) recipesHandler(w http.ResponseWriter, r *http.Request) {
	s.render(w, r, http.StatusOK, "recipes.html", newAppPage(r, "recipes"))
}
