package server

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/grodier/recipe-box/internal/cook"
	"github.com/grodier/recipe-box/internal/psql"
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

func notes(t *testing.T, p page) string {
	t.Helper()
	_, after, found := strings.Cut(p.mainText(t), " Notes ")
	if !found {
		t.Fatalf("%s has no Notes section:\n%s", p.path, p.body)
	}
	return after
}

func TestACookShowsEachMembersStarsAndNotes(t *testing.T) {
	george, alex, key := georgeAndAlex(t)
	path := george.logCook(t, george.postRecipe(t, key, "Dal", ""), url.Values{"stars": {"5"}, "note": {" Best version yet. "}})

	p := alex.get(path)
	if got, want := stars(t, p), "1 star 2 stars 3 stars 4 stars 5 stars Tap to rate George 5 stars"; got != want {
		t.Errorf("before Alex rates it the stars say %q, want %q", got, want)
	}
	if got, want := notes(t, p), "Add a note Best version yet. George"; got != want {
		t.Errorf("before Alex adds a note the notes say %q, want %q", got, want)
	}

	alex.tapStar(t, path, 1).wantAt(t, path)
	form := alex.get(path + "/note")
	form.wantBars(t, "Recipes", "true", "")
	if link := logCookLink(t, form); link != "" {
		t.Errorf("the note page has a second blue button, to %s, beside Save", link)
	}
	back, _ := backLink(t, form)
	if cancel := cancelLink(t, form); back != path || cancel != path {
		t.Errorf("the back link goes to %q and Cancel to %q, want the cook %q", back, cancel, path)
	}
	values := with(form.filled(t), url.Values{"note": {"Too salty."}})
	for range 2 {
		saved := alex.post(path+"/note", values)
		saved.wantAt(t, path)
		if got, want := stars(t, saved), "Clear your 1 star 2 stars 3 stars 4 stars 5 stars Yours George 5 stars"; got != want {
			t.Errorf("Alex sees the stars %q, want %q", got, want)
		}
		if got, want := notes(t, saved), "Too salty. Alex (you) Edit your note Best version yet. George"; got != want {
			t.Errorf("Alex sees the notes %q, want theirs first: %q", got, want)
		}
	}
	p = george.get(path)
	if got, want := stars(t, p), "1 star 2 stars 3 stars 4 stars Clear your 5 stars Yours Alex 1 star"; got != want {
		t.Errorf("George sees the stars %q, want %q", got, want)
	}
	if got, want := notes(t, p), "Best version yet. George (you) Edit your note Too salty. Alex"; got != want {
		t.Errorf("George sees the notes %q, want %q", got, want)
	}
}

func TestEditingAndRemovingYourNoteLeavesTheStars(t *testing.T) {
	george, alex, key := georgeAndAlex(t)
	path := george.logCook(t, george.postRecipe(t, key, "Dal", ""), url.Values{"stars": {"5"}, "note": {"Best yet."}})
	alex.tapStar(t, path, 4)
	for _, tt := range []struct{ was, note, want string }{
		{"", "Smells great.", "Smells great. Alex (you) Edit your note Best yet. George"},
		{"Smells great.", "Too salty.", "Too salty. Alex (you) Edit your note Best yet. George"},
		{"Too salty.", " ", "Add a note Best yet. George"},
	} {
		form := alex.get(path + "/note").filled(t)
		if got := form.Get("note"); got != tt.was {
			t.Errorf("the form opens on %q, want the saved note %q", got, tt.was)
		}
		saved := alex.post(path+"/note", with(form, url.Values{"note": {tt.note}}))
		if got := notes(t, saved); got != tt.want {
			t.Errorf("after saving %q the notes say %q, want %q", tt.note, got, tt.want)
		}
		if got, want := stars(t, saved), "1 star 2 stars 3 stars Clear your 4 stars 5 stars Yours George 5 stars"; got != want {
			t.Errorf("after saving %q the stars say %q, want %q", tt.note, got, want)
		}
	}
}

func TestChangingSomeoneElsesNoteIsRefused(t *testing.T) {
	george, alex, key := georgeAndAlex(t)
	path := george.logCook(t, george.postRecipe(t, key, "Dal", ""), url.Values{"note": {"Best yet."}})
	georges := george.get(path+"/note").formValue(t, "tid")

	for _, alexHasStars := range []bool{false, true} {
		status, _ := alex.unfollowed(http.MethodPost, path+"/note", url.Values{"tid": {georges}, "note": {"Awful."}})
		if status != http.StatusForbidden {
			t.Errorf("Alex changing George's note, with stars of their own %t, gets %d, want 403", alexHasStars, status)
		}
		alex.tapStar(t, path, 2)
	}
	alex.post(path+"/note", url.Values{"tid": {georges}, "note": {""}})
	if got, want := notes(t, george.get(path)), "Best yet. George (you) Edit your note"; got != want {
		t.Errorf("George's cook shows %q, want George's note unchanged: %q", got, want)
	}
}

func TestANoteAddedOnAnotherDeviceIsntReplacedUnseen(t *testing.T) {
	b := signedUp(t, "George")
	dal := b.postRecipe(t, "self", "Dal", "")
	for _, logged := range []url.Values{nil, {"stars": {"4"}}, {"note": {"Resting."}}} {
		path := b.logCook(t, dal, logged)
		phone, laptop := b.get(path+"/note").filled(t), b.get(path+"/note").filled(t)
		b.post(path+"/note", with(phone, url.Values{"note": {"Best yet.\r\nReally."}})).wantAt(t, path)

		for _, typed := range []string{"", "Too salty."} {
			p := b.post(path+"/note", with(laptop, url.Values{"note": {typed}}))
			if p.status != http.StatusConflict {
				t.Fatalf("logged with %v, saving %q landed on %s with %d, want the form again with 409", logged, typed, p.path, p.status)
			}
			p.wantText(t, "Your note has changed since you opened this page. Save again to replace it with this one.")
			if got, want := notes(t, b.get(path)), "Best yet. Really. George (you) Edit your note"; got != want {
				t.Errorf("logged with %v, saving %q left %q, want the note kept: %q", logged, typed, got, want)
			}
			if typed == "" {
				continue
			}
			saved := b.post(path+"/note", p.filled(t))
			if got, want := notes(t, saved), "Too salty. George (you) Edit your note"; got != want {
				t.Errorf("logged with %v, after saving again the cook shows %q, want %q", logged, got, want)
			}
		}
	}
}

func TestRatingWhileWritingANoteKeepsBoth(t *testing.T) {
	b := signedUp(t, "George")
	path := b.logCook(t, b.postRecipe(t, "self", "Dal", ""), nil)
	form := b.get(path + "/note").filled(t)
	b.tapStar(t, path, 4)
	saved := b.post(path+"/note", with(form, url.Values{"note": {"Too salty."}}))
	saved.wantAt(t, path)
	if got, want := stars(t, saved), "1 star 2 stars 3 stars Clear your 4 stars 5 stars Yours"; got != want {
		t.Errorf("the stars say %q, want %q", got, want)
	}
	if got, want := notes(t, saved), "Too salty. George (you) Edit your note"; got != want {
		t.Errorf("the notes say %q, want %q", got, want)
	}
}

func TestANoteSavedWithPlainLineBreaksCanBeEdited(t *testing.T) {
	b := signedUp(t, "George")
	path := b.logCook(t, b.postRecipe(t, "self", "Dal", ""), nil)
	b.post(path+"/note", with(b.get(path+"/note").filled(t), url.Values{"note": {"Used thighs.\nDoubled garlic."}}))
	form := b.get(path + "/note").filled(t)
	form.Set("opened_with", strings.ReplaceAll(form.Get("opened_with"), "\n", "\r\n"))
	saved := b.post(path+"/note", with(form, url.Values{"note": {"Used thighs."}}))
	saved.wantAt(t, path)
	if got, want := notes(t, saved), "Used thighs. George (you) Edit your note"; got != want {
		t.Errorf("the notes say %q, want %q", got, want)
	}
}

func TestLongListsOfNotesOpenAfterTheThird(t *testing.T) {
	for _, tt := range []struct {
		others int
		want   string
	}{
		{3, "Mine. George (you) Edit your note Note 1. Person 1 Note 2. Person 2 Note 3. Person 3"},
		{4, "Mine. George (you) Edit your note Note 1. Person 1 Note 2. Person 2 Show 2 more notes Show fewer notes Note 3. Person 3 Note 4. Person 4"},
	} {
		george, path := cookWithOthers(t, tt.others, func(n int) cook.Reaction { return cook.Reaction{Note: fmt.Sprintf("Note %d.", n)} })
		george.post(path+"/note", with(george.get(path+"/note").filled(t), url.Values{"note": {"Mine."}}))
		if got := notes(t, george.get(path)); got != tt.want {
			t.Errorf("with %d other notes the cook shows\n%q\nwant\n%q", tt.others, got, tt.want)
		}
	}
}

func cookWithOthers(t *testing.T, others int, reaction func(n int) cook.Reaction) (george *browser, path string) {
	t.Helper()
	george, georgeID := signedUpWithID(t, "George")
	members := []string{georgeID}
	for n := range others {
		_, id := signedUpWithID(t, fmt.Sprintf("Person %d", n+1))
		members = append(members, id)
	}
	db := psqltest.NewDB(t)
	spaceID, key := psqltest.NewSharedSpace(t, db, "Rodier kitchen", members...)
	path = george.logCook(t, george.postRecipe(t, key, "Dal", ""), nil)
	store := &psql.CookStore{DB: db}
	for n, id := range members[1:] {
		r := reaction(n + 1)
		r.SpaceID, r.TID, r.AuthorID, r.CookTID = spaceID, tid.New(), id, tid.TID(path[strings.LastIndex(path, "/")+1:])
		save := store.SaveStars
		if r.Note != "" {
			save = store.SaveNote
		}
		if err := save(context.Background(), r); err != nil {
			t.Fatal(err)
		}
	}
	return george, path
}

func TestALongNoteIsRefusedAndKept(t *testing.T) {
	b := signedUp(t, "George")
	path := b.logCook(t, b.postRecipe(t, "self", "Dal", ""), nil)
	long := strings.Repeat("a", 2001)
	p := b.post(path+"/note", with(b.get(path+"/note").filled(t), url.Values{"note": {long}}))
	if p.status != http.StatusUnprocessableEntity {
		t.Fatalf("landed on %s with %d, want the form again with 422", p.path, p.status)
	}
	if got, want := p.fieldError(t, "note"), "Make your note 2,000 characters or fewer. What you changed, how it turned out."; got != want {
		t.Errorf("note error = %q, want %q", got, want)
	}
	if got := p.filled(t).Get("note"); got != long {
		t.Errorf("the note came back as %q, want it kept", got)
	}
	if got := notes(t, b.get(path)); got != "Add a note" {
		t.Errorf("a note that is too long was saved: %q", got)
	}
}

func TestOnlyTheSpacesMembersCanAddStarsAndNotes(t *testing.T) {
	george, _, key := georgeAndAlex(t)
	path := george.logCook(t, george.postRecipe(t, key, "Dal", ""), nil)
	missing := "/spaces/" + key + "/cooks/" + string(tid.New())
	outsider := signedUp(t, "Sam")
	values := url.Values{"tid": {string(tid.New())}, "stars": {"1"}, "note": {"Too salty."}}
	for _, tt := range []struct{ method, page string }{
		{http.MethodGet, "/note"}, {http.MethodPost, "/note"}, {http.MethodPost, "/stars"},
	} {
		if status, _ := outsider.unfollowed(tt.method, path+tt.page, values); status != http.StatusNotFound {
			t.Errorf("%s %s by someone outside the space gets %d, want 404", tt.method, tt.page, status)
		}
		if status, _ := george.unfollowed(tt.method, missing+tt.page, values); status != http.StatusNotFound {
			t.Errorf("%s %s for a cook that doesn't exist gets %d, want 404", tt.method, tt.page, status)
		}
	}
	if status, _ := george.unfollowed(http.MethodPost, path+"/note", url.Values{"tid": {"x"}, "note": {"Too salty."}}); status != http.StatusBadRequest {
		t.Errorf("a form with no TID gets %d, want 400", status)
	}
}
