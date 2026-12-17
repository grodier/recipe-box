package server

import (
	"net/http"

	"github.com/grodier/recipe-box/internal/space"
)

func (s *Server) settingsHandler(w http.ResponseWriter, r *http.Request) {
	page, err := s.newLoggedInPage(r, space.PersonalKey, "settings")
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	s.render(w, r, http.StatusOK, "settings.html", page)
}
