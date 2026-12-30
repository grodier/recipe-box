package server

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/alexedwards/scs/v2"

	xhtml "golang.org/x/net/html"
)

// Why: it has no database, so its tests stay off pages that need an account.
func newTestServer(t *testing.T) http.Handler {
	t.Helper()
	cfg := Config{Port: 4000, Env: "development", Version: "abc123"}
	return New(cfg, slog.New(slog.NewTextHandler(io.Discard, nil)), scs.New(), Stores{}).Handler()
}

func get(t *testing.T, h http.Handler, path string) *httptest.ResponseRecorder {
	t.Helper()
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, path, nil))
	return rr
}

func TestPageAssets(t *testing.T) {
	h := newTestServer(t)

	rr := get(t, h, "/login")
	if rr.Code != http.StatusOK {
		t.Fatalf("GET /login = %d, want 200", rr.Code)
	}
	if ct := rr.Header().Get("Content-Type"); ct != "text/html; charset=utf-8" {
		t.Errorf("Content-Type = %q", ct)
	}
	page := rr.Body.String()
	if !strings.Contains(page, "<title>Log in - Recipe box</title>") {
		t.Errorf("page title isn't \"Log in - Recipe box\":\n%s", page)
	}

	links := map[string]*regexp.Regexp{
		"stylesheet": regexp.MustCompile(`<link rel="stylesheet" href="(/static/assets/[^"]+\.css)"`),
		"script":     regexp.MustCompile(`<script type="module" src="(/static/assets/[^"]+\.js)"`),
	}
	for kind, re := range links {
		m := re.FindStringSubmatch(page)
		if m == nil {
			t.Errorf("page links no %s:\n%s", kind, page)
			continue
		}
		if rr := get(t, h, m[1]); rr.Code != http.StatusOK || rr.Body.Len() == 0 {
			t.Errorf("GET %s = %d with %d bytes, want 200 with the file", m[1], rr.Code, rr.Body.Len())
		}
	}
}

func TestHealthcheck(t *testing.T) {
	rr := get(t, newTestServer(t), "/healthcheck")
	if rr.Code != http.StatusOK {
		t.Fatalf("GET /healthcheck = %d, want 200", rr.Code)
	}
	if ct := rr.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type = %q", ct)
	}
	var got struct {
		Status     string `json:"status"`
		SystemInfo struct {
			Environment string `json:"environment"`
			Version     string `json:"version"`
		} `json:"system_info"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &got); err != nil {
		t.Fatalf("body %q isn't JSON: %v", rr.Body.String(), err)
	}
	if got.Status != "available" || got.SystemInfo.Environment != "development" || got.SystemInfo.Version != "abc123" {
		t.Errorf("body = %s, want status available, environment development, version abc123", rr.Body.String())
	}
}

func TestStaticNotFound(t *testing.T) {
	h := newTestServer(t)
	for _, path := range []string{"/static/missing.js", "/static/.vite/manifest.json"} {
		if rr := get(t, h, path); rr.Code != http.StatusNotFound {
			t.Errorf("GET %s = %d, want 404", path, rr.Code)
		}
	}
}

func TestHead(t *testing.T) {
	h := newTestServer(t)
	for _, path := range []string{"/login", "/healthcheck"} {
		rr := httptest.NewRecorder()
		h.ServeHTTP(rr, httptest.NewRequest(http.MethodHead, path, nil))
		if rr.Code != http.StatusOK {
			t.Errorf("HEAD %s = %d, want 200", path, rr.Code)
		}
	}
}

func TestUnreadableForm(t *testing.T) {
	h := newTestServer(t)
	for name, tt := range map[string]struct {
		body string
		want int
	}{
		"too large":    {"email=" + strings.Repeat("a", maxFormBytes), http.StatusRequestEntityTooLarge},
		"bad encoding": {"email=%zz", http.StatusBadRequest},
	} {
		t.Run(name, func(t *testing.T) {
			for _, path := range []string{"/login", "/signup"} {
				req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(tt.body))
				req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
				rr := httptest.NewRecorder()
				h.ServeHTTP(rr, req)
				if rr.Code != tt.want {
					t.Errorf("POST %s = %d, want %d", path, rr.Code, tt.want)
				}
			}
		})
	}
}

func TestEveryPageNamesTabIconsThatOpen(t *testing.T) {
	h := newTestServer(t)
	doc, err := xhtml.Parse(get(t, h, "/login").Body)
	if err != nil {
		t.Fatal(err)
	}
	icons := findAll(doc, func(n *xhtml.Node) bool { return n.Data == "link" && attr(n, "rel") == "icon" })
	if len(icons) != 2 {
		t.Fatalf("Log in names %d tab icons, want an SVG and a PNG", len(icons))
	}
	for _, icon := range icons {
		rr := get(t, h, attr(icon, "href"))
		if got, want := rr.Header().Get("Content-Type"), attr(icon, "type"); rr.Code != http.StatusOK || got != want {
			t.Errorf("%s answers %d as %q, want 200 as %q", attr(icon, "href"), rr.Code, got, want)
		}
	}
}
