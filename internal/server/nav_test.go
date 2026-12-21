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
func (p page) wantTabs(t *testing.T, marked, current string) {
	t.Helper()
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

func TestTabsMarkWhereYouAre(t *testing.T) {
	b := signedUp(t, "Ada")

	b.get("/spaces/self/recipes").wantTabs(t, "Recipes", "page")
	b.get("/calendar").wantTabs(t, "Calendar", "page")
	b.get("/discover").wantTabs(t, "Discover", "page")
	b.get("/settings").wantTabs(t, "", "")
	b.get("/spaces/self/recipes/new").wantTabs(t, "Recipes", "true")

	id := string(tid.New())
	b.post("/spaces/self/recipes/new", url.Values{"tid": {id}, "title": {"Dal"}}).wantAt(t, "/spaces/self/recipes/"+id)
	b.get("/spaces/self/recipes/"+id).wantTabs(t, "Recipes", "true")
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
