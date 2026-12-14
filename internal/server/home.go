package server

import "net/http"

func (s *Server) homeHandler(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, personalSpacePath, http.StatusSeeOther)
}
