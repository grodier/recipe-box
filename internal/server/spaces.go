package server

import (
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/grodier/recipe-box/internal/space"
)

const personalKey = "self"

// Why: one function decides where you land: your default space's Recipes
// page. Until #56 adds the default space, that is always Personal.
func landingPath() string {
	return recipesPath(personalKey)
}

func recipesPath(key string) string {
	return "/spaces/" + key + "/recipes"
}

func (s *Server) spaceByKey(r *http.Request, key string) (space.Space, error) {
	if key != personalKey {
		return space.Space{}, space.ErrNotFound
	}
	a, _ := currentAccount(r)
	return s.spaces.Personal(r.Context(), a.ID)
}

func (s *Server) homeHandler(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, landingPath(), http.StatusSeeOther)
}

func (s *Server) spaceRedirectHandler(w http.ResponseWriter, r *http.Request) {
	key := chi.URLParam(r, "key")
	_, err := s.spaceByKey(r, key)
	if errors.Is(err, space.ErrNotFound) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	http.Redirect(w, r, recipesPath(key), http.StatusSeeOther)
}

func (s *Server) recipesHandler(w http.ResponseWriter, r *http.Request) {
	page, err := s.newLoggedInPage(r, chi.URLParam(r, "key"), "recipes")
	if errors.Is(err, space.ErrNotFound) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	s.render(w, r, http.StatusOK, "recipes.html", page)
}
