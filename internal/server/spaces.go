package server

import (
	"net/http"

	"github.com/grodier/recipe-box/internal/account"
	"github.com/grodier/recipe-box/internal/space"
)

// Why: Section is the page the bar marks as current; only "settings" is
// marked so far.
type bar struct {
	Account account.Account
	Space   space.Space
	Section string
}

func (s *Server) personalSpaceHandler(w http.ResponseWriter, r *http.Request) {
	b, ok := s.bar(w, r, "")
	if !ok {
		return
	}
	s.render(w, r, http.StatusOK, "space.html", b)
}

func (s *Server) settingsHandler(w http.ResponseWriter, r *http.Request) {
	b, ok := s.bar(w, r, "settings")
	if !ok {
		return
	}
	s.render(w, r, http.StatusOK, "settings.html", b)
}

func (s *Server) bar(w http.ResponseWriter, r *http.Request, section string) (bar, bool) {
	a, _ := currentAccount(r)
	sp, err := s.spaces.Personal(r.Context(), a.ID)
	if err != nil {
		s.serverError(w, r, err)
		return bar{}, false
	}
	return bar{Account: a, Space: sp, Section: section}, true
}
