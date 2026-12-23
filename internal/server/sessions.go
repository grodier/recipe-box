package server

import (
	"database/sql"
	"net/http"
	"time"

	"github.com/alexedwards/scs/postgresstore"
	"github.com/alexedwards/scs/v2"
)

const (
	sessionIdleTimeout = 90 * 24 * time.Hour
	sessionLifetime    = 365 * 24 * time.Hour
)

// NewSessionManager keeps sessions in db's sessions table. A session ends
// after 90 days unused, or a year after it began however often it is used.
// The app's only cookies are the session and the reader's time zone, which a
// script sets. Both are essential, so there's no cookie banner; adding a
// non-essential cookie means revisiting that.
func NewSessionManager(db *sql.DB, env string) *scs.SessionManager {
	m := scs.New()
	m.Store = postgresstore.New(db)
	m.IdleTimeout = sessionIdleTimeout
	m.Lifetime = sessionLifetime
	m.Cookie.SameSite = http.SameSiteLaxMode
	m.Cookie.Secure = env == "production"
	return m
}
