package server

import (
	"net/url"
	"strings"
	"testing"

	"github.com/grodier/recipe-box/internal/psql/psqltest"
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
