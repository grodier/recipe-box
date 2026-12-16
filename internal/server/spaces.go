package server

import (
	"net/http"

	"github.com/grodier/recipe-box/internal/account"
	"github.com/grodier/recipe-box/internal/space"
)

type bar struct {
	Account account.Account
	Space   space.Space
	Current string
}

type barPage struct {
	Bar bar
}

func (s *Server) personalSpaceHandler(w http.ResponseWriter, r *http.Request) {
	b, ok := s.bar(w, r, "")
	if !ok {
		return
	}
	s.render(w, r, http.StatusOK, "space.html", barPage{Bar: b})
}

func (s *Server) settingsHandler(w http.ResponseWriter, r *http.Request) {
	b, ok := s.bar(w, r, "settings")
	if !ok {
		return
	}
	s.render(w, r, http.StatusOK, "settings.html", barPage{Bar: b})
}

func (s *Server) bar(w http.ResponseWriter, r *http.Request, current string) (bar, bool) {
	a, _ := currentAccount(r)
	sp, err := s.spaces.Personal(r.Context(), a.ID)
	if err != nil {
		s.serverError(w, r, err)
		return bar{}, false
	}
	return bar{Account: a, Space: sp, Current: current}, true
}
