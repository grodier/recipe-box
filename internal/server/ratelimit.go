package server

import (
	"net/http"
	"strings"
	"time"

	"github.com/grodier/recipe-box/internal/clientip"
	"github.com/grodier/recipe-box/internal/ratelimit"
)

func (s *Server) clientIP(r *http.Request) string {
	ip, notPublic := clientip.FromRequest(r, s.config.ProxyHops)
	if notPublic {
		s.warnedProxyHops.Do(func() {
			entries := strings.Count(strings.Join(r.Header.Values("X-Forwarded-For"), ","), ",") + 1
			s.logger.Warn("client IP from X-Forwarded-For is not a public address; check -proxy-hops", "ip", ip, "entries", entries, "proxy_hops", s.config.ProxyHops)
		})
	}
	return ip
}

func (s *Server) ipKey(r *http.Request) string {
	return clientip.RateLimitKey(s.clientIP(r))
}

func tooManyAttempts(w http.ResponseWriter, retryAfter time.Duration) string {
	ratelimit.SetRetryAfter(w, retryAfter)
	return ratelimit.TooManyAttemptsMessage(retryAfter)
}
