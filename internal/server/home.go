package server

import (
	"net/http"

	"github.com/grodier/recipe-box/internal/account"
	"github.com/grodier/recipe-box/internal/space"
)

const personalSpacePath = "/spaces/" + space.PersonalKey

func (s *Server) homeHandler(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, personalSpacePath, http.StatusSeeOther)
}

type spacePage struct {
	Account account.Account
	Space   space.Space
}

func (s *Server) personalSpaceHandler(w http.ResponseWriter, r *http.Request) {
	a, _ := currentAccount(r)
	sp, err := s.spaces.Personal(r.Context(), a.ID)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	s.render(w, r, http.StatusOK, "space.html", spacePage{Account: a, Space: sp})
}
