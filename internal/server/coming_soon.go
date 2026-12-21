package server

import "net/http"

func (s *Server) comingSoon(section, name string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s.render(w, r, http.StatusOK, "coming_soon.html", struct {
			appPage
			Name string
		}{newAppPage(r, section), name})
	}
}
