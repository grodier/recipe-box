package server

import (
	"context"
	"net/http"
	"net/url"
	"path"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/grodier/recipe-box/internal/psql/psqltest"
	"github.com/grodier/recipe-box/internal/recipe"
	"github.com/grodier/recipe-box/internal/tid"
	"github.com/grodier/recipe-box/internal/webpage"
)

func (b *browser) editRecipe(t *testing.T, address string, changes url.Values) page {
	t.Helper()
	saved := b.post(address+"/edit", with(b.get(address+"/edit").filled(t), changes))
	saved.wantAt(t, address)
	return saved
}

func versionCount(t *testing.T, address string) int {
	t.Helper()
	var n int
	if err := psqltest.NewDB(t).QueryRow(`SELECT count(*) FROM recipe_versions WHERE recipe_tid = $1`, path.Base(address)).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestAnyoneInASpaceCanEditARecipe(t *testing.T) {
	george, alex, key := georgeAndAlex(t)
	dal := george.postRecipe(t, key, "Dal", "example.com/dal")

	recipePage := alex.get(dal)
	if got, want := editLinks(t, recipePage), []string{"Edit recipe " + dal + "/edit"}; !slices.Equal(got, want) {
		t.Fatalf("Alex sees %q on George's recipe, want %q", got, want)
	}
	form := alex.get(mainLink(t, recipePage, "Edit recipe"))
	form.wantAt(t, dal+"/edit")
	form.wantBars(t, "Recipes", "true", "")
	if back, name := backLink(t, form); back != dal || name != "Dal" || cancelLink(t, form) != dal {
		t.Errorf("the back link is %q to %q and Cancel goes to %q, want both to go to the recipe", name, back, cancelLink(t, form))
	}
	opened := form.filled(t)
	if want := (url.Values{
		"title": {"Dal"}, "link": {"https://example.com/dal"}, "image": {""}, "description": {""},
		"opened_version": opened["opened_version"],
	}); !reflect.DeepEqual(opened, want) {
		t.Errorf("the form opens on %v, want the recipe's details: %v", opened, want)
	}

	start := time.Now().UTC()
	alex.post(dal+"/edit", with(opened, url.Values{
		"title": {" Smoky dal "}, "link": {""}, "image": {"img.example.com/dal.jpg"}, "description": {"Quick."},
	})).wantAt(t, dal)
	const changed = "added by George · changed by Alex, "
	for _, b := range []*browser{george, alex} {
		p := b.get(dal)
		if h1 := textOf(find(p.doc(t), tag("h1"))); h1 != "Smoky dal" {
			t.Errorf("the heading is %q, want the new title", h1)
		}
		p.wantText(t, "Quick.")
		if got, want := p.images(t), []string{"https://img.example.com/dal.jpg"}; !slices.Equal(got, want) {
			t.Errorf("the page shows images %q, want %q", got, want)
		}
		got := byline(t, p)
		if got != changed+start.Format("2 January")+" not cooked yet" && got != changed+time.Now().UTC().Format("2 January")+" not cooked yet" {
			t.Errorf("under the title: %q, want %q and today", got, changed)
		}
		if rows := listed(t, b.get("/recipes")); len(rows) != 1 || !strings.Contains(rows[0], "Smoky dal") {
			t.Errorf("Recipes lists %q, want only the edited recipe", rows)
		}
	}
	if got, want := byline(t, george.editRecipe(t, dal, url.Values{"title": {"Dal"}})), "added by George · changed by George, "; !strings.HasPrefix(got, want) {
		t.Errorf("after George edits it: %q, want %q", got, want)
	}
}

func TestSomeoneOutsideTheSpaceCantEditItsRecipes(t *testing.T) {
	george, _, key := georgeAndAlex(t)
	dal := george.postRecipe(t, key, "Dal", "")
	form := with(george.get(dal+"/edit").filled(t), url.Values{"title": {"Mine now"}})
	outsider := signedUp(t, "Sam")
	for _, address := range []string{dal, "/spaces/self/recipes/" + path.Base(dal), "/spaces/self/recipes/not-a-tid"} {
		for _, p := range []page{outsider.get(address + "/edit"), outsider.post(address+"/edit", form)} {
			if h1 := textOf(find(p.doc(t), tag("h1"))); p.status != http.StatusNotFound || h1 != "Page not found" {
				t.Errorf("Sam at %s/edit gets %d %q, want 404 Page not found", address, p.status, h1)
			}
		}
	}
	if n := versionCount(t, dal); n != 1 {
		t.Errorf("the recipe has %d versions, want only George's", n)
	}
}

func TestEditingARecipeChangedSinceYouOpenedItAsksBeforeReplacing(t *testing.T) {
	george, alex, key := georgeAndAlex(t)
	dal := george.postRecipe(t, key, "Dal", "")
	georges := with(george.get(dal+"/edit").filled(t), url.Values{"title": {"Dal with lime"}, "description": {"Sharp."}})

	for _, alexsTitle := range []string{"Smoky dal", "Very smoky dal"} {
		alex.editRecipe(t, dal, url.Values{"title": {alexsTitle}})
		refused := george.post(dal+"/edit", georges)
		if refused.status != http.StatusConflict {
			t.Fatalf("replacing %q unseen landed on %s with %d, want the form again with 409", alexsTitle, refused.path, refused.status)
		}
		refused.wantText(t, "This recipe has changed since you opened this page. Save again to replace it with this one.")
		if h1 := textOf(find(george.get(dal).doc(t), tag("h1"))); h1 != alexsTitle {
			t.Errorf("the refused save left the title %q, want Alex's %q", h1, alexsTitle)
		}
		again := refused.filled(t)
		if want := with(georges, url.Values{"opened_version": again["opened_version"]}); !reflect.DeepEqual(again, want) {
			t.Errorf("the form came back with %v, want what George typed: %v", again, want)
		}
		georges = again
	}

	saved := george.post(dal+"/edit", georges)
	saved.wantAt(t, dal)
	saved.wantText(t, "Sharp.")
	if h1 := textOf(find(saved.doc(t), tag("h1"))); h1 != "Dal with lime" {
		t.Errorf("saving again left the title %q, want George's", h1)
	}
	if n := versionCount(t, dal); n != 4 {
		t.Errorf("the recipe has %d versions, want 4: the first, Alex's two and George's", n)
	}
}

func TestSavingAnUntouchedFormKeepsSomeoneElsesNewerEdit(t *testing.T) {
	george, alex, key := georgeAndAlex(t)
	dal := george.postRecipe(t, key, "Dal", "")
	untouched := george.get(dal + "/edit").filled(t)
	alex.editRecipe(t, dal, url.Values{"title": {"Smoky dal"}})

	saved := george.post(dal+"/edit", untouched)
	saved.wantAt(t, dal)
	if h1 := textOf(find(saved.doc(t), tag("h1"))); h1 != "Smoky dal" {
		t.Errorf("George's untouched form left the title %q, want Alex's", h1)
	}
	if n := versionCount(t, dal); n != 2 {
		t.Errorf("the recipe has %d versions, want 2: the first and Alex's", n)
	}
}

func TestSavingARecipeUnchangedOrTwiceMakesNoExtraVersion(t *testing.T) {
	b := signedUp(t, "George")
	form := with(b.get("/recipes/new").filled(t), url.Values{
		"title": {"Dal"}, "link": {"example.com/dal"}, "description": {"Quick.\r\nSmoky."},
	})
	dal := "/spaces/self/recipes/" + form.Get("tid")
	b.post("/recipes/new", form).wantAt(t, dal)

	if got := byline(t, b.editRecipe(t, dal, nil)); strings.Contains(got, "changed by") {
		t.Errorf("after saving with nothing changed the page says %q", got)
	}
	if n := versionCount(t, dal); n != 1 {
		t.Errorf("saving with nothing changed left %d versions, want 1", n)
	}
	edit := with(b.get(dal+"/edit").filled(t), url.Values{"title": {"Smoky dal"}})
	for range 2 {
		b.post(dal+"/edit", edit).wantAt(t, dal)
	}
	if n := versionCount(t, dal); n != 2 {
		t.Errorf("a double tap left %d versions, want 2", n)
	}
}

type otherTapSavesFirst struct{ RecipeStore }

func (s otherTapSavesFirst) SaveVersion(ctx context.Context, v recipe.Version) error {
	other := v
	other.TID = tid.New()
	if err := s.RecipeStore.SaveVersion(ctx, other); err != nil {
		return err
	}
	return s.RecipeStore.SaveVersion(ctx, v)
}

func TestTwoTapsAtTheSameMomentMakeOneVersion(t *testing.T) {
	b := signedUpWith(t, browserOptions{recipes: func(s RecipeStore) RecipeStore { return otherTapSavesFirst{s} }})
	dal := b.postRecipe(t, "self", "Dal", "")
	b.editRecipe(t, dal, url.Values{"title": {"Smoky dal"}})
	if n := versionCount(t, dal); n != 2 {
		t.Errorf("two taps at once left %d versions, want 2", n)
	}
}

func TestEditRecipeKeepsWhatYouTypedWhenItCantSave(t *testing.T) {
	b := signedUp(t, "George")
	dal := b.postRecipe(t, "self", "Dal", "")
	sent := with(b.get(dal+"/edit").filled(t), url.Values{"title": {""}, "link": {"Grandma's dal"}, "description": {"Quick."}})
	p := b.post(dal+"/edit", sent)
	if p.status != http.StatusUnprocessableEntity || p.fieldError(t, "title") == "" || p.fieldError(t, "link") == "" {
		t.Fatalf("landed on %s with %d, want the form again with both errors", p.path, p.status)
	}
	if got := p.filled(t); !reflect.DeepEqual(got, sent) {
		t.Errorf("the form came back with %v, want what was typed: %v", got, sent)
	}
	for _, opened := range []string{"", "not-a-tid", string(tid.New())} {
		form := url.Values{"title": {"Smoky dal"}, "opened_version": {opened}}
		if status, _ := b.unfollowed(http.MethodPost, dal+"/edit", form); status != http.StatusBadRequest {
			t.Errorf("a form opened on version %q, which the recipe doesn't have, gets %d, want 400", opened, status)
		}
	}
	if n := versionCount(t, dal); n != 1 {
		t.Errorf("refused saves left %d versions, want 1", n)
	}
}

func TestARecipeWithTheLongestLinksCanBeEdited(t *testing.T) {
	b := signedUp(t, "George")
	longest := "example.com/" + strings.Repeat("a", 2000-len("example.com/"))
	form := with(b.get("/recipes/new").filled(t), url.Values{"title": {"Dal"}, "link": {longest}, "image": {longest}})
	dal := "/spaces/self/recipes/" + form.Get("tid")
	b.post("/recipes/new", form).wantAt(t, dal)
	b.editRecipe(t, dal, url.Values{"title": {"Smoky dal"}}).wantText(t, "Smoky dal")
}

func TestFetchDetailsOnEditRecipeFillsTheFormWithoutSaving(t *testing.T) {
	b := signedUpWith(t, browserOptions{readPage: func(context.Context, string) (webpage.Details, error) {
		return webpage.Details{Title: "Smoky dal", Image: "https://img.example.com/dal.jpg", Description: "Quick."}, nil
	}})
	dal := b.postRecipe(t, "self", "Dal", "")
	sent := with(b.get(dal+"/edit").filled(t), url.Values{"link": {"example.com/dal"}, "fetch": {""}})
	form := b.post(dal+"/edit", sent).filled(t)
	want := with(sent, url.Values{"title": {"Smoky dal"}, "image": {"https://img.example.com/dal.jpg"}, "description": {"Quick."}})
	want.Del("fetch")
	if !reflect.DeepEqual(form, want) {
		t.Errorf("the form came back with %v, want the page's details: %v", form, want)
	}
	if n := versionCount(t, dal); n != 1 {
		t.Errorf("fetching left %d versions, want 1", n)
	}
	b.post(dal+"/edit", form).wantText(t, "Quick.")
}
