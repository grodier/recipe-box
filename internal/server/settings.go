package server

import (
	"net/http"

	"github.com/grodier/recipe-box/internal/space"
)

type settingsPage struct {
	appPage
	Spaces []space.Space
}

func (s *Server) settingsHandler(w http.ResponseWriter, r *http.Request) {
	page := s.newAppPage(r, pageAt(navSettings))
	spaces, err := s.spaces.List(r.Context(), page.Account.ID)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	s.render(w, r, http.StatusOK, "settings.html", settingsPage{appPage: page, Spaces: spaces})
}
