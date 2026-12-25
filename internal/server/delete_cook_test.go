package server

import (
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/grodier/recipe-box/internal/psql/psqltest"
	"github.com/grodier/recipe-box/internal/tid"
	xhtml "golang.org/x/net/html"
)

func deleteButton(t *testing.T, p page) (action, cancel string) {
	t.Helper()
	form := find(find(p.doc(t), tag("main")), tag("form"))
	if form == nil {
		t.Fatalf("%s has no form:\n%s", p.path, p.body)
	}
	button := find(form, tag("button"))
	if button == nil || screenReaderText(button) != "Delete" {
		t.Fatalf("%s has no Delete button:\n%s", p.path, p.body)
	}
	link := find(form, func(n *xhtml.Node) bool { return n.Data == "a" && screenReaderText(n) == "Cancel" })
	if link == nil {
		t.Fatalf("%s has no Cancel:\n%s", p.path, p.body)
	}
	return attr(form, "action"), attr(link, "href")
}

func TestDeletingACookGoesThroughAConfirmPageToItsRecipe(t *testing.T) {
	b := signedUpAt(t, "2026-12-23T12:00:00Z")
	dal := b.postRecipe(t, "self", "Dal", "")
	path := b.logCook(t, dal, url.Values{"date": {"2026-12-14"}, "stars": {"4"}, "note": {"Too salty."}})
	b.logCook(t, dal, url.Values{"date": {"2026-12-10"}})

	confirm := b.get(mainLink(t, b.get(path+"/edit"), "Delete cook"))
	confirm.wantAt(t, path+"/delete")
	confirm.wantBars(t, "Recipes", "true", "")
	if got, want := confirm.mainText(t), "Delete this cook? Dal · Monday 14 December Delete Cancel"; got != want {
		t.Errorf("with nobody else's stars or notes the page says %q, want %q", got, want)
	}
	action, cancel := deleteButton(t, confirm)
	if back, text := backLink(t, confirm); back != path+"/edit" || text != "Edit cook" || cancel != back {
		t.Errorf("the back link is %q to %q and Cancel goes to %q, want both on Edit cook", text, back, cancel)
	}
	b.get(path).wantAt(t, path)
	if got := b.get(path).status; got != http.StatusOK {
		t.Fatalf("after opening the confirm page the cook answers %d, want it still there", got)
	}

	for _, tap := range []string{"Delete", "a second tap on Delete"} {
		landed := b.post(action, confirm.filled(t))
		landed.wantAt(t, dal)
		if text := landed.mainText(t); landed.status != http.StatusOK || !strings.Contains(text, " cooked once · 10 December ") {
			t.Errorf("after %s the recipe answers %d and says %q, want only the other cook", tap, landed.status, text)
		}
	}
	if got := b.get(path).status; got != http.StatusNotFound {
		t.Errorf("the deleted cook's page answers %d, want 404", got)
	}
}

func TestDeletingACookOpenedFromTheCalendarGoesBackToItsDay(t *testing.T) {
	b := signedUpAt(t, "2026-12-23T12:00:00Z")
	path := b.logCook(t, b.postRecipe(t, "self", "Dal", ""), url.Values{"date": {"2026-12-14"}})
	const calendar = "/calendar?day=2026-12-14&space=self&view=week"
	edit := b.get(mainLink(t, b.get(mainLink(t, b.get(calendar), "Dal")), "Edit cook"))
	confirm := b.get(mainLink(t, edit, "Delete cook"))
	confirm.wantBars(t, "Calendar", "true", "")
	action, cancel := deleteButton(t, confirm)
	b.get(cancelLink(t, b.get(cancel))).wantBackToDay(t, "14 December", calendar)

	for _, tap := range []string{"Delete", "a second tap on Delete"} {
		status, landing := b.unfollowed(http.MethodPost, action, confirm.filled(t))
		if status != http.StatusSeeOther || landing != calendar {
			t.Errorf("%s answers %d to %q, want the cook's day %q", tap, status, landing, calendar)
		}
	}
	if got := b.get(path).status; got != http.StatusNotFound {
		t.Errorf("the deleted cook's page answers %d, want 404", got)
	}
}

func TestTheConfirmPageNamesWhoseStarsAndNotesGo(t *testing.T) {
	george, georgeID := signedUpWithID(t, "George")
	alex, alexID := signedUpWithID(t, "Alex")
	jo, joID := signedUpWithID(t, "Jo")
	kim, kimID := signedUpWithID(t, "Kim")
	_, key := psqltest.NewSharedSpace(t, psqltest.NewDB(t), "Rodier kitchen", georgeID, alexID, joID, kimID)
	path := george.logCook(t, george.postRecipe(t, key, "Dal", ""), url.Values{"stars": {"5"}, "note": {"Best yet."}})
	addNote := func(b *browser) {
		b.post(path+"/note", with(b.get(path+"/note").filled(t), url.Values{"note": {"More rice."}})).wantAt(t, path)
	}
	for _, step := range []struct {
		react func()
		want  string
	}{
		{func() { alex.tapStar(t, path, 4) }, "This also removes Alex's stars."},
		{func() { addNote(alex) }, "This also removes Alex's stars and note."},
		{func() { addNote(jo) }, "This also removes Alex's stars and note, and Jo's note."},
		{func() { kim.tapStar(t, path, 2) }, "This also removes Alex's stars and note, Jo's note, and Kim's stars."},
	} {
		step.react()
		confirm := george.get(path + "/delete")
		if text := confirm.mainText(t); !strings.Contains(text, " "+step.want+" Delete Cancel") {
			t.Errorf("the page says %q, want %q", text, step.want)
		}
	}
	if got, want := notes(t, george.get(path)), "Best yet. George (you) More rice. Alex More rice. Jo"; got != want {
		t.Errorf("after opening the confirm page the notes say %q, want all kept: %q", got, want)
	}
}

func TestOnlyWhoLoggedACookCanDeleteIt(t *testing.T) {
	george, alex, key := georgeAndAlex(t)
	path := george.logCook(t, george.postRecipe(t, key, "Dal", ""), nil)
	form := george.get(path + "/delete").filled(t)
	outsider := signedUp(t, "Sam")
	for _, method := range []string{http.MethodGet, http.MethodPost} {
		if status, _ := alex.unfollowed(method, path+"/delete", form); status != http.StatusForbidden {
			t.Errorf("%s to delete by someone else in the space gets %d, want 403", method, status)
		}
		if status, _ := outsider.unfollowed(method, path+"/delete", form); status != http.StatusNotFound {
			t.Errorf("%s to delete by someone outside the space gets %d, want 404", method, status)
		}
	}
	missing := "/spaces/" + key + "/cooks/" + string(tid.New()) + "/delete"
	if status, _ := george.unfollowed(http.MethodGet, missing, nil); status != http.StatusNotFound {
		t.Errorf("the confirm page for a cook that doesn't exist gets %d, want 404", status)
	}
	if status, _ := george.unfollowed(http.MethodPost, path+"/delete", url.Values{}); status != http.StatusBadRequest {
		t.Errorf("a form with no recipe gets %d, want 400", status)
	}
	if got := george.get(path).status; got != http.StatusOK {
		t.Errorf("after refused deletes the cook answers %d, want it still there", got)
	}
}
