package server

import (
	"context"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/grodier/recipe-box/internal/space"
	"github.com/grodier/recipe-box/internal/tid"
)

// Why: one function decides your default space, where you land and what a
// page whose address names no space, like Settings, shows. Until #56 adds
// the default space, that is always Personal.
func defaultSpaceKey() string {
	return space.PersonalKey
}

func landingPath() string {
	return recipesPath(defaultSpaceKey())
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

func (s *Server) loadSpace(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key := chi.URLParam(r, "key")
		if key == "" {
			key = defaultSpaceKey()
		}
		sp, err := s.spaceByKey(r, key)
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
