package server

import "net/http"

func (s *Server) settingsHandler(w http.ResponseWriter, r *http.Request) {
	s.render(w, r, http.StatusOK, "settings.html", newAppPage(r, pageAt(navSettings)))
}
