package server

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/alexedwards/scs/v2"
	"github.com/grodier/recipe-box/internal/recipe"
	"github.com/grodier/recipe-box/internal/tid"
)

func TestAMissingPageKeepsTheBarsWhenYouAreLoggedIn(t *testing.T) {
	b := signedUp(t, "Ada")
	id := string(tid.New())
	for _, path := range []string{
		"/no-such-page",
		"/spaces/self/no-such-page",
		"/spaces/self/default",
		"/logout",
		"/spaces/someone",
		"/spaces/self/recipes/" + id,
		"/spaces/self/recipes/nonsense",
		"/spaces/self/cooks/" + id,
		"/spaces/self/cooks/" + id + "/edit",
		"/recipes?space=someone",
		"/calendar?space=someone",
	} {
		p := b.get(path)
		if p.status != http.StatusNotFound || p.cacheControl != "no-store" {
			t.Errorf("%s answers %d with Cache-Control %q, want 404 with no-store", path, p.status, p.cacheControl)
		}
		p.wantBars(t, "", "", "")
		want := "Page not found The link may be wrong, or the page may have been deleted. Go to Recipes"
		if got := p.mainText(t); got != want {
			t.Errorf("%s says %q, want %q", path, got, want)
		}
		if got := logCookLink(t, p); got != "/cooks/new?from=%2frecipes" {
			t.Errorf("%s: Log a cook goes to %q, want it to come back to Recipes", path, got)
		}
	}
}

func TestAMissingPageOffersLogInWhenYouAreLoggedOut(t *testing.T) {
	p := newBrowser(t, "").get("/no-such-page")
	want := "Page not found The link may be wrong, or the page may have been deleted. Log in"
	if got := p.mainText(t); p.status != http.StatusNotFound || got != want {
		t.Errorf("a missing page answers %d and says %q, want 404 and %q", p.status, got, want)
	}
	if find(p.doc(t), linkTo("/login")) == nil || find(p.doc(t), linkTo("/recipes")) != nil {
		t.Errorf("a missing page should link only to Log in:\n%s", p.body)
	}
}

func TestAMissingPageLeavesCookSavedForTheNextPage(t *testing.T) {
	b := signedUp(t, "Ada")
	values := b.openLogCook(t, "/recipes").filled(t)
	values.Set("title", "Dal")
	b.unfollowed(http.MethodPost, "/cooks/new", values)
	b.get("/apple-touch-icon.png")
	if savedCookLink(t, b.get("/recipes")) == "" {
		t.Error("asking for a missing icon used up the Cook saved message")
	}
}

type brokenRecipes struct{ RecipeStore }

func (brokenRecipes) List(context.Context, []string) ([]recipe.Recipe, error) {
	return nil, errors.New("the database is down")
}

func TestErrorsKeepTheBarsAndSayWhatHappened(t *testing.T) {
	george, alex, key := georgeAndAlex(t)
	cook := george.logCook(t, george.postRecipe(t, key, "Dal", ""), url.Values{"note": {"Best yet."}})
	note := george.get(cook+"/note").formValue(t, "tid")
	email := newEmail(t)
	broken := newBrowserWith(t, Config{Env: "development", SignupEmails: email},
		browserOptions{recipes: func(s RecipeStore) RecipeStore { return brokenRecipes{s} }})
	broken.post("/signup", url.Values{"name": {"Ada"}, "email": {email}, "password": {pw}})

	for _, tt := range []struct {
		page   page
		status int
		want   string
	}{
		{alex.get(cook + "/edit"), http.StatusForbidden, "That cook isn't yours You can only edit or delete a cook you logged."},
		{alex.post(cook+"/note", url.Values{"tid": {note}, "note": {"Awful."}}), http.StatusForbidden, "That note isn't yours You can only change your own note."},
		{alex.post("/recipes/new", url.Values{"tid": {"x"}}), http.StatusBadRequest, "That form couldn't be read Nothing was saved. Go back and try again."},
		{alex.post("/recipes/new", url.Values{"title": {strings.Repeat("a", maxFormBytes)}}), http.StatusRequestEntityTooLarge, "That form was too large Nothing was saved. Go back and try again with less text."},
		{broken.get("/recipes"), http.StatusInternalServerError, "Something went wrong The problem is in Recipe box, not something you did. Try again in a few minutes."},
	} {
		if tt.page.status != tt.status || tt.page.cacheControl != "no-store" {
			t.Errorf("%q answers %d with Cache-Control %q, want %d with no-store", tt.want, tt.page.status, tt.page.cacheControl, tt.status)
		}
		tt.page.wantBars(t, "", "", "")
		if got, want := tt.page.mainText(t), tt.want+" Go to Recipes"; got != want {
			t.Errorf("the page says %q, want %q", got, want)
		}
	}
}

func TestAFormFromAnotherSiteGetsAnErrorPage(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(""))
	req.Header.Set("Sec-Fetch-Site", "cross-site")
	rr := httptest.NewRecorder()
	newTestServer(t).ServeHTTP(rr, req)
	want := "That form was refused It was sent from another site, so nothing was saved. Go to Recipes"
	if got := (page{raw: rr.Body.String()}).mainText(t); rr.Code != http.StatusForbidden || got != want {
		t.Errorf("answers %d and says %q, want 403 and %q", rr.Code, got, want)
	}
}

type brokenSessions struct{ find, commit error }

func (s brokenSessions) Find(string) ([]byte, bool, error)      { return nil, false, s.find }
func (s brokenSessions) Commit(string, []byte, time.Time) error { return s.commit }
func (s brokenSessions) Delete(string) error                    { return nil }

func TestASessionThatFailsShowsOneErrorPage(t *testing.T) {
	down := errors.New("the database is down")
	for name, store := range map[string]brokenSessions{"loading it": {find: down}, "saving it": {commit: down}} {
		t.Run(name, func(t *testing.T) {
			sm := scs.New()
			sm.Store = store
			s := New(Config{Env: "development"}, slog.New(slog.NewTextHandler(io.Discard, nil)), sm, Stores{})
			srv := httptest.NewServer(sm.LoadAndSave(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				sm.Put(r.Context(), "visited", true)
				s.loginHandler(w, r)
			})))
			t.Cleanup(srv.Close)
			req, err := http.NewRequest(http.MethodGet, srv.URL, nil)
			if err != nil {
				t.Fatal(err)
			}
			req.AddCookie(&http.Cookie{Name: "session", Value: "x"})
			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()
			body, err := io.ReadAll(resp.Body)
			if err != nil {
				t.Fatal(err)
			}
			if resp.StatusCode != http.StatusInternalServerError || strings.Count(string(body), "<title>") != 1 || !strings.Contains(string(body), "Something went wrong") {
				t.Errorf("answers %d, want 500 with only the error page:\n%s", resp.StatusCode, body)
			}
		})
	}
}
