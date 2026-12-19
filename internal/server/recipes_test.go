package server

import (
	"context"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/grodier/recipe-box/internal/psql/psqltest"
	"github.com/grodier/recipe-box/internal/recipe"
	"github.com/grodier/recipe-box/internal/tid"
)

func signedUp(t *testing.T, name string) *browser {
	t.Helper()
	email := newEmail(t)
	b := newBrowser(t, email)
	b.post("/signup", url.Values{"name": {name}, "email": {email}, "password": {pw}}).wantAt(t, "/spaces/self/recipes")
	return b
}

func (b *browser) openAddRecipe(t *testing.T) page {
	t.Helper()
	recipes := b.get("/spaces/self/recipes")
	add := find(recipes.doc(t), linkTo("/spaces/self/recipes/new"))
	if add == nil || strings.TrimSpace(textOf(add)) != "Add recipe" {
		t.Fatalf("Recipes has no Add recipe link to /spaces/self/recipes/new:\n%s", recipes.body)
	}
	form := b.get("/spaces/self/recipes/new")
	form.wantAt(t, "/spaces/self/recipes/new")
	return form
}

func (b *browser) addRecipe(t *testing.T, title, link string) string {
	t.Helper()
	id := b.openAddRecipe(t).formValue(t, "tid")
	path := "/spaces/self/recipes/" + id
	b.post("/spaces/self/recipes/new", url.Values{"tid": {id}, "title": {title}, "link": {link}}).wantAt(t, path)
	return path
}

func recipeRows(t *testing.T, p page) (heard map[string]string, order []string) {
	t.Helper()
	heard = map[string]string{}
	for _, a := range findAll(p.doc(t), tag("a")) {
		href := attr(a, "href")
		if rest, ok := strings.CutPrefix(href, "/spaces/self/recipes/"); ok && rest != "new" {
			heard[href] = screenReaderText(a)
			order = append(order, href)
		}
	}
	return heard, order
}

func TestRecipesListsTheSpacesRecipesNewestFirst(t *testing.T) {
	b := signedUp(t, "George")
	dal := b.addRecipe(t, "Grandma's dal", "")
	chicken := b.addRecipe(t, "Chicken thighs with lemon", "https://www.bonappetit.com/recipe/lemon-chicken")

	p := b.get("/spaces/self/recipes")
	heard, order := recipeRows(t, p)
	if want := []string{chicken, dal}; strings.Join(order, " ") != strings.Join(want, " ") {
		t.Errorf("recipe links in order %q, want %q, newest saved first", order, want)
	}
	for path, want := range map[string]string{
		chicken: "Chicken thighs with lemon No stars bonappetit.com not cooked yet",
		dal:     "Grandma's dal No stars No link not cooked yet",
	} {
		if heard[path] != want {
			t.Errorf("the link to %s reads %q, want %q", path, heard[path], want)
		}
	}
	if strings.Contains(p.body, "No recipes yet") {
		t.Errorf("Recipes says there are no recipes while listing them:\n%s", p.body)
	}
}

func TestAddRecipeWithAndWithoutALink(t *testing.T) {
	b := signedUp(t, "George")
	start := time.Now().UTC()
	wantAdded := func(t *testing.T, p page, before string) {
		t.Helper()
		got := byline(t, p)
		for _, day := range []time.Time{start, time.Now().UTC()} {
			if got == before+"added by George, "+day.Format("2 January") {
				return
			}
		}
		t.Errorf("under the title: %q, want %q", got, before+"added by George, "+start.Format("2 January"))
	}

	form := b.openAddRecipe(t)
	id := form.formValue(t, "tid")
	if _, err := tid.Parse(id); err != nil {
		t.Fatalf("the form's tid %q isn't a TID", id)
	}
	if back := find(form.doc(t), linkTo("/spaces/self/recipes")); back == nil || strings.TrimSpace(textOf(back)) != "Recipes" {
		t.Errorf("the form has no back link to Recipes:\n%s", form.body)
	}
	p := b.post("/spaces/self/recipes/new", url.Values{"tid": {id},
		"title": {"  Chicken thighs with lemon "}, "link": {" www.bonappetit.com/recipe/lemon-chicken "}})
	p.wantAt(t, "/spaces/self/recipes/"+id)
	p.wantText(t, "<title>Chicken thighs with lemon - Recipe box</title>")
	if h1 := find(p.doc(t), tag("h1")); strings.TrimSpace(textOf(h1)) != "Chicken thighs with lemon" {
		t.Errorf("heading is %q, want the title", textOf(h1))
	}
	if back := find(p.doc(t), linkTo("/spaces/self/recipes")); back == nil || strings.TrimSpace(textOf(back)) != "Recipes" {
		t.Errorf("the recipe page has no back link to Recipes:\n%s", p.body)
	}
	wantAdded(t, p, "bonappetit.com · ")
	if site := find(p.doc(t), linkTo("https://www.bonappetit.com/recipe/lemon-chicken")); site == nil || textOf(site) != "bonappetit.com" {
		t.Errorf("the site doesn't link to https://www.bonappetit.com/recipe/lemon-chicken:\n%s", p.body)
	}
	added := find(p.doc(t), tag("time"))
	if when, err := time.Parse(time.RFC3339, attr(added, "datetime")); err != nil || time.Since(when) > time.Minute {
		t.Errorf("the added time's datetime is %q, want the exact time it was saved", attr(added, "datetime"))
	}

	form = b.openAddRecipe(t)
	id = form.formValue(t, "tid")
	p = b.post("/spaces/self/recipes/new", url.Values{"tid": {id}, "title": {"Grandma's dal"}, "link": {""}})
	p.wantAt(t, "/spaces/self/recipes/"+id)
	wantAdded(t, p, "")

	form = b.openAddRecipe(t)
	id = form.formValue(t, "tid")
	longest := "example.com/" + strings.Repeat("a", 2000-len("example.com/"))
	b.post("/spaces/self/recipes/new", url.Values{"tid": {id}, "title": {"Dal"}, "link": {longest}}).wantAt(t, "/spaces/self/recipes/"+id)
}

func TestAddRecipeFieldErrors(t *testing.T) {
	b := signedUp(t, "George")
	id := b.openAddRecipe(t).formValue(t, "tid")

	for name, tt := range map[string]struct {
		title, link           string
		titleError, linkError string
	}{
		"no title":         {"  ", "bonappetit.com/dal", "Give the recipe a title.", ""},
		"not a link":       {"Dal", "Grandma's dal", "", "That isn't a web address. Paste the link to the recipe."},
		"javascript link":  {"Dal", "javascript:alert(1)", "", "That isn't a web address. Paste the link to the recipe."},
		"ftp link":         {"Dal", "ftp://example.com/dal", "", "That isn't a web address. Paste the link to the recipe."},
		"long title":       {strings.Repeat("a", 201), "", "Make the title 200 characters or fewer.", ""},
		"long link":        {"Dal", "example.com/" + strings.Repeat("a", 2000), "", "That link is too long. Paste a link of 2,000 characters or fewer."},
		"no title or link": {"", "chicken", "Give the recipe a title.", "That isn't a web address. Paste the link to the recipe."},
	} {
		t.Run(name, func(t *testing.T) {
			p := b.post("/spaces/self/recipes/new", url.Values{"tid": {id}, "title": {tt.title}, "link": {tt.link}})
			if p.status != http.StatusUnprocessableEntity || p.path != "/spaces/self/recipes/new" {
				t.Fatalf("landed on %s with %d, want the form again with 422", p.path, p.status)
			}
			if got := p.fieldError(t, "title"); got != tt.titleError {
				t.Errorf("title error = %q, want %q", got, tt.titleError)
			}
			if got := p.fieldError(t, "link"); got != tt.linkError {
				t.Errorf("link error = %q, want %q", got, tt.linkError)
			}
			if got := p.formValue(t, "tid"); got != id {
				t.Errorf("the form came back with tid %q, want %q kept so saving it again makes one recipe", got, id)
			}
			if got := p.formValue(t, "link"); got != strings.TrimSpace(tt.link) {
				t.Errorf("the form came back with link %q, want what was typed", got)
			}
		})
	}
	if status, _ := b.unfollowed(http.MethodGet, "/spaces/self/recipes/"+id, nil); status != http.StatusNotFound {
		t.Errorf("a form with errors saved a recipe: its page answers %d", status)
	}
}

func TestSavingTheSameFormTwiceMakesOneRecipe(t *testing.T) {
	b := signedUp(t, "George")
	id := b.openAddRecipe(t).formValue(t, "tid")

	b.post("/spaces/self/recipes/new", url.Values{"tid": {id}, "title": {"Miso butter noodles"}}).wantAt(t, "/spaces/self/recipes/"+id)
	again := b.post("/spaces/self/recipes/new", url.Values{"tid": {id}, "title": {"Miso noodles"}, "link": {"instagram.com/p/abc"}})
	again.wantAt(t, "/spaces/self/recipes/"+id)
	if h1 := find(again.doc(t), tag("h1")); strings.TrimSpace(textOf(h1)) != "Miso butter noodles" {
		t.Errorf("the second save shows %q, want the recipe saved first", textOf(h1))
	}

	var n int
	if err := psqltest.NewDB(t).QueryRow(`SELECT count(*) FROM recipes WHERE tid = $1`, id).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Errorf("saving the form twice made %d recipes, want 1", n)
	}
}

// Why: a personal space has one member, so only a stand-in store can hold
// another member's recipe with the TID being saved.
type someoneElsesTID struct{ RecipeStore }

func (s someoneElsesTID) Create(context.Context, recipe.Recipe) error { return recipe.ErrDuplicateTID }

func (s someoneElsesTID) Get(_ context.Context, spaceID string, id tid.TID) (recipe.Recipe, error) {
	return recipe.Recipe{SpaceID: spaceID, TID: id, AuthorID: "00000000-0000-0000-0000-000000000000", Title: "Theirs"}, nil
}

func TestSavingWithATIDSomeoneElseUsedAsksToSaveAgain(t *testing.T) {
	email := newEmail(t)
	b := newBrowserWith(t, Config{Env: "development", SignupEmails: email},
		browserOptions{recipes: func(s RecipeStore) RecipeStore { return someoneElsesTID{s} }})
	b.post("/signup", url.Values{"name": {"George"}, "email": {email}, "password": {pw}})
	id := b.openAddRecipe(t).formValue(t, "tid")

	p := b.post("/spaces/self/recipes/new", url.Values{"tid": {id}, "title": {"Dal"}, "link": {"example.com/dal"}})
	if p.status != http.StatusConflict || p.path != "/spaces/self/recipes/new" {
		t.Fatalf("landed on %s with %d, want the form again with 409:\n%s", p.path, p.status, p.body)
	}
	p.wantText(t, "That didn't save. Please save again.")
	if fresh := p.formValue(t, "tid"); fresh == id {
		t.Errorf("the form came back with the same tid %q, want a fresh one", id)
	} else if _, err := tid.Parse(fresh); err != nil {
		t.Errorf("the form's fresh tid %q isn't a TID", fresh)
	}
	if p.formValue(t, "title") != "Dal" || p.formValue(t, "link") != "example.com/dal" {
		t.Errorf("the form lost what was typed:\n%s", p.body)
	}
}

func TestAddRecipeRefusesAFormWithoutATID(t *testing.T) {
	b := signedUp(t, "George")
	for _, id := range []string{"", "not-a-tid", "3jzfcijpj2z2a/../x"} {
		if status, _ := b.unfollowed(http.MethodPost, "/spaces/self/recipes/new", url.Values{"tid": {id}, "title": {"Dal"}}); status != http.StatusBadRequest {
			t.Errorf("a form with tid %q answers %d, want 400", id, status)
		}
	}
}

func TestOnlyTheSpacesMembersSeeItsRecipes(t *testing.T) {
	sam := signedUp(t, "Sam")
	id := sam.openAddRecipe(t).formValue(t, "tid")
	sam.post("/spaces/self/recipes/new", url.Values{"tid": {id}, "title": {"Sam's dal"}}).wantAt(t, "/spaces/self/recipes/"+id)

	alex := signedUp(t, "Alex")
	for _, path := range []string{
		"/spaces/self/recipes/" + id,
		"/spaces/someone/recipes/" + id,
		"/spaces/someone/recipes/new",
		"/spaces/self/recipes/not-a-tid",
	} {
		if status, _ := alex.unfollowed(http.MethodGet, path, nil); status != http.StatusNotFound {
			t.Errorf("Alex opening %s gets %d, want 404", path, status)
		}
	}
	recipes := alex.get("/spaces/self/recipes")
	if _, order := recipeRows(t, recipes); len(order) != 0 {
		t.Errorf("Alex's Recipes lists %q, want none of Sam's", order)
	}
	recipes.wantText(t, "No recipes yet.")
	if status, _ := alex.unfollowed(http.MethodPost, "/spaces/someone/recipes/new", url.Values{"tid": {string(tid.New())}, "title": {"Dal"}}); status != http.StatusNotFound {
		t.Errorf("Alex saving into /spaces/someone gets %d, want 404", status)
	}
}

func TestShownDate(t *testing.T) {
	saved := time.Date(2026, time.December, 17, 3, 30, 0, 0, time.UTC)
	if got := shownDate(saved, time.Date(2026, time.December, 20, 0, 0, 0, 0, time.UTC)); got != "17 December" {
		t.Errorf("this year: %q, want 17 December", got)
	}
	if got := shownDate(saved, time.Date(2027, time.January, 2, 0, 0, 0, 0, time.UTC)); got != "17 December 2026" {
		t.Errorf("last year: %q, want 17 December 2026", got)
	}
}
