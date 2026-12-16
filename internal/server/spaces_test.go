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

func TestTopBarAndSettings(t *testing.T) {
	email := newEmail(t)
	b := newBrowser(t, email)
	p := b.post("/signup", url.Values{"name": {"ada Lovelace"}, "email": {email}, "password": {pw}})
	p.wantAt(t, "/spaces/self")

	bar := topBar(t, p)
	if space := find(bar, hasID("topbar-space")); space == nil || strings.TrimSpace(textOf(space)) != "Personal" {
		t.Errorf("top bar doesn't name the space Personal:\n%s", p.body)
	}
	link := find(bar, func(n *xhtml.Node) bool { return n.Data == "a" && attr(n, "href") == "/settings" })
	if link == nil {
		t.Fatalf("top bar has no link to /settings:\n%s", p.body)
	}
	if avatar := find(link, func(*xhtml.Node) bool { return true }); avatar == nil || strings.TrimSpace(textOf(avatar)) != "A" {
		t.Errorf("settings link doesn't start with an avatar showing A:\n%s", p.body)
	}
	if got := strings.Join(strings.Fields(spoken(link)), " "); got != "ada Lovelace, Settings" {
		t.Errorf("screen readers call the settings link %q, want \"ada Lovelace, Settings\"", got)
	}
	if attr(link, "aria-current") != "" {
		t.Errorf("settings link is marked current on the space page")
	}

	settings := b.get(attr(link, "href"))
	settings.wantAt(t, "/settings")
	settings.wantText(t, "<title>Settings - Recipe box</title>")
	if link := find(topBar(t, settings), func(n *xhtml.Node) bool { return attr(n, "href") == "/settings" }); link == nil || attr(link, "aria-current") != "page" {
		t.Errorf("settings link isn't marked as the current page on Settings:\n%s", settings.body)
	}
	if name, _ := settings.element(t, "settings-name"); strings.TrimSpace(name) != "ada Lovelace" {
		t.Errorf("Settings shows the name %q, want ada Lovelace", strings.TrimSpace(name))
	}
	doc, err := xhtml.Parse(strings.NewReader(settings.raw))
	if err != nil {
		t.Fatal(err)
	}
	if back := find(doc, hasID("back")); back == nil || strings.TrimSpace(textOf(back)) != "Personal" || attr(back, "href") != "/spaces/self" {
		t.Errorf("Settings has no back link saying Personal to /spaces/self:\n%s", settings.body)
	}
	form := find(doc, func(n *xhtml.Node) bool { return n.Data == "form" })
	if form == nil || attr(form, "method") != "post" || strings.TrimSpace(textOf(form)) != "Log out" {
		t.Fatalf("Settings has no post form saying Log out:\n%s", settings.body)
	}
	b.post(attr(form, "action"), nil).wantAt(t, "/login")
	b.get("/settings").wantAt(t, "/login")
	b.get("/spaces/self").wantAt(t, "/login")
}

func topBar(t *testing.T, p page) *xhtml.Node {
	t.Helper()
	doc, err := xhtml.Parse(strings.NewReader(p.raw))
	if err != nil {
		t.Fatal(err)
	}
	bar := find(doc, func(n *xhtml.Node) bool { return n.Data == "header" })
	if bar == nil {
		t.Fatalf("%s has no header:\n%s", p.path, p.body)
	}
	return bar
}

// Why: text under aria-hidden is still in the tree, but screen readers skip it.
func spoken(n *xhtml.Node) string {
	if attr(n, "aria-hidden") == "true" {
		return ""
	}
	if n.Type == xhtml.TextNode {
		return n.Data
	}
	var b strings.Builder
	for c := range n.ChildNodes() {
		b.WriteString(spoken(c))
	}
	return b.String()
}
