package server

import (
	"net/url"
	"testing"
)

func TestDrawingsAreHiddenFromScreenReaders(t *testing.T) {
	loggedOut := newBrowser(t, "")
	ada := signedUp(t, "Ada")
	ada.addRecipe(t, "Dal", "")
	for name, p := range map[string]page{
		"Log in":      loggedOut.get("/login"),
		"Sign up":     loggedOut.get("/signup"),
		"Invite only": loggedOut.post("/signup", url.Values{"name": {"Ada"}, "email": {newEmail(t)}, "password": {pw}}),
		"Discover":    ada.get("/discover"),
		"Recipes":     ada.get("/recipes"),
	} {
		p.wantText(t, "<title>"+name+" - Recipe box</title>")
		drawings := findAll(find(p.doc(t), tag("main")), tag("svg"))
		if len(drawings) != 1 || attr(drawings[0], "aria-hidden") != "true" {
			t.Errorf("%s should have one drawing, hidden from screen readers:\n%s", name, p.raw)
		}
	}
}
