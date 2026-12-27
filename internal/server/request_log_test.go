package server

import (
	"bytes"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/alexedwards/scs/v2"
	"github.com/go-chi/chi/v5"
)

type requestLine struct {
	Msg, IP, Proto, Method, URI string
	Status, Size                int
	Duration                    *int64
}

func requestLines(t *testing.T, logs *bytes.Buffer) []requestLine {
	t.Helper()
	var lines []requestLine
	for dec := json.NewDecoder(logs); dec.More(); {
		var line requestLine
		if err := dec.Decode(&line); err != nil {
			t.Fatal(err)
		}
		if line.Msg == "request" {
			lines = append(lines, line)
		}
	}
	return lines
}

func newLoggedServer(sm *scs.SessionManager) (*chi.Mux, *bytes.Buffer) {
	logs := &bytes.Buffer{}
	s := New(Config{Env: "development", ProxyHops: 2}, slog.New(slog.NewJSONHandler(logs, nil)), sm, Stores{})
	return s.Handler().(*chi.Mux), logs
}

func TestEachRequestIsLoggedWithTheClientIP(t *testing.T) {
	broken := scs.New()
	broken.Store = brokenSessions{find: errors.New("the database is down")}
	crossSite := http.Header{"Sec-Fetch-Site": {"cross-site"}}
	loggedIn := http.Header{"Cookie": {"session=x"}}

	for name, tt := range map[string]struct {
		sessions    *scs.SessionManager
		method, uri string
		header      http.Header
		status      int
	}{
		"a page":                       {scs.New(), http.MethodGet, "/login?from=%2Frecipes", nil, http.StatusOK},
		"a HEAD":                       {scs.New(), http.MethodHead, "/login", nil, http.StatusOK},
		"the health check":             {scs.New(), http.MethodGet, "/healthcheck", nil, http.StatusOK},
		"a redirect":                   {scs.New(), http.MethodGet, "/recipes", nil, http.StatusSeeOther},
		"a missing page":               {scs.New(), http.MethodGet, "/no-such-page", nil, http.StatusNotFound},
		"a form from another site":     {scs.New(), http.MethodPost, "/login", crossSite, http.StatusForbidden},
		"a session that fails to load": {broken, http.MethodGet, "/login", loggedIn, http.StatusInternalServerError},
	} {
		t.Run(name, func(t *testing.T) {
			h, logs := newLoggedServer(tt.sessions)
			req := httptest.NewRequest(tt.method, tt.uri, nil)
			for k, v := range tt.header {
				req.Header[k] = v
			}
			req.Header.Set("X-Forwarded-For", "203.0.113.9, 198.51.100.7, 172.64.0.1")
			rr := httptest.NewRecorder()
			h.ServeHTTP(rr, req)

			lines := requestLines(t, logs)
			if len(lines) != 1 {
				t.Fatalf("%d request lines, want 1: %+v", len(lines), lines)
			}
			got := lines[0]
			if got.Duration == nil {
				t.Error("the line has no duration")
			}
			got.Duration = nil
			want := requestLine{Msg: "request", IP: "198.51.100.7", Proto: "HTTP/1.1", Method: tt.method, URI: tt.uri, Status: tt.status, Size: rr.Body.Len()}
			if got != want {
				t.Errorf("logged %+v, want %+v", got, want)
			}
			if rr.Code != tt.status {
				t.Errorf("answered %d, want %d", rr.Code, tt.status)
			}
		})
	}
}

func TestARateLimitedRequestIsLogged(t *testing.T) {
	h, logs := newLoggedServer(scs.New())
	for range 11 {
		req := httptest.NewRequest(http.MethodPost, "/signup", strings.NewReader("name=Ada&email=ada@example.com&password=correct+horse+battery"))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		h.ServeHTTP(httptest.NewRecorder(), req)
	}
	lines := requestLines(t, logs)
	if len(lines) != 11 || lines[9].Status != http.StatusForbidden || lines[10].Status != http.StatusTooManyRequests {
		t.Errorf("logged %+v, want ten 403s and then a 429", lines)
	}
}

func TestAHandlerThatWritesNothingIsLoggedAs200(t *testing.T) {
	h, logs := newLoggedServer(scs.New())
	h.Get("/test/nothing", func(http.ResponseWriter, *http.Request) {})
	get(t, h, "/test/nothing")
	if lines := requestLines(t, logs); len(lines) != 1 || lines[0].Status != http.StatusOK || lines[0].Size != 0 {
		t.Errorf("logged %+v, want one line with status 200 and size 0", lines)
	}
}

func TestAPanicIsLoggedWithNoStatus(t *testing.T) {
	h, logs := newLoggedServer(scs.New())
	h.Get("/test/panic", func(http.ResponseWriter, *http.Request) { panic("boom") })
	func() {
		defer func() {
			if recover() != "boom" {
				t.Error("the panic didn't reach net/http, which logs it and drops the connection")
			}
		}()
		get(t, h, "/test/panic")
	}()
	if lines := requestLines(t, logs); len(lines) != 1 || lines[0].Status != 0 {
		t.Errorf("logged %+v, want one line with status 0, since nothing was sent", lines)
	}
}
