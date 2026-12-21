package server

import (
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"

	"github.com/grodier/recipe-box/internal/psql/psqltest"
	"github.com/grodier/recipe-box/internal/tid"

	xhtml "golang.org/x/net/html"
)

func yourSpaces(t *testing.T, b *browser) []string {
	t.Helper()
	p := b.get("/settings")
	label := find(p.doc(t), func(n *xhtml.Node) bool { return n.Data == "h2" && strings.TrimSpace(textOf(n)) == "Your spaces" })
	if label == nil {
		t.Fatalf("Settings has no Your spaces heading:\n%s", p.body)
	}
	list := label.NextSibling
	for list != nil && list.Type != xhtml.ElementNode {
		list = list.NextSibling
	}
	if list == nil || list.Data != "ul" {
		t.Fatalf("Your spaces isn't followed by a list:\n%s", p.body)
	}
	var rows []string
	for _, a := range findAll(list, tag("a")) {
		rows = append(rows, screenReaderText(a)+" "+attr(a, "href"))
	}
	return rows
}

// Why: a shared space has no owner, so deleting its members' accounts
// leaves it behind.
func deleteSpaceAfter(t *testing.T, key string) {
	t.Helper()
	t.Cleanup(func() {
		if _, err := psqltest.NewDB(t).Exec(`DELETE FROM spaces WHERE tid = $1`, key); err != nil {
			t.Errorf("delete shared space: %v", err)
		}
	})
}

func (b *browser) newSharedSpace(t *testing.T, name string) string {
	t.Helper()
	form := b.get("/spaces/new")
	form.wantAt(t, "/spaces/new")
	id := form.formValue(t, "tid")
	deleteSpaceAfter(t, id)
	b.post("/spaces/new", url.Values{"tid": {id}, "name": {name}}).wantAt(t, "/spaces/"+id)
	return id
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

func TestCreatingYourFirstSharedSpaceMakesItYourDefault(t *testing.T) {
	b := signedUp(t, "George")
	kitchen := b.newSharedSpace(t, "  Rodier kitchen ")

	p := b.get("/spaces/" + kitchen)
	if h1 := find(p.doc(t), tag("h1")); h1 == nil || strings.TrimSpace(textOf(h1)) != "Rodier kitchen" {
		t.Errorf("the new space's page isn't headed Rodier kitchen:\n%s", p.body)
	}
	if got := members(t, p); !slices.Equal(got, []string{"George (you)"}) {
		t.Errorf("the new space's members are %q, want only George", got)
	}
	if add := find(b.get("/recipes").doc(t), linkTo("/spaces/"+kitchen+"/recipes/new")); add == nil {
		t.Errorf("Recipes' Add recipe doesn't start on Rodier kitchen, the first shared space George made")
	}

	club := b.newSharedSpace(t, "Recipe club")
	want := []string{
		"Personal /spaces/self",
		"Recipe club /spaces/" + club,
		"Rodier kitchen, your default space /spaces/" + kitchen,
		"New shared space /spaces/new",
	}
	if got := yourSpaces(t, b); !slices.Equal(got, want) {
		t.Errorf("after a second shared space, Your spaces:\n%q\nwant the first still the default:\n%q", got, want)
	}
}

func TestMakeDefault(t *testing.T) {
	b := signedUp(t, "George")
	kitchen := b.newSharedSpace(t, "Rodier kitchen")

	self := b.get("/spaces/self")
	self.wantAt(t, "/spaces/self")
	form := makeDefaultForm(t, self)
	if form == nil {
		t.Fatalf("Personal's page has no Make default button while Rodier kitchen is the default:\n%s", self.body)
	}
	self = b.post(attr(form, "action"), nil)
	self.wantAt(t, "/spaces/self")
	if makeDefaultForm(t, self) != nil {
		t.Errorf("Personal's page still offers Make default after it was made the default:\n%s", self.body)
	}
	self.wantText(t, "Your default space")
	if add := find(b.get("/recipes").doc(t), linkTo("/spaces/self/recipes/new")); add == nil {
		t.Errorf("Recipes' Add recipe doesn't start on Personal after Make default")
	}

	back := b.get("/spaces/" + kitchen)
	if form := makeDefaultForm(t, back); form == nil {
		t.Fatalf("Rodier kitchen's page has no Make default button:\n%s", back.body)
	} else {
		b.post(attr(form, "action"), nil).wantAt(t, "/spaces/"+kitchen)
	}
	want := []string{
		"Personal /spaces/self",
		"Rodier kitchen, your default space /spaces/" + kitchen,
		"New shared space /spaces/new",
	}
	if got := yourSpaces(t, b); !slices.Equal(got, want) {
		t.Errorf("Your spaces:\n%q\nwant\n%q", got, want)
	}
}

func makeDefaultForm(t *testing.T, p page) *xhtml.Node {
	t.Helper()
	return find(p.doc(t), func(n *xhtml.Node) bool {
		return n.Data == "form" && attr(n, "method") == "post" && strings.TrimSpace(textOf(n)) == "Make default"
	})
}

func members(t *testing.T, p page) []string {
	t.Helper()
	label := find(p.doc(t), func(n *xhtml.Node) bool { return n.Data == "h2" && strings.TrimSpace(textOf(n)) == "Members" })
	if label == nil {
		return nil
	}
	list := label.NextSibling
	for list != nil && list.Type != xhtml.ElementNode {
		list = list.NextSibling
	}
	var names []string
	for _, li := range findAll(list, tag("li")) {
		names = append(names, screenReaderText(li))
	}
	return names
}

func TestASpacesPage(t *testing.T) {
	b, ada := signedUpWithID(t, "Ada")
	_, alex := signedUpWithID(t, "Alex")
	_, club := psqltest.NewSharedSpace(t, psqltest.NewDB(t), "recipe club", ada, alex)

	for _, path := range []string{"/spaces/self", "/spaces/" + club, "/spaces/new"} {
		p := b.get(path)
		p.wantAt(t, path)
		if path == "/spaces/new" {
			continue
		}
		p.wantBars(t, "", "", "true")
		main := find(p.doc(t), tag("main"))
		if back := find(main, tag("a")); back == nil || attr(back, "href") != "/settings" || screenReaderText(back) != "Settings" {
			t.Errorf("%s doesn't start with a back link to Settings:\n%s", path, p.body)
		}
	}

	shared := b.get("/spaces/" + club)
	shared.wantText(t, "<title>recipe club - Recipe box</title>")
	if got, want := members(t, shared), []string{"Ada (you)", "Alex"}; !slices.Equal(got, want) {
		t.Errorf("recipe club's members are %q, want %q in the order they joined", got, want)
	}
	if makeDefaultForm(t, shared) == nil {
		t.Errorf("recipe club's page has no Make default:\n%s", shared.body)
	}
}

func TestPersonalsPageShowsNoMembers(t *testing.T) {
	b := signedUp(t, "Ada")
	b.newSharedSpace(t, "Rodier kitchen")

	p := b.get("/spaces/self")
	p.wantText(t, "<title>Personal - Recipe box</title>")
	if h1 := find(p.doc(t), tag("h1")); h1 == nil || strings.TrimSpace(textOf(h1)) != "Personal" {
		t.Errorf("/spaces/self isn't headed Personal:\n%s", p.body)
	}
	if makeDefaultForm(t, p) == nil {
		t.Errorf("Personal's page has no Make default:\n%s", p.body)
	}
	if strings.Contains(p.body, "Members") || strings.Contains(p.body, "(you)") {
		t.Errorf("Personal's page lists members, but only its owner can be in it:\n%s", p.body)
	}
}

func TestSomeoneWhoIsNotAMemberGets404ForASpace(t *testing.T) {
	b := signedUp(t, "Ada")
	alexs, _ := signedUpWithID(t, "Alex")
	theirs := alexs.newSharedSpace(t, "Alex's kitchen")

	for _, path := range []string{"/spaces/" + theirs, "/spaces/Self", "/spaces/someone", "/spaces/" + string(tid.New())} {
		if status, _ := b.unfollowed(http.MethodGet, path, nil); status != http.StatusNotFound {
			t.Errorf("Ada opening %s gets %d, want 404", path, status)
		}
	}
	if status, _ := b.unfollowed(http.MethodPost, "/spaces/"+theirs+"/default", url.Values{}); status != http.StatusNotFound {
		t.Errorf("Ada making Alex's kitchen her default gets %d, want 404", status)
	}
	if add := find(b.get("/recipes").doc(t), linkTo("/spaces/self/recipes/new")); add == nil {
		t.Errorf("Ada's default changed after she was refused Alex's kitchen")
	}
}

func TestNewSharedSpaceIsATask(t *testing.T) {
	b := signedUp(t, "Ada")
	p := b.get("/spaces/new")
	p.wantAt(t, "/spaces/new")
	p.wantText(t, "<title>New shared space - Recipe box</title>")

	bar := topBar(t, p)
	first := find(bar, tag("a"))
	if first == nil || screenReaderText(first) != "Cancel" || attr(first, "href") != "/settings" {
		t.Errorf("the task bar doesn't start with Cancel back to Settings:\n%s", p.body)
	}
	if len(findAll(bar, tag("a"))) != 1 {
		t.Errorf("the task bar has links besides Cancel, like the logo or the avatar:\n%s", p.body)
	}
	if nav := find(p.doc(t), tag("nav")); nav != nil {
		t.Errorf("New shared space has a tab bar or links; a task has only Cancel:\n%s", p.body)
	}
	if h1 := find(p.doc(t), tag("h1")); h1 == nil || strings.TrimSpace(textOf(h1)) != "New shared space" {
		t.Errorf("the form isn't headed New shared space:\n%s", p.body)
	}
	if _, err := tid.Parse(p.formValue(t, "tid")); err != nil {
		t.Errorf("the form's tid %q isn't a TID", p.formValue(t, "tid"))
	}
}

func TestNewSharedSpaceFieldErrors(t *testing.T) {
	b := signedUp(t, "Ada")
	id := b.get("/spaces/new").formValue(t, "tid")
	deleteSpaceAfter(t, id)

	for name, tt := range map[string]struct{ name, want string }{
		"blank":    {"  ", "Give the space a name."},
		"too long": {strings.Repeat("é", 101), "Make the name 100 characters or fewer."},
	} {
		t.Run(name, func(t *testing.T) {
			p := b.post("/spaces/new", url.Values{"tid": {id}, "name": {tt.name}})
			if p.status != http.StatusUnprocessableEntity || p.path != "/spaces/new" {
				t.Fatalf("landed on %s with %d, want the form again with 422:\n%s", p.path, p.status, p.body)
			}
			if got := p.fieldError(t, "name"); got != tt.want {
				t.Errorf("the Name field's error is %q, want %q", got, tt.want)
			}
			if got := p.formValue(t, "tid"); got != id {
				t.Errorf("the form came back with tid %q, want %q kept so saving it again makes one space", got, id)
			}
			if first := find(topBar(t, p), tag("a")); first == nil || screenReaderText(first) != "Cancel" {
				t.Errorf("the form came back without its task bar:\n%s", p.body)
			}
		})
	}
	if status, _ := b.unfollowed(http.MethodGet, "/spaces/"+id, nil); status != http.StatusNotFound {
		t.Errorf("a form with errors made a space: its page answers %d", status)
	}
	if got := b.post("/spaces/new", url.Values{"tid": {id}, "name": {strings.Repeat("é", 100)}}); got.path != "/spaces/"+id {
		t.Errorf("a name of 100 characters landed on %s with %d, want the new space's page", got.path, got.status)
	}
}

func TestSavingTheSameSpaceFormTwiceMakesOneSpace(t *testing.T) {
	b := signedUp(t, "Ada")
	id := b.newSharedSpace(t, "Rodier kitchen")
	b.post("/spaces/new", url.Values{"tid": {id}, "name": {"Rodier kitchen again"}}).wantAt(t, "/spaces/"+id)

	var n int
	if err := psqltest.NewDB(t).QueryRow(`SELECT count(*) FROM spaces WHERE tid = $1`, id).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if h1 := find(b.get("/spaces/"+id).doc(t), tag("h1")); n != 1 || strings.TrimSpace(textOf(h1)) != "Rodier kitchen" {
		t.Errorf("saving the form twice made %d spaces, showing %q, want 1 named Rodier kitchen", n, textOf(h1))
	}
}

func TestSavingASpaceWithATIDSomeoneElseUsedAsksToSaveAgain(t *testing.T) {
	alexs := signedUp(t, "Alex")
	theirs := alexs.newSharedSpace(t, "Alex's kitchen")

	b := signedUp(t, "Ada")
	p := b.post("/spaces/new", url.Values{"tid": {theirs}, "name": {"Ada's kitchen"}})
	if p.status != http.StatusConflict || p.path != "/spaces/new" {
		t.Fatalf("landed on %s with %d, want the form again with 409:\n%s", p.path, p.status, p.body)
	}
	p.wantText(t, "That didn't save. Please save again.")
	if fresh := p.formValue(t, "tid"); fresh == theirs {
		t.Errorf("the form came back with the same tid, want a fresh one")
	}
	if p.formValue(t, "name") != "Ada's kitchen" {
		t.Errorf("the form lost the name typed:\n%s", p.body)
	}
}

func TestNewSharedSpaceRefusesAFormWithoutATID(t *testing.T) {
	b := signedUp(t, "Ada")
	for _, id := range []string{"", "not-a-tid"} {
		if status, _ := b.unfollowed(http.MethodPost, "/spaces/new", url.Values{"tid": {id}, "name": {"Home"}}); status != http.StatusBadRequest {
			t.Errorf("a form with tid %q answers %d, want 400", id, status)
		}
	}
}

func TestSpacePagesNeedYouLoggedIn(t *testing.T) {
	out := newBrowser(t, "")
	for _, path := range []string{"/spaces/new", "/spaces/self"} {
		out.get(path).wantAt(t, "/login")
	}
}
