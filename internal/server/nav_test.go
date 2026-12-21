package server

import (
	"net/url"
	"strings"
	"testing"

	"github.com/grodier/recipe-box/internal/tid"

	xhtml "golang.org/x/net/html"
)

var tabs = []struct{ name, path string }{
	{"Recipes", "/spaces/self/recipes"},
	{"Calendar", "/calendar"},
	{"Discover", "/discover"},
}

// Why: the page carries the tabs twice, in the tab bar and in the top bar,
// and CSS shows one by width, so both must agree.
func (p page) wantTabs(t *testing.T, marked, current, avatar string) {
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
	b.post("/spaces/self/recipes/new", url.Values{"tid": {id}, "title": {"Dal"}}).wantAt(t, "/spaces/self/recipes/"+id)

	for _, tc := range []struct{ path, tab, current, avatar string }{
		{"/spaces/self/recipes", "Recipes", "page", ""},
		{"/calendar", "Calendar", "page", ""},
		{"/discover", "Discover", "page", ""},
		{"/settings", "", "", "page"},
		{"/spaces/self/recipes/new", "Recipes", "true", ""},
		{"/spaces/self/recipes/" + id, "Recipes", "true", ""},
	} {
		b.get(tc.path).wantTabs(t, tc.tab, tc.current, tc.avatar)
	}
}

func TestAriaCurrent(t *testing.T) {
	for _, tc := range []struct {
		page appPage
		link navLink
		want string
	}{
		{newPage(pageAt(navRecipes)), navRecipes, "page"},
		{newPage(pageUnder(navRecipes)), navRecipes, "true"},
		{newPage(pageAt(navRecipes)), navCalendar, ""},
		{newPage(pageUnder(navRecipes)), navSettings, ""},
		{newPage(pageAt(navSettings)), navSettings, "page"},
	} {
		if got := tc.page.AriaCurrent(tc.link); got != tc.want {
			t.Errorf("%+v.AriaCurrent(%q) = %q, want %q", tc.page.nav, tc.link, got, tc.want)
		}
	}
}

func newPage(at navPlace) appPage {
	return appPage{nav: at}
}

func TestComingSoon(t *testing.T) {
	soon := []struct{ name, path string }{{"Calendar", "/calendar"}, {"Discover", "/discover"}}
	b := signedUp(t, "Ada")
	for _, tab := range soon {
		p := b.get(tab.path)
		p.wantAt(t, tab.path)
		p.wantText(t, "<title>"+tab.name+" - Recipe box</title>")
		if h1 := find(p.doc(t), tag("h1")); h1 == nil || strings.TrimSpace(textOf(h1)) != tab.name {
			t.Errorf("%s has no h1 saying %s:\n%s", tab.path, tab.name, p.body)
		}
		p.wantText(t, "Coming soon")
		if back := find(find(p.doc(t), tag("main")), tag("a")); back != nil {
			t.Errorf("%s has a back link; pages the tabs link to have none:\n%s", tab.path, p.body)
		}
	}

	out := newBrowser(t, "")
	for _, tab := range soon {
		out.get(tab.path).wantAt(t, "/login")
	}
}
