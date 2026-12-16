package server

import "net/http"

func (s *Server) settingsHandler(w http.ResponseWriter, r *http.Request) {
	page, err := s.newLoggedInPage(r, settingsLink)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	s.render(w, r, http.StatusOK, "settings.html", page)
}
