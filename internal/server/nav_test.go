package server

import (
	"net/url"
	"testing"

	"github.com/grodier/recipe-box/internal/tid"

	xhtml "golang.org/x/net/html"
)

var tabs = []struct{ name, path string }{
	{"Recipes", "/recipes"},
	{"Calendar", "/calendar"},
	{"Discover", "/discover"},
}

// Why: the page carries the tabs twice, in the tab bar and in the top bar,
// and CSS shows one by width, so both must agree.
func (p page) wantBars(t *testing.T, marked, current, avatar string) {
	t.Helper()
	if link := find(topBar(t, p), linkTo("/settings")); link == nil || attr(link, "aria-current") != avatar {
		t.Errorf("%s: the avatar link is missing or doesn't have aria-current=%q:\n%s", p.path, avatar, p.body)
	}
	navs := findAll(p.doc(t), func(n *xhtml.Node) bool { return n.Data == "nav" && attr(n, "aria-label") == "Main" })
	if len(navs) != 2 {
		t.Fatalf("%s has %d navs labelled Main, want 2 (the tab bar and the top bar's links):\n%s", p.path, len(navs), p.body)
	}
	for _, nav := range navs {
		links := findAll(nav, tag("a"))
		if len(links) != len(tabs) {
			t.Fatalf("%s: a Main nav has %d links, want %d:\n%s", p.path, len(links), len(tabs), p.body)
		}
		for i, tab := range tabs {
			if got := screenReaderText(links[i]); got != tab.name {
				t.Errorf("%s: tab %d says %q, want %q", p.path, i+1, got, tab.name)
			}
			if got := attr(links[i], "href"); got != tab.path {
				t.Errorf("%s: %s tab goes to %q, want %q", p.path, tab.name, got, tab.path)
			}
			want := ""
			if tab.name == marked {
				want = current
			}
			if got := attr(links[i], "aria-current"); got != want {
				t.Errorf("%s: %s tab has aria-current=%q, want %q", p.path, tab.name, got, want)
			}
		}
	}
}

func TestBarsMarkWhereYouAre(t *testing.T) {
	b := signedUp(t, "Ada")
	id := string(tid.New())
	b.post("/recipes/new", url.Values{"space": {"self"}, "tid": {id}, "title": {"Dal"}}).wantAt(t, "/spaces/self/recipes/"+id)

	for _, tc := range []struct{ path, tab, current, avatar string }{
		{"/recipes", "Recipes", "page", ""},
		{"/calendar", "Calendar", "page", ""},
		{"/discover", "Discover", "page", ""},
		{"/settings", "", "", "page"},
		{"/spaces/new", "", "", "true"},
		{"/recipes/new", "Recipes", "true", ""},
		{"/spaces/self/recipes/" + id, "Recipes", "true", ""},
		{"/cooks/new", "Recipes", "true", ""},
		{"/cooks/new?from=/calendar", "Calendar", "true", ""},
		{"/cooks/new?from=/settings", "", "", "true"},
	} {
		b.get(tc.path).wantBars(t, tc.tab, tc.current, tc.avatar)
	}
}

func TestDiscoverIsComingSoon(t *testing.T) {
	p := signedUp(t, "Ada").get("/discover")
	p.wantAt(t, "/discover")
	p.wantText(t, "<title>Discover - Recipe box</title>")
	if got, want := p.mainText(t), "Discover Coming soon"; got != want {
		t.Errorf("Discover says %q, want %q", got, want)
	}
	newBrowser(t, "").get("/discover").wantAt(t, "/login")
}
