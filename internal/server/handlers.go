package server

import (
	"bytes"
	"encoding/json"
	"net/http"

	"github.com/grodier/recipe-box/internal/account"
)

func (s *Server) homeHandler(w http.ResponseWriter, r *http.Request) {
	a, _ := currentAccount(r)
	w.Header().Set("Cache-Control", "no-store")
	s.render(w, r, http.StatusOK, "home.html", struct{ Account account.Account }{a})
}

func (s *Server) healthcheckHandler(w http.ResponseWriter, r *http.Request) {
	body := map[string]any{
		"status": "available",
		"system_info": map[string]string{
			"environment": s.config.Env,
			"version":     s.config.Version,
		},
	}
	js, err := json.Marshal(body)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write(append(js, '\n'))
}

func (s *Server) staticHandler(w http.ResponseWriter, r *http.Request) {
	if !s.static.Serve(w, r) {
		http.NotFound(w, r)
	}
}

// render writes the page with status, or a server error if it doesn't
// execute.
func (s *Server) render(w http.ResponseWriter, r *http.Request, status int, page string, data any) {
	var buf bytes.Buffer
	if err := s.templates.ExecuteTemplate(&buf, page, data); err != nil {
		s.serverError(w, r, err)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_, _ = buf.WriteTo(w)
}

func (s *Server) serverError(w http.ResponseWriter, r *http.Request, err error) {
	s.logger.Error(err.Error(), "method", r.Method, "uri", r.URL.RequestURI())
	http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
}

func (s *Server) crossOriginDenied(w http.ResponseWriter, r *http.Request) {
	http.Error(w, "This form was sent from another site, so it was refused.", http.StatusForbidden)
}
