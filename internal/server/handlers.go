package server

import (
	"bytes"
	"encoding/json"
	"html/template"
	"net/http"
)

func (s *Server) homeHandler(w http.ResponseWriter, r *http.Request) {
	data := struct{ Assets template.HTML }{s.static.Tags()}
	// Rendered into a buffer, so a template error never sends half a page.
	var buf bytes.Buffer
	if err := s.templates.ExecuteTemplate(&buf, "home.html", data); err != nil {
		s.serverError(w, r, err)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = buf.WriteTo(w)
}

// healthcheckHandler always answers 200: Render's health check only reads the
// status code.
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

// staticHandler serves the frontend build under /static (see
// assets.Assets.Serve).
func (s *Server) staticHandler(w http.ResponseWriter, r *http.Request) {
	if !s.static.Serve(w, r) {
		http.NotFound(w, r)
	}
}

func (s *Server) serverError(w http.ResponseWriter, r *http.Request, err error) {
	s.logger.Error(err.Error(), "method", r.Method, "uri", r.URL.RequestURI())
	http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
}
