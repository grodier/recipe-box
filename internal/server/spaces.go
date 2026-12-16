package server

import "net/http"

func (s *Server) personalSpaceHandler(w http.ResponseWriter, r *http.Request) {
	page, err := s.newLoggedInPage(r, "")
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	s.render(w, r, http.StatusOK, "space.html", page)
}
