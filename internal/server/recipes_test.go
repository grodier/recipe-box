package server

import (
	"context"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/grodier/recipe-box/internal/account"
	"github.com/grodier/recipe-box/internal/psql/psqltest"
	"github.com/grodier/recipe-box/internal/recipe"
	"github.com/grodier/recipe-box/internal/space"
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

func (b *browser) saveRecipe(t *testing.T, key, title, link string) string {
	t.Helper()
	id := string(tid.New())
	path := "/spaces/" + key + "/recipes/" + id
	b.post("/spaces/"+key+"/recipes/new", url.Values{"tid": {id}, "title": {title}, "link": {link}}).wantAt(t, path)
	return path
}

func (b *browser) openAddRecipe(t *testing.T) page {
	t.Helper()
	recipes := b.get("/recipes")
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

// Why: a row links to its recipe's page, /spaces/<key>/recipes/<TID>; Add
// recipe's link ends in /new instead.
var recipeLink = regexp.MustCompile(`^/spaces/[^/]+/recipes/[^/]+$`)

func listed(t *testing.T, p page) []string {
	t.Helper()
	var rows []string
	for _, a := range findAll(p.doc(t), tag("a")) {
		if href := attr(a, "href"); recipeLink.MatchString(href) && !strings.HasSuffix(href, "/new") {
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
		chicken + " Chicken thighs with lemon No stars bonappetit.com not cooked yet",
		dal + " Grandma's dal No stars No link not cooked yet",
	}
	if got := listed(t, p); !slices.Equal(got, want) {
		t.Errorf("recipe links, with what a screen reader hears:\n%q\nwant, newest saved first:\n%q", got, want)
	}
	if strings.Contains(p.body, "No recipes yet") {
		t.Errorf("Recipes says there are no recipes while listing them:\n%s", p.body)
	}
}

// Why: George saves each dish in Personal and in Rodier kitchen. The
// chicken's links differ only by utm_source, so it's one dish; the dals have
// no link, so they never are.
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
	k.myChicken = b.saveRecipe(t, "self", "Chicken thighs with lemon", "https://www.bonappetit.com/recipe/lemon-chicken?utm_source=instagram")
	k.kitchenChicken = b.saveRecipe(t, key, "Lemon chicken", "https://www.bonappetit.com/recipe/lemon-chicken?utm_source=newsletter")
	k.myDal = b.saveRecipe(t, "self", "Grandma's dal", "")
	k.kitchenDal = b.saveRecipe(t, key, "Grandma's dal", "")
	return k
}

func filterLinks(t *testing.T, p page) []string {
	t.Helper()
	nav := find(p.doc(t), func(n *xhtml.Node) bool { return n.Data == "nav" && attr(n, "aria-label") == "Spaces" })
	if nav == nil {
		return nil
	}
	var links []string
	for _, a := range findAll(nav, tag("a")) {
		links = append(links, screenReaderText(a)+" "+attr(a, "href")+" "+attr(a, "aria-current"))
	}
	return links
}

func TestRecipesShowsEverySpaceWithTheSameLinkAsOneRow(t *testing.T) {
	k := newKitchen(t)

	p := k.b.get("/recipes")
	want := []string{
		k.kitchenDal + " Grandma's dal No stars No link not cooked yet Rodier kitchen",
		k.myDal + " Grandma's dal No stars No link not cooked yet Personal",
		k.myChicken + " Chicken thighs with lemon No stars bonappetit.com not cooked yet Personal · Rodier kitchen",
	}
	if got := listed(t, p); !slices.Equal(got, want) {
		t.Errorf("recipe rows, with what a screen reader hears:\n%q\nwant the chicken as one row opening Personal's, and the dals apart:\n%q", got, want)
	}
	wantFilter := []string{"All /recipes page", "Personal /recipes?space=self ", "Rodier kitchen /recipes?space=" + k.key + " "}
	if got := filterLinks(t, p); !slices.Equal(got, wantFilter) {
		t.Errorf("the Spaces filter's links, with aria-current:\n%q\nwant\n%q", got, wantFilter)
	}
	if strings.Contains(p.body, "Only you can see") {
		t.Errorf("Recipes says only you can see it while showing a shared space:\n%s", p.body)
	}
}

func TestRecipesFilteredToOneSpace(t *testing.T) {
	k := newKitchen(t)

	p := k.b.get("/recipes?space=self")
	want := []string{
		k.myDal + " Grandma's dal No stars No link not cooked yet Personal",
		k.myChicken + " Chicken thighs with lemon No stars bonappetit.com not cooked yet Personal",
	}
	if got := listed(t, p); !slices.Equal(got, want) {
		t.Errorf("rows on ?space=self:\n%q\nwant only Personal's:\n%q", got, want)
	}
	wantFilter := []string{"All /recipes ", "Personal /recipes?space=self page", "Rodier kitchen /recipes?space=" + k.key + " "}
	if got := filterLinks(t, p); !slices.Equal(got, wantFilter) {
		t.Errorf("the Spaces filter's links, with aria-current:\n%q\nwant\n%q", got, wantFilter)
	}
	p.wantText(t, "Only you can see this space.")

	p = k.b.get("/recipes?space=" + k.key)
	want = []string{
		k.kitchenDal + " Grandma's dal No stars No link not cooked yet Rodier kitchen",
		k.kitchenChicken + " Lemon chicken No stars bonappetit.com not cooked yet Rodier kitchen",
	}
	if got := listed(t, p); !slices.Equal(got, want) {
		t.Errorf("rows on ?space=<kitchen>:\n%q\nwant only the kitchen's:\n%q", got, want)
	}
	if add := find(p.doc(t), linkTo("/spaces/"+k.key+"/recipes/new")); add == nil {
		t.Errorf("filtered to the kitchen, Add recipe doesn't add to it:\n%s", p.body)
	}

	for from, to := range map[string]string{
		"/spaces/self/recipes":          "/recipes?space=self",
		"/spaces/self":                  "/recipes?space=self",
		"/spaces/" + k.key + "/recipes": "/recipes?space=" + k.key,
	} {
		if status, got := k.b.unfollowed(http.MethodGet, from, nil); status != http.StatusSeeOther || got != to {
			t.Errorf("%s answers %d to %q, want 303 to %s", from, status, got, to)
		}
	}
}

func TestRecipesInOneSpaceHasNoFilterOrLabels(t *testing.T) {
	b := signedUp(t, "Ada")
	dal := b.saveRecipe(t, "self", "Grandma's dal", "")

	p := b.get("/recipes")
	if got := filterLinks(t, p); got != nil {
		t.Errorf("Recipes offers a filter with only Personal to pick: %q", got)
	}
	if got, want := listed(t, p), []string{dal + " Grandma's dal No stars No link not cooked yet"}; !slices.Equal(got, want) {
		t.Errorf("rows: %q, want %q, without a space label", got, want)
	}
	if add := find(p.doc(t), linkTo("/spaces/self/recipes/new")); add == nil {
		t.Errorf("Add recipe doesn't add to Personal:\n%s", p.body)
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
	if back := find(find(form.doc(t), tag("main")), linkTo("/recipes")); back == nil || strings.TrimSpace(textOf(back)) != "Recipes" {
		t.Errorf("the form has no back link to Recipes:\n%s", form.body)
	}
	p := b.post("/spaces/self/recipes/new", url.Values{"tid": {id},
		"title": {"  Chicken thighs with lemon "}, "link": {" www.bonappetit.com/recipe/lemon-chicken "}})
	p.wantAt(t, "/spaces/self/recipes/"+id)
	p.wantText(t, "<title>Chicken thighs with lemon - Recipe box</title>")
	if h1 := find(p.doc(t), tag("h1")); strings.TrimSpace(textOf(h1)) != "Chicken thighs with lemon" {
		t.Errorf("heading is %q, want the title", textOf(h1))
	}
	if back := find(find(p.doc(t), tag("main")), linkTo("/recipes")); back == nil || strings.TrimSpace(textOf(back)) != "Recipes" {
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
	recipes := alex.get("/recipes")
	if rows := listed(t, recipes); len(rows) != 0 {
		t.Errorf("Alex's Recipes lists %q, want none of Sam's", rows)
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

func TestRecipeRowsOpenTheDefaultSpacesRecipeElseTheFirstListed(t *testing.T) {
	personal := space.Space{ID: "p", Key: "self", Kind: space.Personal, Name: "Personal"}
	club := space.Space{ID: "c", Key: "club", Kind: space.Shared, Name: "A club"}
	home := space.Space{ID: "h", Key: "home", Kind: space.Shared, Name: "Home"}
	spaces := []space.Space{personal, club, home}
	link := "https://example.com/dal"
	newestFirst := []recipe.Recipe{
		{SpaceID: "h", TID: "2222222222225", Title: "Home's gnocchi", Link: "https://example.com/gnocchi#print"},
		{SpaceID: "c", TID: "2222222222224", Title: "Club's gnocchi", Link: "https://example.com/gnocchi"},
		{SpaceID: "p", TID: "2222222222223", Title: "My second dal", Link: link},
		{SpaceID: "h", TID: "2222222222222", Title: "Home's dal", Link: link},
		{SpaceID: "p", TID: "222222222222a", Title: "My dal", Link: link},
	}

	var got []string
	for _, r := range recipeRows(newestFirst, spaces, "self") {
		got = append(got, r.Path+" "+r.Title+" ("+r.Spaces+")")
	}
	want := []string{
		"/spaces/club/recipes/2222222222224 Club's gnocchi (A club · Home)",
		"/spaces/self/recipes/2222222222223 My second dal (Personal · Home)",
		"/spaces/self/recipes/222222222222a My dal (Personal)",
	}
	if !slices.Equal(got, want) {
		t.Errorf("rows:\n%q\nwant the gnocchi opening the first space listed, as Personal doesn't have it, and the second dal in Personal as its own row:\n%q", got, want)
	}
}
