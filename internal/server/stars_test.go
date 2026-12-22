package server

import (
	"context"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"

	"github.com/grodier/recipe-box/internal/cook"
	"github.com/grodier/recipe-box/internal/psql/psqltest"
	"github.com/grodier/recipe-box/internal/tid"
)

func georgeAndAlex(t *testing.T) (george, alex *browser, key string) {
	t.Helper()
	george, georgeID := signedUpWithID(t, "George")
	alex, alexID := signedUpWithID(t, "Alex")
	_, key = psqltest.NewSharedSpace(t, psqltest.NewDB(t), "Rodier kitchen", georgeID, alexID)
	return george, alex, key
}

func (b *browser) logCook(t *testing.T, from string, fields url.Values) (path string) {
	t.Helper()
	values := with(b.openLogCook(t, from).filled(t), fields)
	b.post("/cooks/new", values).wantAt(t, from)
	before, _, _ := strings.Cut(from, "/recipes/")
	return before + "/cooks/" + values.Get("tid")
}

func starsButton(t *testing.T, p page) string {
	t.Helper()
	a := find(find(p.doc(t), tag("main")), linkTo(p.path+"/stars"))
	if a == nil {
		t.Fatalf("%s has no link to its stars page:\n%s", p.path, p.body)
	}
	return screenReaderText(a)
}

func reactions(t *testing.T, p page) []string {
	t.Helper()
	var rows []string
	for _, li := range findAll(find(p.doc(t), tag("main")), tag("li")) {
		rows = append(rows, screenReaderText(li))
	}
	return rows
}

func TestACookShowsEachMembersStars(t *testing.T) {
	george, alex, key := georgeAndAlex(t)
	dal := george.postRecipe(t, key, "Dal", "")
	path := george.logCook(t, dal, url.Values{"stars": {"5"}, "note": {" Best version yet. "}})

	p := alex.get(path)
	if got, want := reactions(t, p), []string{"George 5 stars Best version yet."}; !slices.Equal(got, want) {
		t.Errorf("before Alex adds stars the cook shows %q, want %q", got, want)
	}
	if text := starsButton(t, p); text != "Add your stars" {
		t.Errorf("Alex's button says %q, want Add your stars", text)
	}

	form := alex.get(path + "/stars")
	form.wantBars(t, "Recipes", "true", "")
	if link := logCookLink(t, form); link != "" {
		t.Errorf("the stars page has a second blue button, to %s, beside Save", link)
	}
	back, _ := backLink(t, form)
	if cancel := cancelLink(t, form); back != path || cancel != path {
		t.Errorf("the back link goes to %q and Cancel to %q, want the cook %q", back, cancel, path)
	}
	values := form.filled(t)
	if !slices.Equal(values["stars"], []string{""}) {
		t.Errorf("Alex's form starts on %q stars, want Not yet picked", values["stars"])
	}
	values = with(values, url.Values{"stars": {"1"}, "note": {"Too salty."}})
	for range 2 {
		saved := alex.post(path+"/stars", values)
		saved.wantAt(t, path)
		if got, want := reactions(t, saved), []string{"George 5 stars Best version yet.", "Alex (you) 1 star Too salty."}; !slices.Equal(got, want) {
			t.Errorf("the cook shows %q, want both people's stars %q", got, want)
		}
		if text := starsButton(t, saved); text != "Change your stars" {
			t.Errorf("after saving, Alex's button says %q, want Change your stars", text)
		}
	}

	again := alex.get(path + "/stars").filled(t)
	if again.Get("stars") != "1" || again.Get("note") != "Too salty." {
		t.Errorf("Alex's form opens on %q stars and note %q, want what Alex saved", again.Get("stars"), again.Get("note"))
	}
	changed := alex.post(path+"/stars", with(again, url.Values{"stars": {"3"}, "note": {""}}))
	if got, want := reactions(t, changed), []string{"George 5 stars Best version yet.", "Alex (you) 3 stars"}; !slices.Equal(got, want) {
		t.Errorf("after Alex changes them the cook shows %q, want %q", got, want)
	}
}

func TestANoteNeedsNoStars(t *testing.T) {
	george, alex, key := georgeAndAlex(t)
	path := george.logCook(t, george.postRecipe(t, key, "Dal", ""), url.Values{"note": {"Resting till tomorrow."}})
	saved := alex.post(path+"/stars", with(alex.get(path+"/stars").filled(t), url.Values{"note": {"Smells great."}}))
	saved.wantAt(t, path)
	if got, want := reactions(t, saved), []string{"George No stars Resting till tomorrow.", "Alex (you) No stars Smells great."}; !slices.Equal(got, want) {
		t.Errorf("the cook shows %q, want both notes %q", got, want)
	}
	if again := alex.get(path + "/stars").filled(t); !slices.Equal(again["stars"], []string{""}) || again.Get("note") != "Smells great." {
		t.Errorf("Alex's form reopens on %q stars and note %q, want Not yet and the saved note", again["stars"], again.Get("note"))
	}

	for _, tt := range []struct{ button, stars, want string }{
		{"Add your stars", "4", "Alex (you) 4 stars Smells great."},
		{"Change your stars", "", "Alex (you) No stars Smells great."},
	} {
		if got := starsButton(t, alex.get(path)); got != tt.button {
			t.Errorf("Alex's button says %q, want %q", got, tt.button)
		}
		saved := alex.post(path+"/stars", with(alex.get(path+"/stars").filled(t), url.Values{"stars": {tt.stars}}))
		if got := reactions(t, saved); len(got) != 2 || got[1] != tt.want {
			t.Errorf("after picking %q stars the cook shows %q, want %q last", tt.stars, got, tt.want)
		}
	}
}

func TestChangingSomeoneElsesStarsIsRefused(t *testing.T) {
	george, alex, key := georgeAndAlex(t)
	path := george.logCook(t, george.postRecipe(t, key, "Dal", ""), url.Values{"stars": {"5"}})
	georges := george.get(path+"/stars").formValue(t, "tid")

	for _, alexHasStars := range []bool{false, true} {
		status, _ := alex.unfollowed(http.MethodPost, path+"/stars", url.Values{"tid": {georges}, "stars": {"1"}})
		if status != http.StatusForbidden {
			t.Errorf("Alex changing George's stars, with stars of their own %t, gets %d, want 403", alexHasStars, status)
		}
		alex.post(path+"/stars", with(alex.get(path+"/stars").filled(t), url.Values{"stars": {"2"}})).wantAt(t, path)
	}
	if got, want := reactions(t, george.get(path)), []string{"George (you) 5 stars", "Alex 2 stars"}; !slices.Equal(got, want) {
		t.Errorf("the cook shows %q, want George's stars unchanged: %q", got, want)
	}
}

func TestStarsAddedOnAnotherDeviceArentReplacedUnseen(t *testing.T) {
	b := signedUp(t, "George")
	path := b.logCook(t, b.postRecipe(t, "self", "Dal", ""), nil)
	phone, laptop := b.get(path+"/stars").filled(t), b.get(path+"/stars").filled(t)
	b.post(path+"/stars", with(phone, url.Values{"stars": {"5"}, "note": {"Best yet."}})).wantAt(t, path)

	p := b.post(path+"/stars", with(laptop, url.Values{"stars": {"2"}, "note": {"Too salty."}}))
	if p.status != http.StatusConflict {
		t.Fatalf("landed on %s with %d, want the form again with 409", p.path, p.status)
	}
	p.wantText(t, "You already have stars or a note on this cook. Save again to replace them.")
	saved := b.post(path+"/stars", p.filled(t))
	if got, want := reactions(t, saved), []string{"George (you) 2 stars Too salty."}; !slices.Equal(got, want) {
		t.Errorf("after saving again the cook shows %q, want %q", got, want)
	}
}

type otherTapSavedFirst struct{ CookStore }

func (s otherTapSavedFirst) SaveReaction(ctx context.Context, r cook.Reaction) error {
	if err := s.CookStore.SaveReaction(ctx, r); err != nil {
		return err
	}
	return cook.ErrAlreadyReacted
}

func TestADoubleTapOnSaveGoesBackToTheCook(t *testing.T) {
	email := newEmail(t)
	b := newBrowserWith(t, Config{Env: "development", SignupEmails: email},
		browserOptions{cooks: func(s CookStore) CookStore { return otherTapSavedFirst{s} }})
	b.post("/signup", url.Values{"name": {"George"}, "email": {email}, "password": {pw}})
	path := b.logCook(t, b.postRecipe(t, "self", "Dal", ""), nil)

	saved := b.post(path+"/stars", with(b.get(path+"/stars").filled(t), url.Values{"stars": {"4"}}))
	saved.wantAt(t, path)
	if got, want := reactions(t, saved), []string{"George (you) 4 stars"}; !slices.Equal(got, want) {
		t.Errorf("the cook shows %q, want %q", got, want)
	}
}

func TestStarsFieldErrors(t *testing.T) {
	b := signedUp(t, "George")
	path := b.logCook(t, b.postRecipe(t, "self", "Dal", ""), nil)
	for _, tt := range []struct {
		name, field string
		sent        url.Values
		want        string
	}{
		{"no stars or note", "stars", url.Values{"note": {" "}}, "Pick your stars or write a note."},
		{"no stars, as zero", "stars", url.Values{"stars": {"0"}, "note": {"Too salty."}}, "Pick 1 to 5 stars."},
		{"six stars", "stars", url.Values{"stars": {"6"}, "note": {"Too salty."}}, "Pick 1 to 5 stars."},
		{"a long note", "note", url.Values{"stars": {"4"}, "note": {strings.Repeat("a", 2001)}}, "Make your note 2,000 characters or fewer."},
	} {
		p := b.post(path+"/stars", with(b.get(path+"/stars").filled(t), tt.sent))
		if p.status != http.StatusUnprocessableEntity {
			t.Fatalf("%s: landed on %s with %d, want the form again with 422", tt.name, p.path, p.status)
		}
		if got := p.fieldError(t, tt.field); got != tt.want {
			t.Errorf("%s: %s error = %q, want %q", tt.name, tt.field, got, tt.want)
		}
		if got := p.filled(t).Get("note"); got != strings.TrimSpace(tt.sent.Get("note")) {
			t.Errorf("%s: the note came back as %q, want it kept", tt.name, got)
		}
	}
	if got := reactions(t, b.get(path)); got != nil {
		t.Errorf("forms with errors saved stars: %q", got)
	}
}

func TestOnlyTheSpacesMembersCanAddStars(t *testing.T) {
	george, _, key := georgeAndAlex(t)
	path := george.logCook(t, george.postRecipe(t, key, "Dal", ""), nil)
	outsider := signedUp(t, "Sam")
	for _, method := range []string{http.MethodGet, http.MethodPost} {
		values := url.Values{"tid": {string(tid.New())}, "stars": {"1"}}
		if status, _ := outsider.unfollowed(method, path+"/stars", values); status != http.StatusNotFound {
			t.Errorf("%s by someone outside the space gets %d, want 404", method, status)
		}
		missing := "/spaces/" + key + "/cooks/" + string(tid.New()) + "/stars"
		if status, _ := george.unfollowed(method, missing, values); status != http.StatusNotFound {
			t.Errorf("%s for a cook that doesn't exist gets %d, want 404", method, status)
		}
	}
	if status, _ := george.unfollowed(http.MethodPost, path+"/stars", url.Values{"tid": {"x"}, "stars": {"1"}}); status != http.StatusBadRequest {
		t.Errorf("a form with no TID gets %d, want 400", status)
	}
}
