package server

import (
	"net/http"
	"net/url"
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
	if text := form.mainText(t); !strings.Contains(text, " Recipe Dal ") {
		t.Errorf("the edit page says %q, want the recipe's name", text)
	}
	if link := logCookLink(t, form); link != "" {
		t.Errorf("the edit page has a second blue button, to %s, beside Save", link)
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
	if got, want := notes(t, saved), "Too salty. George (you) Edit your note"; got != want {
		t.Errorf("the notes say %q, want them kept: %q", got, want)
	}
	if text := b.get(dal).mainText(t); !strings.Contains(text, " cooked twice · last 20 December ") {
		t.Errorf("the recipe's page says %q, want it last cooked on the new date", text)
	}
}

func TestOnlyWhoLoggedACookCanEditIt(t *testing.T) {
	george, alex, key := georgeAndAlex(t)
	path := george.logCook(t, george.postRecipe(t, key, "Dal", ""), url.Values{"date": {"2025-12-14"}})
	if link := find(alex.get(path).doc(t), linkTo(path+"/edit")); link != nil {
		t.Error("Alex sees Edit cook on George's cook")
	}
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
