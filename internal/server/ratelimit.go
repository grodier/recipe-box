package server

import (
	"net/http"
	"time"

	"github.com/grodier/recipe-box/internal/clientip"
	"github.com/grodier/recipe-box/internal/ratelimit"
)

func (s *Server) ipKey(r *http.Request) string {
	return clientip.RateLimitKey(s.clientIP(r))
}

func tooManyAttempts(w http.ResponseWriter, retryAfter time.Duration) string {
	ratelimit.SetRetryAfter(w, retryAfter)
	return ratelimit.TooManyAttemptsMessage(retryAfter)
}
