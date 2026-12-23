package server

import "net/http"

func (s *Server) discoverHandler(w http.ResponseWriter, r *http.Request) {
	s.render(w, r, http.StatusOK, "discover.html", s.newAppPage(r, pageAt(navDiscover)))
}
