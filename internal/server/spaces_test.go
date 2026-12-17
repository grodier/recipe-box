package server

import (
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/grodier/recipe-box/internal/psql/psqltest"
	xhtml "golang.org/x/net/html"
)

func TestSignUpCreatesPersonalSpace(t *testing.T) {
	email := newEmail(t)
	b := newBrowser(t, email)

	p := b.post("/signup", url.Values{"name": {"Ada Lovelace"}, "email": {email}, "password": {pw}})
	p.wantAt(t, "/spaces/self/recipes")
	if space := find(topBar(t, p), linkTo("/")); space == nil || strings.TrimSpace(textOf(space)) != "Personal" {
		t.Errorf("top bar doesn't name the space Personal:\n%s", p.body)
	}
	if strings.Contains(p.body, "Members") {
		t.Errorf("Personal lists members, but only its owner can be in it:\n%s", p.body)
	}

	var spaces, members int
	err := psqltest.NewDB(t).QueryRow(`
		SELECT count(DISTINCT s.id), count(m.account_id)
		FROM sign_in_methods i
		JOIN spaces s ON s.owner_id = i.account_id AND s.kind = 'personal'
		LEFT JOIN space_members m ON m.space_id = s.id
		WHERE i.kind = 'email' AND i.subject = $1`, email).Scan(&spaces, &members)
	if err != nil {
		t.Fatal(err)
	}
	if spaces != 1 || members != 1 {
		t.Errorf("sign-up made %d personal spaces with %d members, want 1 with 1", spaces, members)
	}

	b.post("/logout", nil).wantAt(t, "/login")
	b.get("/spaces/self/recipes").wantAt(t, "/login")
}

func TestEveryWayInLandsOnRecipesInOneRedirect(t *testing.T) {
	email := newEmail(t)
	b := newBrowser(t, email)
	landsInOneRedirect := func(name, method, path string, form url.Values) {
		t.Helper()
		status, to := b.step(method, path, form)
		if status != http.StatusSeeOther || to != "/spaces/self/recipes" {
			t.Errorf("%s answers %d to %q, want 303 to /spaces/self/recipes", name, status, to)
			return
		}
		if status, again := b.step(http.MethodGet, to, nil); status != http.StatusOK {
			t.Errorf("after %s, %s answers %d to %q, want 200", name, to, status, again)
		}
	}

	landsInOneRedirect("sign up", http.MethodPost, "/signup", url.Values{"name": {"Ada"}, "email": {email}, "password": {pw}})
	landsInOneRedirect("/", http.MethodGet, "/", nil)
	landsInOneRedirect("/spaces/self", http.MethodGet, "/spaces/self", nil)
	landsInOneRedirect("/login while logged in", http.MethodGet, "/login", nil)
	landsInOneRedirect("/signup while logged in", http.MethodGet, "/signup", nil)
	b.post("/logout", nil).wantAt(t, "/login")
	landsInOneRedirect("log in", http.MethodPost, "/login", url.Values{"email": {email}, "password": {pw}})
}

func TestRecipesPageWhileEmpty(t *testing.T) {
	email := newEmail(t)
	b := newBrowser(t, email)
	b.post("/signup", url.Values{"name": {"Ada"}, "email": {email}, "password": {pw}})

	p := b.get("/spaces/self/recipes")
	p.wantAt(t, "/spaces/self/recipes")
	p.wantText(t, "<title>Recipes - Recipe box</title>")
	if h1 := find(p.doc(t), func(n *xhtml.Node) bool { return n.Data == "h1" }); h1 == nil || strings.TrimSpace(textOf(h1)) != "Recipes" {
		t.Errorf("page heading isn't Recipes:\n%s", p.body)
	}
	p.wantText(t, "Only you can see this space.")
	p.wantText(t, "No recipes yet. Add the first one you want to remember.")
}

func TestOnlySelfIsASpaceKey(t *testing.T) {
	email := newEmail(t)
	b := newBrowser(t, email)
	b.post("/signup", url.Values{"name": {"Ada"}, "email": {email}, "password": {pw}})

	for _, path := range []string{"/spaces/someone/recipes", "/spaces/someone", "/spaces/Self/recipes"} {
		if status, _ := b.step(http.MethodGet, path, nil); status != http.StatusNotFound {
			t.Errorf("%s answers %d, want 404", path, status)
		}
	}
}
