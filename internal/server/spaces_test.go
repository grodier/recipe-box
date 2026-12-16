package server

import (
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
	p.wantAt(t, "/spaces/self")
	if name, _ := p.element(t, "space-name"); strings.TrimSpace(name) != "Personal" {
		t.Errorf("space name = %q, want Personal", name)
	}
	if note, _ := p.element(t, "space-note"); strings.TrimSpace(note) != "Only you can see this space." {
		t.Errorf("space note = %q, want it to say only you can see it", note)
	}
	if strings.Contains(p.body, "Members") {
		t.Errorf("Personal lists members, but only its owner can be in it:\n%s", p.body)
	}
	p.wantText(t, "<title>Personal - Recipe box</title>")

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

	b.get("/").wantAt(t, "/spaces/self")
	b.post("/logout", nil).wantAt(t, "/login")
	b.get("/spaces/self").wantAt(t, "/login")
	b.post("/login", url.Values{"email": {email}, "password": {pw}}).wantAt(t, "/spaces/self")
}

func TestTopBar(t *testing.T) {
	email := newEmail(t)
	b := newBrowser(t, email)
	p := b.post("/signup", url.Values{"name": {"ada Lovelace"}, "email": {email}, "password": {pw}})
	p.wantAt(t, "/spaces/self")

	doc, err := xhtml.Parse(strings.NewReader(p.raw))
	if err != nil {
		t.Fatal(err)
	}
	bar := find(doc, func(n *xhtml.Node) bool { return n.Data == "header" && attr(n, "class") == "topbar" })
	if bar == nil {
		t.Fatalf("no header.topbar:\n%s", p.body)
	}
	if space := find(bar, hasID("topbar-space")); space == nil || strings.TrimSpace(text(space)) != "Personal" {
		t.Errorf("top bar doesn't name the space Personal:\n%s", p.body)
	}

	// Why: a <details> menu opens without JavaScript.
	menu := find(bar, func(n *xhtml.Node) bool { return n.Data == "details" })
	if menu == nil {
		t.Fatalf("top bar has no <details> menu:\n%s", p.body)
	}
	summary := find(menu, func(n *xhtml.Node) bool { return n.Data == "summary" })
	if summary == nil {
		t.Fatalf("menu has no <summary>:\n%s", p.body)
	}
	if avatar := find(summary, func(n *xhtml.Node) bool { return strings.Contains(attr(n, "class"), "avatar") }); avatar == nil || strings.TrimSpace(text(avatar)) != "A" {
		t.Errorf("menu's summary has no avatar showing A:\n%s", p.body)
	}
	if name := find(menu, hasID("account-name")); name == nil || strings.TrimSpace(text(name)) != "ada Lovelace" {
		t.Errorf("menu doesn't show the account's name:\n%s", p.body)
	}
	form := find(menu, func(n *xhtml.Node) bool { return n.Data == "form" })
	if form == nil || attr(form, "method") != "post" {
		t.Fatalf("menu has no post form:\n%s", p.body)
	}
	if strings.TrimSpace(text(form)) != "Log out" {
		t.Errorf("menu's form says %q, want Log out", text(form))
	}

	b.post(attr(form, "action"), nil).wantAt(t, "/login")
	b.get("/spaces/self").wantAt(t, "/login")
}

func find(n *xhtml.Node, match func(*xhtml.Node) bool) *xhtml.Node {
	for d := range n.Descendants() {
		if d.Type == xhtml.ElementNode && match(d) {
			return d
		}
	}
	return nil
}

func hasID(id string) func(*xhtml.Node) bool {
	return func(n *xhtml.Node) bool { return attr(n, "id") == id }
}

func attr(n *xhtml.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val
		}
	}
	return ""
}

func text(n *xhtml.Node) string {
	var b strings.Builder
	for d := range n.Descendants() {
		if d.Type == xhtml.TextNode {
			b.WriteString(d.Data)
		}
	}
	return b.String()
}
