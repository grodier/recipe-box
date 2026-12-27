package server

import (
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"

	"github.com/grodier/recipe-box/internal/tid"
)

func TestChangingACooksDateMovesItEverywhere(t *testing.T) {
	b := signedUpAt(t, "2026-12-23T12:00:00Z")
	dal := b.postRecipe(t, "self", "Dal", "")
	path := b.logCook(t, dal, url.Values{"date": {"2026-12-14"}, "stars": {"4"}, "note": {"Too salty."}})
	b.logCook(t, dal, url.Values{"date": {"2026-12-10"}})

	form := b.get(mainLink(t, b.get(path), "Edit cook"))
	form.wantAt(t, path+"/edit")
	form.wantBars(t, "Recipes", "true", "")
	if text := form.mainText(t); !strings.Contains(text, "Edit cook Dal Your note ") {
		t.Errorf("the edit page says %q, want the recipe's name, then your note", text)
	}
	if link := logCookLink(t, form); link != "" {
		t.Errorf("the edit page has a second main button, to %s, beside Save", link)
	}
	if got := form.formValue(t, "date"); got != "2026-12-14" {
		t.Errorf("the form opens on %q, want the cook's date", got)
	}
	back, _ := backLink(t, form)
	if cancel := cancelLink(t, form); back != path || cancel != path {
		t.Errorf("the back link goes to %q and Cancel to %q, want the cook %q", back, cancel, path)
	}

	saved := b.post(path+"/edit", with(form.filled(t), url.Values{"date": {"2026-12-20"}}))
	saved.wantAt(t, path)
	if got, want := screenReaderText(find(saved.doc(t), tag("h1"))), "Sunday 20 December"; got != want {
		t.Errorf("the cook's page says %q, want %q", got, want)
	}
	if got, want := notes(t, saved), "Too salty. George (you)"; got != want {
		t.Errorf("the notes say %q, want them kept: %q", got, want)
	}
	if text := b.get(dal).mainText(t); !strings.Contains(text, " cooked twice · last 20 December ") {
		t.Errorf("the recipe's page says %q, want it last cooked on the new date", text)
	}
}

func editLinks(t *testing.T, p page) []string {
	t.Helper()
	var links []string
	for _, a := range findAll(find(p.doc(t), tag("main")), tag("a")) {
		if text := screenReaderText(a); strings.HasPrefix(text, "Edit") {
			links = append(links, text+" "+attr(a, "href"))
		}
	}
	return links
}

func TestACookHasOneEditLinkForWhatYouCanChange(t *testing.T) {
	george, alex, key := georgeAndAlex(t)
	path := george.logCook(t, george.postRecipe(t, key, "Dal", ""), nil)
	alex.tapStar(t, path, 4)
	if got := editLinks(t, alex.get(path)); got != nil {
		t.Errorf("with nothing to edit, Alex sees %q", got)
	}
	for _, b := range []*browser{george, alex} {
		b.post(path+"/note", with(b.get(path+"/note").filled(t), url.Values{"note": {"Too salty."}})).wantAt(t, path)
	}
	if got, want := editLinks(t, george.get(path)), []string{"Edit cook " + path + "/edit"}; !slices.Equal(got, want) {
		t.Errorf("George, who logged it, sees %q, want %q", got, want)
	}
	if got, want := editLinks(t, alex.get(path)), []string{"Edit note " + path + "/note"}; !slices.Equal(got, want) {
		t.Errorf("Alex sees %q, want %q", got, want)
	}
}

func TestEditCookSavesYourNoteAndTheDateTogether(t *testing.T) {
	george, alex, key := georgeAndAlex(t)
	path := george.logCook(t, george.postRecipe(t, key, "Dal", ""), url.Values{"date": {"2025-12-14"}, "stars": {"4"}})
	alex.post(path+"/note", with(alex.get(path+"/note").filled(t), url.Values{"note": {"More rice."}}))
	for _, tt := range []struct{ was, note, date, want string }{
		{"", "Smells great.", "2025-12-14", "Smells great. George (you) More rice. Alex"},
		{"Smells great.", " Too salty. ", "2025-12-12", "Too salty. George (you) More rice. Alex"},
		{"Too salty.", "", "2025-12-10", "Add a note More rice. Alex"},
	} {
		form := george.get(path + "/edit").filled(t)
		if got := form.Get("note"); got != tt.was {
			t.Errorf("the form opens on the note %q, want %q", got, tt.was)
		}
		saved := george.post(path+"/edit", with(form, url.Values{"note": {tt.note}, "date": {tt.date}}))
		saved.wantAt(t, path)
		if got := notes(t, saved); got != tt.want {
			t.Errorf("after saving %q the notes say %q, want %q", tt.note, got, tt.want)
		}
		if got := george.get(path+"/edit").formValue(t, "date"); got != tt.date {
			t.Errorf("after saving %q the date is %s, want %s", tt.note, got, tt.date)
		}
		if got, want := stars(t, saved), "1 star 2 stars 3 stars Clear your 4 stars 5 stars Yours"; got != want {
			t.Errorf("after saving %q the stars say %q, want %q", tt.note, got, want)
		}
	}
}

func TestEditCookSavesANoteOnADayThatIsStillTomorrowWhereYouAre(t *testing.T) {
	b := signedUpAt(t, "2026-12-23T12:00:00Z")
	b.setTimeZone(t, "Pacific/Auckland")
	path := b.logCook(t, b.postRecipe(t, "self", "Dal", ""), url.Values{"date": {"2026-12-24"}})
	b.setTimeZone(t, "America/New_York")
	form := b.get(path + "/edit").filled(t)

	saved := b.post(path+"/edit", with(form, url.Values{"note": {"Too salty."}}))
	saved.wantAt(t, path)
	if got, want := notes(t, saved), "Too salty. George (you)"; got != want {
		t.Errorf("the notes say %q, want %q", got, want)
	}

	form = b.get(path + "/edit").filled(t)
	refused := b.post(path+"/edit", with(form, url.Values{"date": {"2026-12-25"}}))
	if refused.status != http.StatusUnprocessableEntity {
		t.Fatalf("moving it to the 25th answers %d at %s, want the form again with 422", refused.status, refused.path)
	}
	if got, want := refused.fieldError(t, "date"), "Pick today or an earlier day."; got != want {
		t.Errorf("moving it to the 25th says %q, want %q", got, want)
	}

	b.post(path+"/edit", with(form, url.Values{"date": {"2026-12-25"}, "opened_date": {"2026-12-25"}}))
	if got := b.get(path+"/edit").formValue(t, "date"); got != "2026-12-24" {
		t.Errorf("a form claiming it opened on the 25th moved the cook to %s, want it kept on the 24th", got)
	}
}

func TestEditCookDoesntReplaceANoteSavedOnAnotherDeviceUnseen(t *testing.T) {
	b := signedUp(t, "George")
	path := b.logCook(t, b.postRecipe(t, "self", "Dal", ""), url.Values{"date": {"2025-12-14"}, "note": {"Resting."}})
	laptop := b.get(path + "/edit").filled(t)
	b.post(path+"/note", with(b.get(path+"/note").filled(t), url.Values{"note": {"Best yet.\r\nReally."}})).wantAt(t, path)

	saved := b.post(path+"/edit", with(laptop, url.Values{"date": {"2025-12-12"}}))
	saved.wantAt(t, path)
	if got, want := notes(t, saved), "Best yet. Really. George (you)"; got != want {
		t.Errorf("changing only the date left the note %q, want the newer one: %q", got, want)
	}

	refused := b.post(path+"/edit", with(laptop, url.Values{"note": {"Too salty."}, "date": {"2025-12-10"}}))
	if refused.status != http.StatusConflict {
		t.Fatalf("replacing the newer note landed on %s with %d, want the form again with 409", refused.path, refused.status)
	}
	refused.wantText(t, "Your note has changed since you opened this page. Save again to replace it with this one.")
	again := b.get(path + "/edit").filled(t)
	if again.Get("date") != "2025-12-12" || again.Get("note") != "Best yet.\r\nReally." {
		t.Errorf("the refused form saved %q on %s, want nothing saved", again.Get("note"), again.Get("date"))
	}
	saved = b.post(path+"/edit", refused.filled(t))
	if got, want := notes(t, saved), "Too salty. George (you)"; got != want {
		t.Errorf("after saving again the notes say %q, want %q", got, want)
	}
	if got := b.get(path+"/edit").formValue(t, "date"); got != "2025-12-10" {
		t.Errorf("after saving again the date is %s, want the one typed", got)
	}
}

func TestChangingOnlyYourNoteKeepsADateChangedOnAnotherDevice(t *testing.T) {
	b := signedUp(t, "George")
	path := b.logCook(t, b.postRecipe(t, "self", "Dal", ""), url.Values{"date": {"2025-12-14"}})
	phone, laptop := b.get(path+"/edit").filled(t), b.get(path+"/edit").filled(t)
	b.post(path+"/edit", with(phone, url.Values{"date": {"2025-12-10"}})).wantAt(t, path)
	saved := b.post(path+"/edit", with(laptop, url.Values{"note": {"Too salty."}}))
	if got, want := notes(t, saved), "Too salty. George (you)"; got != want {
		t.Errorf("the notes say %q, want %q", got, want)
	}
	if got := b.get(path+"/edit").formValue(t, "date"); got != "2025-12-10" {
		t.Errorf("changing only the note left the cook on %s, want the newer date", got)
	}
	refused := b.post(path+"/edit", with(laptop, url.Values{"note": {"Less salt."}}))
	if refused.status != http.StatusConflict {
		t.Fatalf("replacing the newer note landed on %s with %d, want the form again with 409", refused.path, refused.status)
	}
	b.post(path+"/edit", refused.filled(t)).wantAt(t, path)
	if got := b.get(path+"/edit").formValue(t, "date"); got != "2025-12-10" {
		t.Errorf("saving again after the warning left the cook on %s, want the newer date", got)
	}
}

func TestEditCookWithSomeoneElsesNoteSavesNothing(t *testing.T) {
	george, alex, key := georgeAndAlex(t)
	path := george.logCook(t, george.postRecipe(t, key, "Dal", ""), url.Values{"date": {"2025-12-14"}})
	alex.post(path+"/note", with(alex.get(path+"/note").filled(t), url.Values{"note": {"More rice."}}))
	form := with(george.get(path+"/edit").filled(t), url.Values{
		"tid": {alex.get(path+"/note").formValue(t, "tid")}, "note": {"Awful."}, "date": {"2025-12-10"},
	})
	if status, _ := george.unfollowed(http.MethodPost, path+"/edit", form); status != http.StatusForbidden {
		t.Errorf("George saving over Alex's note gets %d, want 403", status)
	}
	if got, want := notes(t, george.get(path)), "Add a note More rice. Alex"; got != want {
		t.Errorf("the notes say %q, want %q", got, want)
	}
	if got := george.get(path+"/edit").formValue(t, "date"); got != "2025-12-14" {
		t.Errorf("the refused form moved the cook to %s", got)
	}
}

func TestEditCookSavesNothingWhenEitherFieldIsRefused(t *testing.T) {
	b := signedUp(t, "George")
	path := b.logCook(t, b.postRecipe(t, "self", "Dal", ""), url.Values{"date": {"2025-12-14"}, "note": {"Resting."}})
	for _, tt := range []struct{ field, note, date string }{
		{"date", "Too salty.", ""},
		{"note", strings.Repeat("a", 2001), "2025-12-10"},
	} {
		p := b.post(path+"/edit", with(b.get(path+"/edit").filled(t), url.Values{"note": {tt.note}, "date": {tt.date}}))
		if p.status != http.StatusUnprocessableEntity || p.fieldError(t, tt.field) == "" {
			t.Fatalf("a wrong %s landed on %s with %d, want the form again with its error", tt.field, p.path, p.status)
		}
		if sent := p.filled(t); sent.Get("note") != tt.note || sent.Get("date") != tt.date {
			t.Errorf("after a wrong %s the form lost what was typed", tt.field)
		}
		saved := b.get(path + "/edit").filled(t)
		if saved.Get("note") != "Resting." || saved.Get("date") != "2025-12-14" {
			t.Errorf("a wrong %s still saved %q on %s", tt.field, saved.Get("note"), saved.Get("date"))
		}
	}
	if status, _ := b.unfollowed(http.MethodPost, path+"/edit", url.Values{"date": {"2025-12-10"}}); status != http.StatusBadRequest {
		t.Errorf("a form with no TID gets %d, want 400", status)
	}
}

func TestOnlyWhoLoggedACookCanEditIt(t *testing.T) {
	george, alex, key := georgeAndAlex(t)
	path := george.logCook(t, george.postRecipe(t, key, "Dal", ""), url.Values{"date": {"2025-12-14"}})
	missing := "/spaces/" + key + "/cooks/" + string(tid.New())
	outsider := signedUp(t, "Sam")
	for _, method := range []string{http.MethodGet, http.MethodPost} {
		for _, tt := range []struct {
			who  string
			b    *browser
			path string
			want int
		}{
			{"someone else in the space", alex, path, http.StatusForbidden},
			{"someone outside the space", outsider, path, http.StatusNotFound},
			{"anyone, for a cook that doesn't exist,", george, missing, http.StatusNotFound},
		} {
			if status, _ := tt.b.unfollowed(method, tt.path+"/edit", url.Values{"date": {"2025-12-01"}}); status != tt.want {
				t.Errorf("%s to edit by %s gets %d, want %d", method, tt.who, status, tt.want)
			}
		}
	}
	if got := george.get(path+"/edit").formValue(t, "date"); got != "2025-12-14" {
		t.Errorf("after refused edits the cook's date is %q, want it unchanged", got)
	}
}

func TestEditCookRefusesTheDatesLogACookDoes(t *testing.T) {
	b := signedUpAt(t, "2026-12-23T12:00:00Z")
	path := b.logCook(t, b.postRecipe(t, "self", "Dal", ""), url.Values{"date": {"2026-12-14"}})
	for _, tt := range []struct{ date, want string }{
		{"", "Pick the day it was cooked."},
		{"2026-12-25", "Pick today or an earlier day."},
		{"0026-12-14", "Check the year."},
	} {
		p := b.post(path+"/edit", with(b.get(path+"/edit").filled(t), url.Values{"date": {tt.date}}))
		if p.status != http.StatusUnprocessableEntity {
			t.Fatalf("saving %q landed on %s with %d, want the form again with 422", tt.date, p.path, p.status)
		}
		if got := p.fieldError(t, "date"); got != tt.want {
			t.Errorf("saving %q gives %q, want %q", tt.date, got, tt.want)
		}
		if got := p.formValue(t, "date"); got != tt.date {
			t.Errorf("after an error the date is %q, want %q kept", got, tt.date)
		}
		if !has(p.field(t, "date"), "autofocus") {
			t.Errorf("saving %q doesn't focus the date", tt.date)
		}
	}
	if got := b.get(path+"/edit").formValue(t, "date"); got != "2026-12-14" {
		t.Errorf("a refused date was saved: the cook is on %q", got)
	}
}

func TestEditingACookOpenedFromTheCalendarKeepsTheWayBack(t *testing.T) {
	b := signedUpAt(t, "2026-12-23T12:00:00Z")
	path := b.logCook(t, b.postRecipe(t, "self", "Dal", ""), url.Values{"date": {"2026-12-14"}})
	const calendar = "/calendar?day=2026-12-14&space=self&view=week"
	form := b.get(mainLink(t, b.get(mainLink(t, b.get(calendar), "Dal")), "Edit cook"))
	form.wantBars(t, "Calendar", "true", "")
	b.get(cancelLink(t, form)).wantBackToDay(t, "14 December", calendar)

	refused := b.post(path+"/edit", with(form.filled(t), url.Values{"date": {""}}))
	refused.wantBars(t, "Calendar", "true", "")
	saved := b.post(path+"/edit", with(refused.filled(t), url.Values{"date": {"2026-11-30"}}))
	saved.wantAt(t, path)
	saved.wantBackToDay(t, "30 November", "/calendar?day=2026-11-30&space=self&view=week")
}

func TestEditNoteOnACookOpenedFromTheCalendarKeepsTheWayBack(t *testing.T) {
	george, alex, key := georgeAndAlex(t)
	path := george.logCook(t, george.postRecipe(t, key, "Dal", ""), url.Values{"date": {"2025-12-14"}})
	alex.post(path+"/note", with(alex.get(path+"/note").filled(t), url.Values{"note": {"More rice."}}))
	const calendar = "/calendar?day=2025-12-14&view=week"
	form := alex.get(mainLink(t, alex.get(path+"?"+url.Values{"from": {calendar}}.Encode()), "Edit note"))
	alex.get(cancelLink(t, form)).wantBackToDay(t, "14 December 2025", calendar)
	alex.post(form.path, with(form.filled(t), url.Values{"note": {"Less salt."}})).wantBackToDay(t, "14 December 2025", calendar)
}
