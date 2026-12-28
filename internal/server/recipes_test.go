package server

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"path"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/grodier/recipe-box/internal/account"
	"github.com/grodier/recipe-box/internal/cook"
	"github.com/grodier/recipe-box/internal/psql/psqltest"
	"github.com/grodier/recipe-box/internal/recipe"
	"github.com/grodier/recipe-box/internal/tid"

	xhtml "golang.org/x/net/html"
)

func signedUp(t *testing.T, name string) *browser {
	t.Helper()
	b, _ := signedUpWithID(t, name)
	return b
}

func signedUpWithID(t *testing.T, name string) (*browser, string) {
	t.Helper()
	email := newEmail(t)
	b := newBrowser(t, email)
	b.post("/signup", url.Values{"name": {name}, "email": {email}, "password": {pw}}).wantAt(t, "/recipes")
	return b, accountID(t, email)
}

func accountID(t *testing.T, email string) string {
	t.Helper()
	var id string
	err := psqltest.NewDB(t).QueryRow(`SELECT account_id FROM sign_in_methods WHERE kind = 'email' AND subject = $1`,
		account.EmailSubject(email)).Scan(&id)
	if err != nil {
		t.Fatalf("account of %s: %v", email, err)
	}
	return id
}

func (b *browser) postRecipe(t *testing.T, key, title, link string) string {
	t.Helper()
	id := string(tid.New())
	path := "/spaces/" + key + "/recipes/" + id
	b.post("/recipes/new", url.Values{"space": {key}, "tid": {id}, "title": {title}, "link": {link}}).wantAt(t, path)
	return path
}

func addRecipeLink(t *testing.T, p page) string {
	t.Helper()
	add := find(find(p.doc(t), tag("main")), func(n *xhtml.Node) bool {
		return n.Data == "a" && strings.TrimSpace(textOf(n)) == "Add recipe"
	})
	if add == nil {
		t.Fatalf("%s has no Add recipe link:\n%s", p.path, p.body)
	}
	return attr(add, "href")
}

func (b *browser) openAddRecipe(t *testing.T, recipesPath string) page {
	t.Helper()
	form := b.get(addRecipeLink(t, b.get(recipesPath)))
	form.wantAt(t, "/recipes/new")
	return form
}

func startingSpace(t *testing.T, p page) (key string, shown bool) {
	t.Helper()
	field := find(p.doc(t), func(n *xhtml.Node) bool { return n.Data == "select" && attr(n, "name") == "space" })
	if field == nil {
		in := p.input(t, "space")
		if attr(in, "type") != "hidden" {
			t.Fatalf("the space input isn't a menu or hidden:\n%s", p.body)
		}
		return attr(in, "value"), false
	}
	for _, o := range findAll(field, tag("option")) {
		for _, a := range o.Attr {
			if a.Key == "selected" {
				return attr(o, "value"), true
			}
		}
	}
	t.Fatalf("the Space field has no option selected:\n%s", p.body)
	return "", true
}

func (b *browser) addRecipe(t *testing.T, title, link string) string {
	t.Helper()
	id := b.openAddRecipe(t, "/recipes").formValue(t, "tid")
	path := "/spaces/self/recipes/" + id
	b.post("/recipes/new", url.Values{"space": {"self"}, "tid": {id}, "title": {title}, "link": {link}}).wantAt(t, path)
	return path
}

var recipeLink = regexp.MustCompile(`^/spaces/[^/]+/recipes/[2-7a-z]{13}$`)

func listed(t *testing.T, p page) []string {
	t.Helper()
	var rows []string
	for _, a := range findAll(p.doc(t), tag("a")) {
		if href := attr(a, "href"); recipeLink.MatchString(href) {
			rows = append(rows, href+" "+screenReaderText(a))
		}
	}
	return rows
}

func TestRecipesListsTheSpacesRecipesNewestFirst(t *testing.T) {
	b := signedUp(t, "George")
	dal := b.addRecipe(t, "Grandma's dal", "")
	chicken := b.addRecipe(t, "Chicken thighs with lemon", "https://www.bonappetit.com/recipe/lemon-chicken")

	p := b.get("/recipes")
	want := []string{
		chicken + " Chicken thighs with lemon not cooked yet bonappetit.com",
		dal + " Grandma's dal not cooked yet",
	}
	if got := listed(t, p); !slices.Equal(got, want) {
		t.Errorf("recipe links, with what a screen reader hears:\n%q\nwant, newest saved first:\n%q", got, want)
	}
	if strings.Contains(p.body, "No recipes yet") {
		t.Errorf("Recipes says there are no recipes while listing them:\n%s", p.body)
	}
}

type kitchen struct {
	b                                            *browser
	key                                          string
	myChicken, myDal, kitchenChicken, kitchenDal string
}

func newKitchen(t *testing.T) kitchen {
	t.Helper()
	b, george := signedUpWithID(t, "George")
	_, key := psqltest.NewSharedSpace(t, psqltest.NewDB(t), "Rodier kitchen", george)
	k := kitchen{b: b, key: key}
	k.myChicken = b.postRecipe(t, "self", "Chicken thighs with lemon", "https://www.bonappetit.com/recipe/lemon-chicken?utm_source=instagram")
	k.kitchenChicken = b.postRecipe(t, key, "Lemon chicken", "https://www.bonappetit.com/recipe/lemon-chicken?utm_source=newsletter")
	k.myDal = b.postRecipe(t, "self", "Grandma's dal", "")
	k.kitchenDal = b.postRecipe(t, key, "Grandma's dal", "")
	return k
}

func TestRecipesShowsEverySpaceWithTheSameLinkAsOneRow(t *testing.T) {
	k := newKitchen(t)

	p := k.b.get("/recipes")
	want := []string{
		k.kitchenDal + " Grandma's dal not cooked yet Rodier kitchen",
		k.myDal + " Grandma's dal not cooked yet Personal",
		k.myChicken + " Chicken thighs with lemon not cooked yet Personal · Rodier kitchen · bonappetit.com",
	}
	if got := listed(t, p); !slices.Equal(got, want) {
		t.Errorf("recipe rows, with what a screen reader hears:\n%q\nwant the chicken as one row opening Personal's, and the dals apart:\n%q", got, want)
	}
	wantMenu := []string{"All spaces /recipes page", "Personal /recipes?space=self ", "Rodier kitchen /recipes?space=" + k.key + " "}
	if got := spaceLinks(t, p); !slices.Equal(got, wantMenu) {
		t.Errorf("the space menu's links, with aria-current:\n%q\nwant\n%q", got, wantMenu)
	}
	if strings.Contains(p.body, "Only you can see") {
		t.Errorf("Recipes says only you can see it while showing a shared space:\n%s", p.body)
	}
}

func TestRecipesNarrowedToOneSpace(t *testing.T) {
	k := newKitchen(t)

	p := k.b.get("/recipes?space=self")
	want := []string{
		k.myDal + " Grandma's dal not cooked yet",
		k.myChicken + " Chicken thighs with lemon not cooked yet bonappetit.com",
	}
	if got := listed(t, p); !slices.Equal(got, want) {
		t.Errorf("rows on ?space=self:\n%q\nwant only Personal's, without space labels:\n%q", got, want)
	}
	wantMenu := []string{"All spaces /recipes ", "Personal /recipes?space=self page", "Rodier kitchen /recipes?space=" + k.key + " "}
	if got := spaceLinks(t, p); !slices.Equal(got, wantMenu) {
		t.Errorf("the space menu's links, with aria-current:\n%q\nwant\n%q", got, wantMenu)
	}
	p.wantText(t, "Only you can see this space.")

	p = k.b.get("/recipes?space=" + k.key)
	if got, want := textOf(find(p.doc(t), tag("title"))), "Recipes, Rodier kitchen - Recipe box"; got != want {
		t.Errorf("narrowed to the kitchen, the page's title is %q, want %q", got, want)
	}
	if got, want := screenReaderText(find(p.doc(t), tag("summary"))), "Space: Rodier kitchen"; got != want {
		t.Errorf("narrowed to the kitchen, the closed menu says %q, want %q", got, want)
	}
	want = []string{
		k.kitchenDal + " Grandma's dal not cooked yet",
		k.kitchenChicken + " Lemon chicken not cooked yet bonappetit.com",
	}
	if got := listed(t, p); !slices.Equal(got, want) {
		t.Errorf("rows on ?space=<kitchen>:\n%q\nwant only the kitchen's:\n%q", got, want)
	}
	if strings.Contains(p.body, "Only you can see") {
		t.Errorf("narrowed to a shared space, Recipes says only you can see it:\n%s", p.body)
	}
}

func TestRecipesInOneSpaceHasNoMenuOrLabels(t *testing.T) {
	b := signedUp(t, "Ada")
	dal := b.postRecipe(t, "self", "Grandma's dal", "")

	p := b.get("/recipes")
	if got := spaceLinks(t, p); got != nil {
		t.Errorf("Recipes offers a menu with only Personal to pick: %q", got)
	}
	if got, want := listed(t, p), []string{dal + " Grandma's dal not cooked yet"}; !slices.Equal(got, want) {
		t.Errorf("rows: %q, want %q, without a space label", got, want)
	}
}

func TestAddRecipeWithAndWithoutALink(t *testing.T) {
	b := signedUp(t, "George")
	start := time.Now().UTC()
	wantAdded := func(t *testing.T, p page, before string) {
		t.Helper()
		got := byline(t, p)
		for _, day := range []time.Time{start, time.Now().UTC()} {
			if got == before+"added by George, "+day.Format("2 January")+" not cooked yet" {
				return
			}
		}
		t.Errorf("under the title: %q, want %q", got, before+"added by George, "+start.Format("2 January")+" not cooked yet")
	}

	form := b.openAddRecipe(t, "/recipes")
	id := form.formValue(t, "tid")
	if _, err := tid.Parse(id); err != nil {
		t.Fatalf("the form's tid %q isn't a TID", id)
	}
	p := b.post("/recipes/new", url.Values{"space": {"self"}, "tid": {id},
		"title": {"  Chicken thighs with lemon "}, "link": {" www.bonappetit.com/recipe/lemon-chicken "}})
	p.wantAt(t, "/spaces/self/recipes/"+id)
	p.wantText(t, "<title>Chicken thighs with lemon - Recipe box</title>")
	if h1 := find(p.doc(t), tag("h1")); strings.TrimSpace(textOf(h1)) != "Chicken thighs with lemon" {
		t.Errorf("heading is %q, want the title", textOf(h1))
	}
	if href, text := backLink(t, p); href != "/recipes" || text != "Recipes" {
		t.Errorf("the recipe page's back link is %q to %q, want Recipes to /recipes", text, href)
	}
	wantAdded(t, p, "bonappetit.com · ")
	if site := find(p.doc(t), linkTo("https://www.bonappetit.com/recipe/lemon-chicken")); site == nil || textOf(site) != "bonappetit.com" {
		t.Errorf("the site doesn't link to https://www.bonappetit.com/recipe/lemon-chicken:\n%s", p.body)
	}
	added := find(p.doc(t), tag("time"))
	if when, err := time.Parse(time.RFC3339, attr(added, "datetime")); err != nil || time.Since(when) > time.Minute {
		t.Errorf("the added time's datetime is %q, want the exact time it was saved", attr(added, "datetime"))
	}

	form = b.openAddRecipe(t, "/recipes")
	id = form.formValue(t, "tid")
	p = b.post("/recipes/new", url.Values{"space": {"self"}, "tid": {id}, "title": {"Grandma's dal"}, "link": {""}})
	p.wantAt(t, "/spaces/self/recipes/"+id)
	wantAdded(t, p, "")

	form = b.openAddRecipe(t, "/recipes")
	id = form.formValue(t, "tid")
	longest := "example.com/" + strings.Repeat("a", 2000-len("example.com/"))
	b.post("/recipes/new", url.Values{"space": {"self"}, "tid": {id}, "title": {"Dal"}, "link": {longest}}).wantAt(t, "/spaces/self/recipes/"+id)
}

func TestAddRecipeFieldErrors(t *testing.T) {
	b := signedUp(t, "George")
	id := b.openAddRecipe(t, "/recipes").formValue(t, "tid")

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
			p := b.post("/recipes/new", url.Values{"space": {"self"}, "tid": {id}, "title": {tt.title}, "link": {tt.link}})
			if p.status != http.StatusUnprocessableEntity || p.path != "/recipes/new" {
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
	id := b.openAddRecipe(t, "/recipes").formValue(t, "tid")

	values := url.Values{"space": {"self"}, "tid": {id}, "title": {" Miso butter noodles "}, "link": {"instagram.com/p/abc"}}
	for range 2 {
		b.post("/recipes/new", values).wantAt(t, "/spaces/self/recipes/"+id)
	}

	var n int
	if err := psqltest.NewDB(t).QueryRow(`SELECT count(*) FROM recipes WHERE tid = $1`, id).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Errorf("saving the form twice made %d recipes, want 1", n)
	}
}

func TestSavingTheSameFormAgainAfterAnEditMakesOneRecipe(t *testing.T) {
	b := signedUp(t, "George")
	db := psqltest.NewDB(t)
	recipeForm := with(b.openAddRecipe(t, "/recipes").filled(t), url.Values{"title": {"Dal"}, "link": {"example.com/dal"}})
	cookForm := with(b.openLogCook(t, "/recipes").filled(t), url.Values{"title": {"Noodles"}, "link": {"example.com/noodles"}})
	b.post("/recipes/new", recipeForm).wantAt(t, "/spaces/self/recipes/"+recipeForm.Get("tid"))
	b.post("/cooks/new", cookForm).wantAt(t, "/recipes")
	psqltest.EditRecipe(t, db, tid.TID(recipeForm.Get("tid")), tid.New(), "Smoky dal")
	psqltest.EditRecipe(t, db, tid.TID(cookForm.Get("tid")), tid.New(), "Miso noodles")

	b.post("/recipes/new", recipeForm).wantAt(t, "/spaces/self/recipes/"+recipeForm.Get("tid"))
	b.post("/cooks/new", cookForm).wantAt(t, "/recipes")

	rows := listed(t, b.get("/recipes"))
	if len(rows) != 2 || !strings.Contains(rows[0], " Miso noodles cooked once ") || !strings.Contains(rows[1], " Smoky dal not cooked yet") {
		t.Errorf("Recipes lists %q, want the edited noodles and the edited dal, once each", rows)
	}
}

func TestSavingWithAnEditsTIDAsksToSaveAgain(t *testing.T) {
	b := signedUp(t, "George")
	stew := b.postRecipe(t, "self", "Stew", "")
	edit := tid.New()
	psqltest.EditRecipe(t, psqltest.NewDB(t), tid.TID(path.Base(stew)), edit, "Lamb stew")

	recipeForm := with(b.openAddRecipe(t, "/recipes").filled(t), url.Values{"title": {"Dal"}, "tid": {string(edit)}})
	again := b.post("/recipes/new", recipeForm).wantSaveAgain(t, recipeForm, "That didn't save. Please save again.")
	b.post("/recipes/new", again).wantAt(t, "/spaces/self/recipes/"+again.Get("tid"))

	cookForm := with(b.openLogCook(t, "/recipes").filled(t), url.Values{"title": {"Noodles"}, "tid": {string(edit)}})
	again = b.post("/cooks/new", cookForm).wantSaveAgain(t, cookForm, "That didn't save. Please save again.")
	b.post("/cooks/new", again).wantAt(t, "/recipes")
}

func TestReusingASavedRecipesFormForADifferentRecipeAsksBeforeSaving(t *testing.T) {
	b := signedUp(t, "George")
	for name, change := range map[string]url.Values{
		"title":       {"title": {"Miso noodles"}},
		"link":        {"link": {"example.com/other"}},
		"no link":     {"link": {""}},
		"image":       {"image": {"https://example.com/dal.jpg"}},
		"description": {"description": {"Smoky and quick."}},
	} {
		t.Run(name, func(t *testing.T) {
			first := with(b.openAddRecipe(t, "/recipes").filled(t), url.Values{"title": {"Dal"}, "link": {"example.com/dal"}})
			b.post("/recipes/new", first).wantAt(t, "/spaces/self/recipes/"+first.Get("tid"))

			second := with(first, change)
			again := b.post("/recipes/new", second).wantSaveAgain(t, second, "This form already saved a recipe, with different details. Save again to add this as another recipe.")

			b.post("/recipes/new", again).wantAt(t, "/spaces/self/recipes/"+again.Get("tid"))
			b.get("/spaces/self/recipes/"+first.Get("tid")).wantText(t, "Dal")
		})
	}
}

func TestSavingTheSameFormIntoAnotherSpaceMakesASecondRecipe(t *testing.T) {
	b := signedUp(t, "George")
	kitchen := b.newSharedSpace(t, "Rodier kitchen")
	id := b.openAddRecipe(t, "/recipes").formValue(t, "tid")

	b.post("/recipes/new", url.Values{"space": {"self"}, "tid": {id}, "title": {"Dal"}}).wantAt(t, "/spaces/self/recipes/"+id)
	b.post("/recipes/new", url.Values{"space": {kitchen}, "tid": {id}, "title": {"Dal"}}).wantAt(t, "/spaces/"+kitchen+"/recipes/"+id)
	b.get("/spaces/self/recipes/"+id).wantAt(t, "/spaces/self/recipes/"+id)
}

// Why: a personal space has one member, so only a stand-in store can hold
// another member's recipe with the TID being saved.
type someoneElsesTID struct{ RecipeStore }

func (s someoneElsesTID) Create(context.Context, recipe.Recipe) error { return recipe.ErrDuplicateTID }

func (s someoneElsesTID) GetFirstVersion(_ context.Context, spaceID string, id tid.TID) (recipe.Recipe, error) {
	return recipe.Recipe{SpaceID: spaceID, TID: id, AuthorID: "00000000-0000-0000-0000-000000000000", Title: "Theirs"}, nil
}

func TestSavingWithATIDSomeoneElseUsedAsksToSaveAgain(t *testing.T) {
	b := signedUpWith(t, browserOptions{recipes: func(s RecipeStore) RecipeStore { return someoneElsesTID{s} }})
	values := with(b.openAddRecipe(t, "/recipes").filled(t), url.Values{"title": {"Dal"}, "link": {"example.com/dal"}})
	b.post("/recipes/new", values).wantSaveAgain(t, values, "That didn't save. Please save again.")
}

func TestAddRecipeRefusesAFormWithoutATID(t *testing.T) {
	b := signedUp(t, "George")
	for _, id := range []string{"", "not-a-tid", "3jzfcijpj2z2a/../x"} {
		if status, _ := b.unfollowed(http.MethodPost, "/recipes/new", url.Values{"space": {"self"}, "tid": {id}, "title": {"Dal"}}); status != http.StatusBadRequest {
			t.Errorf("a form with tid %q answers %d, want 400", id, status)
		}
	}
}

func TestOnlyTheSpacesMembersSeeItsRecipes(t *testing.T) {
	sam := signedUp(t, "Sam")
	id := sam.openAddRecipe(t, "/recipes").formValue(t, "tid")
	sam.post("/recipes/new", url.Values{"space": {"self"}, "tid": {id}, "title": {"Sam's dal"}}).wantAt(t, "/spaces/self/recipes/"+id)

	alex := signedUp(t, "Alex")
	for _, path := range []string{
		"/spaces/self/recipes/" + id,
		"/spaces/someone/recipes/" + id,
		"/spaces/self/recipes/not-a-tid",
	} {
		if status, _ := alex.unfollowed(http.MethodGet, path, nil); status != http.StatusNotFound {
			t.Errorf("Alex opening %s gets %d, want 404", path, status)
		}
	}
	recipes := alex.get("/recipes")
	if rows := listed(t, recipes); len(rows) != 0 {
		t.Errorf("Alex's Recipes lists %q, want none of Sam's", rows)
	}
	recipes.wantText(t, "No recipes yet.")
	for _, key := range []string{"someone", "Self", ""} {
		if status, _ := alex.unfollowed(http.MethodPost, "/recipes/new", url.Values{"space": {key}, "tid": {string(tid.New())}, "title": {"Dal"}}); status != http.StatusBadRequest {
			t.Errorf("Alex saving into space %q gets %d, want 400", key, status)
		}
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

func TestRecipesOpensADishInPersonalElseTheFirstSpaceListed(t *testing.T) {
	b, george := signedUpWithID(t, "George")
	db := psqltest.NewDB(t)
	_, club := psqltest.NewSharedSpace(t, db, "A club", george)
	_, home := psqltest.NewSharedSpace(t, db, "Home", george)
	dal := "https://example.com/dal"
	b.postRecipe(t, home, "Home's first dal", dal)
	b.postRecipe(t, home, "Home's gnocchi", "https://example.com/gnocchi#print")
	clubGnocchi := b.postRecipe(t, club, "Club's gnocchi", "https://example.com/gnocchi")
	b.postRecipe(t, club, "Club's dal", dal)
	myDal := b.postRecipe(t, "self", "My dal", dal)
	b.postRecipe(t, home, "Home's dal", dal)
	mySecondDal := b.postRecipe(t, "self", "My second dal", dal)

	want := []string{
		mySecondDal + " My second dal not cooked yet Personal · A club · Home · example.com",
		myDal + " My dal not cooked yet Personal · Home · example.com",
		clubGnocchi + " Club's gnocchi not cooked yet A club · Home · example.com",
	}
	if got := listed(t, b.get("/recipes")); !slices.Equal(got, want) {
		t.Errorf("rows:\n%q\nwant the dal in every space as one row opening Personal's, each space's second dal in a second row, "+
			"and the gnocchi opening the first space listed:\n%q", got, want)
	}
}

func TestRecipesOpensADishInYourDefaultSpace(t *testing.T) {
	b := signedUp(t, "George")
	kitchen := b.newSharedSpace(t, "Rodier kitchen")
	dal := "https://example.com/dal"
	b.postRecipe(t, "self", "My dal", dal)
	kitchenDal := b.postRecipe(t, kitchen, "Kitchen dal", dal)

	want := []string{kitchenDal + " Kitchen dal not cooked yet Personal · Rodier kitchen · example.com"}
	if got := listed(t, b.get("/recipes")); !slices.Equal(got, want) {
		t.Errorf("rows:\n%q\nwant the dal opening Rodier kitchen's, George's default:\n%q", got, want)
	}
}

func TestAddRecipeSpaceStartsOnTheNarrowedSpaceElseYourDefault(t *testing.T) {
	ada := signedUp(t, "Ada")
	form := ada.openAddRecipe(t, "/recipes")
	if key, shown := startingSpace(t, form); key != "self" || shown {
		t.Errorf("in only Personal, the Space field starts on %q, shown=%v; want self, hidden", key, shown)
	}

	b := signedUp(t, "George")
	club := b.saveSpace(t, b.get("/spaces/new"), "Recipe club", false)
	kitchen := b.saveSpace(t, b.get("/spaces/new"), "Rodier kitchen", false)
	b.post("/spaces/"+kitchen+"/default", nil).wantAt(t, "/spaces/"+kitchen)

	for _, tt := range []struct{ recipes, want string }{
		{"/recipes", kitchen},
		{"/recipes?space=self", "self"},
		{"/recipes?space=" + club, club},
		{"/recipes?space=" + kitchen, kitchen},
	} {
		form := b.openAddRecipe(t, tt.recipes)
		if key, shown := startingSpace(t, form); key != tt.want || !shown {
			t.Errorf("from %s, the Space field starts on %q, shown=%v; want %q, shown", tt.recipes, key, shown, tt.want)
		}
		if got := cancelLink(t, form); got != tt.recipes {
			t.Errorf("from %s, Cancel goes to %q, want back there", tt.recipes, got)
		}
	}

	id := b.openAddRecipe(t, "/recipes").formValue(t, "tid")
	b.post("/recipes/new", url.Values{"space": {club}, "tid": {id}, "title": {"Dal"}}).wantAt(t, "/spaces/"+club+"/recipes/"+id)
	if got := listed(t, b.get("/recipes?space="+club)); len(got) != 1 {
		t.Errorf("Recipe club lists %q, want the dal saved there", got)
	}
}

func TestAddRecipeHasSaveAndCancelTogether(t *testing.T) {
	b := signedUp(t, "Ada")
	p := b.openAddRecipe(t, "/recipes")
	p.wantText(t, "<title>Add recipe - Recipe box</title>")
	if href, text := backLink(t, p); href != "/recipes" || text != "Recipes" {
		t.Errorf("the back link is %q to %q, want Recipes to /recipes", text, href)
	}
	if got := cancelLink(t, p); got != "/recipes" {
		t.Errorf("Cancel goes to %q, want Recipes", got)
	}
}

func TestAddRecipeCancelGoesBackWhereItWasOpened(t *testing.T) {
	b := signedUp(t, "George")
	kitchen := b.newSharedSpace(t, "Rodier kitchen")

	for _, tt := range []struct{ name, from, want string }{
		{"missing", "", "/recipes"},
		{"Recipes", "/recipes", "/recipes"},
		{"Recipes narrowed to Personal", "/recipes?space=self", "/recipes?space=self"},
		{"Recipes narrowed to a shared space", "/recipes?space=" + kitchen, "/recipes?space=" + kitchen},
		{"a space you're not in", "/recipes?space=someone", "/recipes"},
		{"a space with more after it", "/recipes?space=self&x=1", "/recipes"},
		{"another site", "https://example.com/recipes", "/recipes"},
		{"another site without a scheme", "//example.com/recipes", "/recipes"},
		{"a script", "javascript:alert(1)", "/recipes"},
		{"another page", "/settings", "/settings"},
		{"a recipe that doesn't exist", "/spaces/self/recipes/" + string(tid.New()), "/recipes"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			p := b.get("/recipes/new?" + url.Values{"from": {tt.from}}.Encode())
			p.wantAt(t, "/recipes/new")
			if got := cancelLink(t, p); got != tt.want {
				t.Errorf("Cancel goes to %q, want %q", got, tt.want)
			}
			if got, _ := backLink(t, p); got != tt.want {
				t.Errorf("the back link goes to %q, want %q", got, tt.want)
			}
			again := b.post("/recipes/new", url.Values{"space": {"self"}, "tid": {p.formValue(t, "tid")}, "title": {""}, "from": {p.formValue(t, "from")}})
			if again.status != http.StatusUnprocessableEntity {
				t.Fatalf("a form without a title answers %d, want 422", again.status)
			}
			if key, _ := startingSpace(t, again); key != "self" {
				t.Errorf("after a field error, the Space field is on %q, want self, the one picked", key)
			}
			if got := cancelLink(t, again); got != tt.want {
				t.Errorf("after a field error, Cancel goes to %q, want %q", got, tt.want)
			}
		})
	}
}

func TestARecipeShowsEachCooksStarsAndNotesAndItsAverage(t *testing.T) {
	george, alex, key := georgeAndAlex(t)
	dal := george.postRecipe(t, key, "Dal", "")
	george.logCook(t, george.postRecipe(t, key, "Soup", ""), url.Values{"stars": {"1"}, "note": {"Thin."}})
	may := george.logCook(t, dal, url.Values{"date": {"2025-05-02"}, "stars": {"5"}, "note": {"Best yet.\r\nReally."}})
	march := alex.logCook(t, dal, url.Values{"date": {"2025-03-12"}, "stars": {"4"}, "note": {"Too salty."}})
	alex.tapStar(t, may, 1)
	george.post(march+"/note", with(george.get(march+"/note").filled(t), url.Values{"note": {"Smells great."}})).wantAt(t, march)

	for _, tt := range []struct {
		name   string
		reader *browser
		want   []string
	}{
		{"George", george, []string{
			"Cooked 2 May 2025 You 5 stars · Alex 1 star Best yet. Really. You",
			"Cooked 12 March 2025 Alex 4 stars Smells great. You Too salty. Alex",
		}},
		{"Alex", alex, []string{
			"Cooked 2 May 2025 You 1 star · George 5 stars Best yet. Really. George",
			"Cooked 12 March 2025 You 4 stars Too salty. You Smells great. George",
		}},
	} {
		p := tt.reader.get(dal)
		if rows, _ := cooksOnRecipe(t, p); !slices.Equal(rows, tt.want) {
			t.Errorf("%s sees the cooks\n%q\nwant\n%q", tt.name, rows, tt.want)
		}
		if text, want := p.mainText(t), "Dal 3.3 stars from 3 ratings "; !strings.HasPrefix(text, want) {
			t.Errorf("%s sees %q, want it to start %q: stars of 5, 1 and 4, and none from the note without stars", tt.name, text, want)
		}
	}
}

func TestACookOnlyOnePersonRatedAndWroteAboutNamesThemOnce(t *testing.T) {
	george, alex, key := georgeAndAlex(t)
	dal := george.postRecipe(t, key, "Dal", "")
	george.logCook(t, dal, url.Values{"date": {"2025-05-02"}, "stars": {"5"}, "note": {"Best yet."}})
	march := george.logCook(t, dal, url.Values{"date": {"2025-03-12"}, "stars": {"4"}})
	alex.post(march+"/note", with(alex.get(march+"/note").filled(t), url.Values{"note": {"Too salty."}})).wantAt(t, march)

	for _, tt := range []struct {
		name   string
		reader *browser
		want   []string
	}{
		{"George", george, []string{"Cooked 2 May 2025 You 5 stars Best yet.", "Cooked 12 March 2025 You 4 stars Too salty. Alex"}},
		{"Alex", alex, []string{"Cooked 2 May 2025 George 5 stars Best yet.", "Cooked 12 March 2025 George 4 stars Too salty. You"}},
	} {
		if rows, _ := cooksOnRecipe(t, tt.reader.get(dal)); !slices.Equal(rows, tt.want) {
			t.Errorf("%s sees the cooks\n%q\nwant\n%q", tt.name, rows, tt.want)
		}
	}
}

func TestARecipeWithoutRatingsShowsNoAverage(t *testing.T) {
	b := signedUp(t, "George")
	dal := b.postRecipe(t, "self", "Dal", "")
	path := b.logCook(t, dal, url.Values{"date": {"2025-03-12"}, "note": {"Too salty."}})
	p := b.get(dal)
	if text := p.mainText(t); strings.Contains(text, "star") || strings.Contains(text, "rating") {
		t.Errorf("a recipe nobody has rated says %q, want nothing about stars", text)
	}
	if rows, _ := cooksOnRecipe(t, p); !slices.Equal(rows, []string{"Cooked 12 March 2025 Too salty. You"}) {
		t.Errorf("the cook nobody has rated says %q, want only its date and note", rows)
	}

	b.tapStar(t, path, 4)
	if text, want := b.get(dal).mainText(t), "Dal 4 stars from 1 rating "; !strings.HasPrefix(text, want) {
		t.Errorf("after one rating the recipe says %q, want it to start %q", text, want)
	}
}

func TestRecipesShowsEachRecipesAverageStars(t *testing.T) {
	george, alex, key := georgeAndAlex(t)
	noodles := george.postRecipe(t, "self", "Noodles", "")
	soup := george.postRecipe(t, key, "Soup", "")
	george.logCook(t, soup, url.Values{"date": {"2025-03-02"}, "note": {"Thin."}})
	dal := george.postRecipe(t, key, "Dal", "")
	alex.tapStar(t, george.logCook(t, dal, url.Values{"date": {"2025-03-12"}, "stars": {"5"}}), 4)

	want := []string{
		dal + " Dal cooked once · 12 March 2025 Rodier kitchen 4.5 stars",
		soup + " Soup cooked once · 2 March 2025 Rodier kitchen",
		noodles + " Noodles not cooked yet Personal",
	}
	if got := listed(t, george.get("/recipes")); !slices.Equal(got, want) {
		t.Errorf("rows:\n%q\nwant stars only on the dal, rated 5 and 4:\n%q", got, want)
	}
}

func TestARowInTwoSpacesAveragesEveryRating(t *testing.T) {
	george, alex, key := georgeAndAlex(t)
	link := "https://example.com/dal"
	mine := george.postRecipe(t, "self", "Dal", link)
	ours := george.postRecipe(t, key, "Dal", link)
	george.logCook(t, mine, url.Values{"date": {"2025-03-12"}, "stars": {"2"}})
	alex.tapStar(t, george.logCook(t, ours, url.Values{"date": {"2025-03-12"}, "stars": {"5"}}), 5)

	for _, tt := range []struct{ path, want string }{
		{"/recipes", mine + " Dal cooked twice · last 12 March 2025 Personal · Rodier kitchen · example.com 4 stars"},
		{"/recipes?space=self", mine + " Dal cooked once · 12 March 2025 example.com 2 stars"},
		{"/recipes?space=" + key, ours + " Dal cooked once · 12 March 2025 example.com 5 stars"},
	} {
		if got := listed(t, george.get(tt.path)); !slices.Equal(got, []string{tt.want}) {
			t.Errorf("%s lists %q, want %q: rated 2 in Personal, and 5 and 5 in Rodier kitchen", tt.path, got, tt.want)
		}
	}
}

func TestACookWithManyRatersShowsAnAverageAndTwoNotes(t *testing.T) {
	given := []int{1, 4, 5, 5, 4}
	george, path := cookWithOthers(t, 5, func(n int) cook.Reaction {
		r := cook.Reaction{Stars: given[n-1]}
		if n <= 2 {
			r.Note = fmt.Sprintf("Note %d.", n)
		}
		return r
	})
	george.tapStar(t, path, 5)
	george.post(path+"/note", with(george.get(path+"/note").filled(t), url.Values{"note": {"Mine."}})).wantAt(t, path)

	dal, _ := backLink(t, george.get(path))
	rows, _ := cooksOnRecipe(t, george.get(dal))
	if want := " 4 stars from 6 people Mine. You Note 1. Person 1"; len(rows) != 1 || !strings.HasSuffix(rows[0], want) {
		t.Errorf("the recipe lists %q, want one cook ending %q", rows, want)
	}
}
