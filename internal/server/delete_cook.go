package server

import (
	"errors"
	"net/http"
	"strings"

	"github.com/grodier/recipe-box/internal/cook"
	"github.com/grodier/recipe-box/internal/space"
	"github.com/grodier/recipe-box/internal/tid"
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
		formError(w, err)
		return
	}
	recipeTID, err := tid.Parse(r.PostForm.Get("recipe"))
	if err != nil {
		http.Error(w, "That form couldn't be read.", http.StatusBadRequest)
		return
	}
	from, sp := r.PostForm.Get("from"), currentSpace(r)
	page, err := s.ownCookPage(r, from)
	if err == nil {
		err = s.cooks.Delete(r.Context(), sp.ID, page.Cook.TID)
	}
	// Why: the second tap of a double tap finds the cook already gone.
	if err != nil && !errors.Is(err, cook.ErrNotFound) {
		s.cookError(w, r, err)
		return
	}
	landing := recipePath(sp.Key, recipeTID)
	if calendar, ok := fromCalendar(from, []space.Space{sp}); ok {
		landing = calendar.Path
	}
	http.Redirect(w, r, landing, http.StatusSeeOther)
}

func (c cookReactions) OthersStarsAndNotes() string {
	var theirs []string
	for _, r := range c.Others {
		what := "stars and note"
		if r.Note == "" {
			what = "stars"
		} else if r.Stars == 0 {
			what = "note"
		}
		theirs = append(theirs, r.AuthorName+"'s "+what)
	}
	if len(theirs) < 2 {
		return strings.Join(theirs, "")
	}
	last := len(theirs) - 1
	return strings.Join(theirs[:last], ", ") + ", and " + theirs[last]
}
