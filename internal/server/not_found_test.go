package server

import (
	"net/http"
	"testing"

	"github.com/grodier/recipe-box/internal/tid"
)

func TestAMissingPageKeepsTheBarsWhenYouAreLoggedIn(t *testing.T) {
	b := signedUp(t, "Ada")
	id := string(tid.New())
	for _, path := range []string{
		"/no-such-page",
		"/spaces/self/no-such-page",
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
