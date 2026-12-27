package server

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5/middleware"
)

func (s *Server) logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
		defer func() {
			s.logger.Info("request",
				"ip", s.clientIP(r), "proto", r.Proto, "method", r.Method, "uri", r.URL.RequestURI(),
				"status", ww.Status(), "size", ww.BytesWritten(), "duration", time.Since(start))
		}()
		next.ServeHTTP(ww, r)
		if ww.Status() == 0 {
			// Why: net/http would send this 200 later, after the line is logged. A
			// panic skips it and sends nothing, so its line keeps status 0.
			ww.WriteHeader(http.StatusOK)
		}
	})
}
