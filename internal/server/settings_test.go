package server

import (
	"net/url"
	"strings"
	"testing"

	xhtml "golang.org/x/net/html"
)

func TestTopBarAndSettings(t *testing.T) {
	email := newEmail(t)
	b := newBrowser(t, email)
	p := b.post("/signup", url.Values{"name": {"ada Lovelace"}, "email": {email}, "password": {pw}})
	p.wantAt(t, "/spaces/self/recipes")

	bar := topBar(t, p)
	if space := find(bar, linkTo("/")); space == nil || strings.TrimSpace(textOf(space)) != "Personal" {
		t.Errorf("top bar has no link to / naming the space Personal:\n%s", p.body)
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
	if space := find(topBar(t, settings), linkTo("/")); space == nil || strings.TrimSpace(textOf(space)) != "Personal" {
		t.Errorf("Settings' top bar doesn't name the space Personal:\n%s", settings.body)
	}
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
	b.get("/spaces/self").wantAt(t, "/login")
}
