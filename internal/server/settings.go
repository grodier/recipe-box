package server

import (
	"net/http"

	"github.com/grodier/recipe-box/internal/space"
)

func (s *Server) settingsHandler(w http.ResponseWriter, r *http.Request) {
	sp, err := s.spaceByKey(r, space.PersonalKey)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	a, _ := currentAccount(r)
	s.render(w, r, http.StatusOK, "settings.html", appPage{Account: a, Space: sp, Section: "settings"})
}
