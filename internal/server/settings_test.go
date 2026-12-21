package server

import (
	"net/url"
	"slices"
	"strings"
	"testing"

	"github.com/grodier/recipe-box/internal/psql/psqltest"

	xhtml "golang.org/x/net/html"
)

func TestTopBarAndSettings(t *testing.T) {
	email := newEmail(t)
	b := newBrowser(t, email)
	p := b.post("/signup", url.Values{"name": {"ada Lovelace"}, "email": {email}, "password": {pw}})
	p.wantAt(t, "/recipes")

	bar := topBar(t, p)
	if brand := find(bar, linkTo("/recipes")); brand == nil || screenReaderText(brand) != "Recipe box" {
		t.Errorf("top bar has no Recipe box link to Recipes:\n%s", p.body)
	}
	if strings.Contains(textOf(bar), "Personal") {
		t.Errorf("top bar names the space; it shows only the app's name and you:\n%s", p.body)
	}
	link := find(bar, linkTo("/settings"))
	if link == nil {
		t.Fatalf("top bar has no link to /settings:\n%s", p.body)
	}
	if avatar := find(link, func(n *xhtml.Node) bool { return attr(n, "aria-hidden") == "true" }); avatar == nil || strings.TrimSpace(textOf(avatar)) != "A" {
		t.Errorf("settings link has no avatar showing A:\n%s", p.body)
	}
	p.wantAccount(t, "ada Lovelace")
	if attr(link, "aria-current") != "" {
		t.Errorf("settings link is marked current on the space page")
	}

	settings := b.get(attr(link, "href"))
	settings.wantAt(t, "/settings")
	settings.wantText(t, "<title>Settings - Recipe box</title>")
	if link := find(topBar(t, settings), linkTo("/settings")); link == nil || attr(link, "aria-current") != "page" {
		t.Errorf("settings link isn't marked as the current page on Settings:\n%s", settings.body)
	}
	if name, _ := settings.element(t, "account-plate-name"); strings.TrimSpace(name) != "ada Lovelace" {
		t.Errorf("Settings shows the name %q, want ada Lovelace", strings.TrimSpace(name))
	}
	form := find(settings.doc(t), func(n *xhtml.Node) bool {
		return n.Data == "form" && strings.TrimSpace(textOf(n)) == "Log out"
	})
	if form == nil || attr(form, "method") != "post" {
		t.Fatalf("Settings has no post form saying Log out:\n%s", settings.body)
	}
	b.post(attr(form, "action"), nil).wantAt(t, "/login")
	b.get("/settings").wantAt(t, "/login")
	b.get("/spaces/self/recipes/new").wantAt(t, "/login")
}

func yourSpaces(t *testing.T, b *browser) []string {
	t.Helper()
	p := b.get("/settings")
	list := listAfter(t, p, "Your spaces")
	if list == nil {
		t.Fatalf("Settings has no Your spaces list:\n%s", p.body)
	}
	var rows []string
	for _, a := range findAll(list, tag("a")) {
		rows = append(rows, screenReaderText(a)+" "+attr(a, "href"))
	}
	return rows
}

func TestYourSpacesOnSettings(t *testing.T) {
	b, ada := signedUpWithID(t, "Ada")
	want := []string{"Personal, your default space /spaces/self", "New shared space /spaces/new"}
	if got := yourSpaces(t, b); !slices.Equal(got, want) {
		t.Errorf("Your spaces for a new account:\n%q\nwant\n%q", got, want)
	}

	_, alex := signedUpWithID(t, "Alex")
	_, club := psqltest.NewSharedSpace(t, psqltest.NewDB(t), "recipe club", ada, alex)
	psqltest.NewSharedSpace(t, psqltest.NewDB(t), "Alex's own", alex)
	want = []string{
		"Personal, your default space /spaces/self",
		"recipe club /spaces/" + club,
		"New shared space /spaces/new",
	}
	if got := yourSpaces(t, b); !slices.Equal(got, want) {
		t.Errorf("Your spaces:\n%q\nwant Personal, then each shared space Ada is in, then New shared space:\n%q", got, want)
	}
}
