package server

import (
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/grodier/recipe-box/internal/psql/psqltest"
	"github.com/grodier/recipe-box/internal/tid"
)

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
	cancel := mainLink(t, confirm, "Cancel")
	if back, text := backLink(t, confirm); back != path+"/edit" || text != "Edit cook" || cancel != back {
		t.Errorf("the back link is %q to %q and Cancel goes to %q, want both on Edit cook", text, back, cancel)
	}
	b.get(path).wantAt(t, path)

	action := attr(find(find(confirm.doc(t), tag("main")), tag("form")), "action")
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
	cancel := mainLink(t, confirm, "Cancel")
	b.get(cancelLink(t, b.get(cancel))).wantBackToDay(t, "14 December", calendar)

	for _, tap := range []string{"Delete", "a second tap on Delete"} {
		status, landing := b.unfollowed(http.MethodPost, confirm.path, confirm.filled(t))
		if status != http.StatusSeeOther || landing != calendar {
			t.Errorf("%s answers %d to %q, want the cook's day %q", tap, status, landing, calendar)
		}
	}
	if got := b.get(path).status; got != http.StatusNotFound {
		t.Errorf("the deleted cook's page answers %d, want 404", got)
	}
}

func TestDeletingACookNeverLeavesTheSite(t *testing.T) {
	b := signedUp(t, "George")
	path := b.logCook(t, b.postRecipe(t, "self", "Dal", ""), nil)
	status, landing := b.unfollowed(http.MethodPost, path+"/delete", url.Values{"from": {"https://example.com/recipes"}})
	if status != http.StatusSeeOther || landing != "/recipes" {
		t.Errorf("Delete from another site's address answers %d to %q, want /recipes", status, landing)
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
	alex.tapStar(t, path, 4)
	addNote(alex)
	addNote(jo)
	kim.tapStar(t, path, 2)

	want := "This also removes Alex's stars and note, and Jo's note, and Kim's stars. Delete Cancel"
	if text := george.get(path + "/delete").mainText(t); !strings.HasSuffix(text, want) {
		t.Errorf("the page says %q, want it to end %q", text, want)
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
	if got := george.get(path).status; got != http.StatusOK {
		t.Errorf("after refused deletes the cook answers %d, want it still there", got)
	}
}
