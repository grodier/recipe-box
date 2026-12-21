package server

import (
	"context"
	"errors"
	"net/http"
	"net/url"

	"github.com/go-chi/chi/v5"
	"github.com/grodier/recipe-box/internal/space"
	"github.com/grodier/recipe-box/internal/tid"
)

// Why: a function, not the constant, so #56 can return the space you chose
// as your default.
func defaultSpaceKey(*http.Request) string {
	return space.PersonalKey
}

func keyInAddress(r *http.Request) string {
	return chi.URLParam(r, "key")
}

func landingPath(*http.Request) string {
	return "/recipes"
}

func filteredRecipesPath(key string) string {
	return "/recipes?space=" + url.QueryEscape(key)
}

func spaceRecipesPath(key string) string {
	return "/spaces/" + key + "/recipes"
}

func addRecipePath(key string) string {
	return spaceRecipesPath(key) + "/new"
}

func recipePath(key string, id tid.TID) string {
	return spaceRecipesPath(key) + "/" + string(id)
}

const spaceContextKey = contextKey("space")

func currentSpace(r *http.Request) space.Space {
	sp, _ := r.Context().Value(spaceContextKey).(space.Space)
	return sp
}

func (s *Server) spaceByKey(r *http.Request, key string) (space.Space, error) {
	a, _ := currentAccount(r)
	spaces, err := s.spaces.List(r.Context(), a.ID)
	if err != nil {
		return space.Space{}, err
	}
	return findSpace(spaces, key)
}

func findSpace(spaces []space.Space, key string) (space.Space, error) {
	for _, sp := range spaces {
		if sp.Key == key {
			return sp, nil
		}
	}
	return space.Space{}, space.ErrNotFound
}

func (s *Server) loadSpace(key func(*http.Request) string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			sp, err := s.spaceByKey(r, key(r))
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
}

func (s *Server) homeHandler(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, landingPath(r), http.StatusSeeOther)
}

// Why: a space's own Recipes page became Recipes filtered to it, so old
// links and bookmarks still open that space's recipes.
func (s *Server) spaceRedirectHandler(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, filteredRecipesPath(currentSpace(r).Key), http.StatusSeeOther)
}
