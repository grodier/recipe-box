package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"strconv"
)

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

func (s *Server) render(w http.ResponseWriter, r *http.Request, status int, page string, data any) {
	if err := s.tryRender(w, status, page, data); err != nil {
		s.serverError(w, r, err)
	}
}

func (s *Server) tryRender(w http.ResponseWriter, status int, page string, data any) error {
	var buf bytes.Buffer
	if err := s.templates.ExecuteTemplate(&buf, page, data); err != nil {
		return err
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	// Why: when a session can't be saved, its library sends the error page and
	// then lets the handler write too; the length keeps the second page out.
	w.Header().Set("Content-Length", strconv.Itoa(buf.Len()))
	w.WriteHeader(status)
	_, _ = buf.WriteTo(w)
	return nil
}
