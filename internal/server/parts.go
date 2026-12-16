package server

import "net/http"

func (s *Server) partsHandler(w http.ResponseWriter, r *http.Request) {
	s.render(w, r, http.StatusOK, "parts.html", struct{ LinkError string }{
		LinkError: "Enter a link starting with http:// or https://",
	})
}
