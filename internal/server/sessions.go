package server

import (
	"database/sql"
	"net/http"
	"time"

	"github.com/alexedwards/scs/postgresstore"
	"github.com/alexedwards/scs/v2"
)

// You stay logged in until you log out or go 90 days without opening the site.
const sessionIdleTimeout = 90 * 24 * time.Hour

// A session never outlives a year, however often it is used.
const sessionLifetime = 365 * 24 * time.Hour

// NewSessionManager keeps sessions in db's sessions table. The session cookie
// is the only cookie the app sets, and it's essential, so there's no cookie
// banner; adding a non-essential cookie means revisiting that.
func NewSessionManager(db *sql.DB, env string) *scs.SessionManager {
	m := scs.New()
	m.Store = postgresstore.New(db)
	m.IdleTimeout = sessionIdleTimeout
	m.Lifetime = sessionLifetime
	m.Cookie.SameSite = http.SameSiteLaxMode
	m.Cookie.Secure = env == "production"
	return m
}
