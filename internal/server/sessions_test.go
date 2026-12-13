package server

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/grodier/recipe-box/internal/psql/psqltest"
)

// newSessionRouter is the real router plus two routes that use the session.
func newSessionRouter(t *testing.T, env string) *chi.Mux {
	t.Helper()
	db := psqltest.NewDB(t)
	sm := NewSessionManager(db, env)
	r := New(Config{Env: env}, slog.New(slog.NewTextHandler(io.Discard, nil)), sm, nil).Handler().(*chi.Mux)
	r.Get("/test/put", func(w http.ResponseWriter, r *http.Request) {
		sm.Put(r.Context(), "dish", "carbonara")
	})
	r.Get("/test/get", func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, sm.GetString(r.Context(), "dish"))
	})
	return r
}

func migrated(t *testing.T) {
	t.Helper()
	db := psqltest.NewDB(t)
	// The shared database is migrated before the tests run (make check, CI);
	// this fails with a clear message if it isn't.
	var n int
	if err := db.QueryRow(`SELECT count(*) FROM sessions`).Scan(&n); err != nil {
		t.Fatalf("the sessions table is missing; run the migrations: %v", err)
	}
}

func TestSessionSurvivesRequests(t *testing.T) {
	migrated(t)
	r := newSessionRouter(t, "development")

	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/test/put", nil))
	cookies := rr.Result().Cookies()
	if len(cookies) != 1 || cookies[0].Name != "session" {
		t.Fatalf("cookies = %v, want one session cookie", cookies)
	}
	token := cookies[0].Value
	t.Cleanup(func() {
		_, _ = psqltest.NewDB(t).Exec(`DELETE FROM sessions WHERE token = $1`, token)
	})

	req := httptest.NewRequest(http.MethodGet, "/test/get", nil)
	req.AddCookie(cookies[0])
	rr = httptest.NewRecorder()
	r.ServeHTTP(rr, req)
	if got := rr.Body.String(); got != "carbonara" {
		t.Errorf("session value in the next request = %q, want %q", got, "carbonara")
	}

	var expiry time.Time
	if err := psqltest.NewDB(t).QueryRow(`SELECT expiry FROM sessions WHERE token = $1`, token).Scan(&expiry); err != nil {
		t.Fatalf("the session row isn't in the sessions table: %v", err)
	}
	// The second request renewed the idle timeout.
	if want := time.Now().Add(90 * 24 * time.Hour); expiry.Before(want.Add(-time.Minute)) || expiry.After(want.Add(time.Minute)) {
		t.Errorf("session expires %v, want about 90 days from now (%v)", expiry, want)
	}
}

func TestSessionCookie(t *testing.T) {
	migrated(t)
	for _, tt := range []struct {
		env    string
		secure bool
	}{{"development", false}, {"production", true}} {
		t.Run(tt.env, func(t *testing.T) {
			r := newSessionRouter(t, tt.env)
			rr := httptest.NewRecorder()
			r.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/test/put", nil))
			cookies := rr.Result().Cookies()
			if len(cookies) != 1 {
				t.Fatalf("cookies = %v, want one session cookie", cookies)
			}
			c := cookies[0]
			t.Cleanup(func() {
				_, _ = psqltest.NewDB(t).Exec(`DELETE FROM sessions WHERE token = $1`, c.Value)
			})
			if c.SameSite != http.SameSiteLaxMode {
				t.Errorf("SameSite = %v, want Lax", c.SameSite)
			}
			if c.Secure != tt.secure {
				t.Errorf("Secure = %v, want %v", c.Secure, tt.secure)
			}
		})
	}
}
