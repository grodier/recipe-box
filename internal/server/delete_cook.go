package server

import (
	"errors"
	"net/http"

	"github.com/grodier/recipe-box/internal/cook"
	"github.com/grodier/recipe-box/internal/space"
)

func (s *Server) deleteCookHandler(w http.ResponseWriter, r *http.Request) {
	page, err := s.ownCookPage(r, r.URL.Query().Get("from"))
	if err != nil {
		s.cookError(w, r, err)
		return
	}
	s.render(w, r, http.StatusOK, "delete_cook.html", page)
}

func (s *Server) deleteCookFormHandler(w http.ResponseWriter, r *http.Request) {
	if err := parseForm(w, r); err != nil {
		s.formError(w, r, err)
		return
	}
	from, sp := r.PostForm.Get("from"), currentSpace(r)
	landing, err := s.findFromPage(r.Context(), from, []space.Space{sp})
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	page, err := s.ownCookPage(r, from)
	if err == nil {
		err = s.cooks.Delete(r.Context(), sp.ID, page.Cook.TID)
	}
	// Why: the second tap of a double tap finds the cook already gone.
	if err != nil && !errors.Is(err, cook.ErrNotFound) {
		s.cookError(w, r, err)
		return
	}
	http.Redirect(w, r, landing.Path, http.StatusSeeOther)
}
