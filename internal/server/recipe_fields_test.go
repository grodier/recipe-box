package server

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/grodier/recipe-box/internal/webpage"

	xhtml "golang.org/x/net/html"
)

func (p page) images(t *testing.T) []string {
	t.Helper()
	var addresses []string
	for _, img := range findAll(p.doc(t), tag("img")) {
		addresses = append(addresses, attr(img, "src"))
	}
	return addresses
}

func TestFetchDetailsFillsInTheFormAndSaves(t *testing.T) {
	var asked string
	b := signedUpWith(t, browserOptions{readPage: func(_ context.Context, link string) (webpage.Details, error) {
		asked = link
		return webpage.Details{Title: "Lemon chicken", Image: "https://img.example.com/chicken.jpg", Description: "Crisp skin, sharp sauce."}, nil
	}})
	fetched := url.Values{"title": {"Lemon chicken"}, "image": {"https://img.example.com/chicken.jpg"}, "description": {"Crisp skin, sharp sauce."}}

	for path, typed := range map[string]url.Values{
		"/recipes/new": {"link": {"bonappetit.com/lemon-chicken"}, "title": {"Chicken?"}},
		"/cooks/new":   {"link": {"bonappetit.com/lemon-chicken"}, "date": {"2025-03-12"}, "stars": {"4"}, "note": {"Doubled the garlic."}},
	} {
		t.Run(path, func(t *testing.T) {
			sent := with(b.get(path).filled(t), typed)
			p := b.post(path, with(sent, url.Values{"fetch": {""}}))
			p.wantAt(t, path)
			if want := "https://bonappetit.com/lemon-chicken"; asked != want {
				t.Errorf("read the page at %q, want %q", asked, want)
			}
			form := p.filled(t)
			if want := with(sent, fetched); !reflect.DeepEqual(form, want) {
				t.Fatalf("the form came back with %v\nwant the page's details and everything else typed: %v", form, want)
			}
			if got, want := p.images(t), fetched["image"]; !reflect.DeepEqual(got, want) {
				t.Errorf("the form shows images %q, want %q", got, want)
			}

			b.post(path, with(form, url.Values{"title": {"Our lemon chicken"}}))
			recipes := b.get("/recipes")
			row := find(recipes.doc(t), linkTo("/spaces/self/recipes/"+form.Get("tid")))
			if row == nil || !strings.Contains(textOf(row), "Our lemon chicken") {
				t.Fatalf("Recipes has no row for the recipe, with its title as edited:\n%s", recipes.body)
			}
			if img := find(row, tag("img")); img == nil || attr(img, "src") != "https://img.example.com/chicken.jpg" {
				t.Errorf("the recipe's row doesn't show its image:\n%s", recipes.body)
			}
			page := b.get(attr(row, "href"))
			if got, want := page.images(t), fetched["image"]; !reflect.DeepEqual(got, want) {
				t.Errorf("the recipe's page shows images %q, want %q", got, want)
			}
			page.wantText(t, "Crisp skin, sharp sauce.")
		})
	}
}

func TestFetchDetailsKeepsWhatYouTypedWhenThePageCantBeRead(t *testing.T) {
	b := signedUpWith(t, browserOptions{readPage: func(context.Context, string) (webpage.Details, error) {
		return webpage.Details{}, errors.New("403 Forbidden")
	}})
	for path, typed := range map[string]url.Values{
		"/recipes/new": {"link": {"instagram.com/p/abc"}, "title": {"Miso noodles"}},
		"/cooks/new":   {"link": {"instagram.com/p/abc"}, "title": {"Miso noodles"}, "date": {"2025-03-12"}, "stars": {"4"}, "note": {"Doubled the miso."}},
	} {
		t.Run(path, func(t *testing.T) {
			sent := with(b.get(path).filled(t), typed)
			p := b.post(path, with(sent, url.Values{"fetch": {""}}))
			if p.status != http.StatusUnprocessableEntity {
				t.Errorf("answered %d, want the form again with 422", p.status)
			}
			p.wantText(t, "Couldn't read that page. Type a title.")
			if form := p.filled(t); !reflect.DeepEqual(form, sent) {
				t.Errorf("the form came back with %v\nwant what was typed: %v", form, sent)
			}
		})
	}
}

func TestFetchDetailsRefusesAPageOnThisMachine(t *testing.T) {
	asked := false
	local := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		asked = true
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte("<title>Secret</title>"))
	}))
	defer local.Close()

	b := signedUp(t, "George")
	p := b.post("/recipes/new", with(b.get("/recipes/new").filled(t), url.Values{"link": {local.URL}, "fetch": {""}}))
	p.wantText(t, "Couldn't read that page. Type a title.")
	if asked || p.formValue(t, "title") != "" {
		t.Errorf("the page on localhost was read: requested %v, title %q", asked, p.formValue(t, "title"))
	}
}

func TestFetchDetailsCantUseAPageWithoutATitle(t *testing.T) {
	b := signedUpWith(t, browserOptions{readPage: func(context.Context, string) (webpage.Details, error) {
		return webpage.Details{Image: "https://img.example.com/logo.jpg"}, nil
	}})
	sent := with(b.get("/recipes/new").filled(t), url.Values{"link": {"example.com/dal"}, "description": {"Smoky and quick."}})
	p := b.post("/recipes/new", with(sent, url.Values{"fetch": {""}}))
	p.wantText(t, "Couldn't read that page. Type a title.")
	if form := p.filled(t); !reflect.DeepEqual(form, sent) {
		t.Errorf("the form came back with %v\nwant what was typed: %v", form, sent)
	}
}

func TestFetchDetailsNeedsALink(t *testing.T) {
	b := signedUpWith(t, browserOptions{readPage: func(context.Context, string) (webpage.Details, error) {
		t.Error("read a page without a link to it")
		return webpage.Details{}, nil
	}})
	for link, want := range map[string]string{
		"":              "Paste the link to the recipe first.",
		"Grandma's dal": "That isn't a web address. Paste the link to the recipe.",
	} {
		p := b.post("/recipes/new", with(b.get("/recipes/new").filled(t), url.Values{"link": {link}, "fetch": {""}}))
		if got := p.fieldError(t, "link"); got != want {
			t.Errorf("fetching %q: link error %q, want %q", link, got, want)
		}
	}
}

func TestFetchDetailsCutsTextTooLongToSave(t *testing.T) {
	b := signedUpWith(t, browserOptions{readPage: func(context.Context, string) (webpage.Details, error) {
		return webpage.Details{Title: strings.Repeat("é", 300), Description: strings.Repeat("é", 3000)}, nil
	}})
	form := b.post("/recipes/new", with(b.get("/recipes/new").filled(t), url.Values{"link": {"example.com/dal"}, "fetch": {""}})).filled(t)
	if got, want := form.Get("title"), strings.Repeat("é", 199)+"…"; got != want {
		t.Errorf("title = %q, want 199 characters and an ellipsis", got)
	}
	b.post("/recipes/new", form).wantAt(t, "/spaces/self/recipes/"+form.Get("tid"))
}

func TestFetchDetailsDropsAnImageThatCouldntBeSaved(t *testing.T) {
	var image string
	b := signedUpWith(t, browserOptions{readPage: func(context.Context, string) (webpage.Details, error) {
		return webpage.Details{Title: "Dal", Image: image}, nil
	}})
	for _, image = range []string{"https://example.com/" + strings.Repeat("a", 70_000), "http://cdn/dal.jpg"} {
		form := b.post("/recipes/new", with(b.get("/recipes/new").filled(t), url.Values{"link": {"example.com/dal"}, "fetch": {""}})).filled(t)
		b.post("/recipes/new", form).wantAt(t, "/spaces/self/recipes/"+form.Get("tid"))
	}
}

func TestFetchDetailsKeepsAnImageAndDescriptionThePageDoesntHave(t *testing.T) {
	b := signedUpWith(t, browserOptions{readPage: func(context.Context, string) (webpage.Details, error) {
		return webpage.Details{Title: "Dal"}, nil
	}})
	sent := with(b.get("/recipes/new").filled(t), url.Values{
		"link": {"example.com/dal"}, "image": {"https://img.example.com/dal.jpg"}, "description": {"Smoky and quick."},
	})
	form := b.post("/recipes/new", with(sent, url.Values{"fetch": {""}})).filled(t)
	if want := with(sent, url.Values{"title": {"Dal"}}); !reflect.DeepEqual(form, want) {
		t.Errorf("the form came back with %v\nwant the page's title and what was typed: %v", form, want)
	}
}

func TestAnImageAndDescriptionCanBeTypedWithoutFetching(t *testing.T) {
	b := signedUp(t, "George")
	for _, path := range []string{"/recipes/new", "/cooks/new"} {
		form := b.get(path).filled(t)
		for _, field := range []string{"link", "title", "ingredients", "steps", "description", "image"} {
			if !form.Has(field) {
				t.Errorf("%s has no %s field before anything is fetched", path, field)
			}
		}
		b.post(path, with(form, url.Values{
			"title": {"Grandma's dal"}, "image": {"https://img.example.com/dal.jpg"}, "description": {"Smoky and quick."},
		}))
		page := b.get("/spaces/self/recipes/" + form.Get("tid"))
		page.wantText(t, "Smoky and quick.")
		if got, want := page.images(t), []string{"https://img.example.com/dal.jpg"}; !reflect.DeepEqual(got, want) {
			t.Errorf("the recipe's page shows images %q, want %q", got, want)
		}
	}
}

func TestALongDescriptionIsRefusedAndKept(t *testing.T) {
	b := signedUp(t, "George")
	long := strings.Repeat("a", 1440)
	for _, path := range []string{"/recipes/new", "/cooks/new"} {
		sent := with(b.get(path).filled(t), url.Values{"title": {"Dal"}, "description": {long}})
		p := b.post(path, sent)
		if p.status != http.StatusUnprocessableEntity {
			t.Fatalf("%s landed on %s with %d, want the form again with 422", path, p.path, p.status)
		}
		if got, want := p.fieldError(t, "description"), "1,440 characters. Make it 1,000 or fewer."; got != want {
			t.Errorf("%s: description error = %q, want %q", path, got, want)
		}
		if form := p.filled(t); !reflect.DeepEqual(form, sent) {
			t.Errorf("%s: the form came back with %v\nwant what was sent: %v", path, form, sent)
		}
	}
}

func TestBigBoxesDontCutOffPastedText(t *testing.T) {
	b := signedUp(t, "George")
	recipe := b.postRecipe(t, "self", "Dal", "")
	cook := b.logCook(t, recipe, nil)
	for _, path := range []string{"/recipes/new", "/cooks/new", recipe + "/edit", cook + "/note", cook + "/edit"} {
		boxes := findAll(b.get(path).doc(t), tag("textarea"))
		if len(boxes) == 0 {
			t.Errorf("%s has no big boxes", path)
		}
		for _, box := range boxes {
			if has(box, "maxlength") {
				t.Errorf("%s: %s has a maxlength, so the browser drops the end of a long paste without saying so", path, attr(box, "name"))
			}
		}
	}
}

func TestTextAtTheLimitWithLineBreaksSaves(t *testing.T) {
	b := signedUp(t, "George")
	atLimit := func(n int) string { return strings.Repeat("a\r\n", n/2-1) + "éé" }
	description, note := atLimit(1000), atLimit(2000)

	form := with(b.get("/cooks/new").filled(t), url.Values{"title": {"Dal"}, "description": {description}, "note": {note}})
	b.post("/cooks/new", form).wantAt(t, "/recipes")
	b.get("/spaces/self/recipes/"+form.Get("tid")).wantText(t, description)
	cook := "/spaces/self/cooks/" + form.Get("tid")
	noteValues := b.get(cook + "/note").filled(t)
	if got := noteValues.Get("note"); got != note {
		t.Errorf("the note saved as %q, want it whole", got)
	}
	b.post(cook+"/note", with(noteValues, url.Values{"note": {"b" + note[1:]}})).wantAt(t, cook)

	over := b.post(cook+"/note", with(noteValues, url.Values{"note": {note + "é"}}))
	if got, want := over.fieldError(t, "note"), "2,001 characters. Make it 2,000 or fewer. Empty it to remove it."; got != want {
		t.Errorf("one character over: note error = %q, want %q", got, want)
	}

	form = with(b.get("/recipes/new").filled(t), url.Values{"title": {"Dal"}, "description": {description}})
	saved := b.post("/recipes/new", form)
	saved.wantAt(t, "/spaces/self/recipes/"+form.Get("tid"))
	saved.wantText(t, description)
}

func linesUnder(t *testing.T, p page, heading, list string) []string {
	t.Helper()
	n := elementAfter(t, p, heading)
	if n == nil || n.Data != list {
		t.Fatalf("%s has no <%s> under %s:\n%s", p.path, list, heading, p.body)
	}
	var lines []string
	for _, item := range findAll(n, tag("li")) {
		lines = append(lines, textOf(item))
	}
	return lines
}

func sections(t *testing.T, p page) []string {
	t.Helper()
	var headings []string
	for _, h := range findAll(p.doc(t), tag("h2")) {
		headings = append(headings, textOf(h))
	}
	return headings
}

func TestARecipeShowsItsIngredientsThenNumberedStepsThenItsCooks(t *testing.T) {
	b := signedUp(t, "George")
	typed := url.Values{
		"title":       {"Grandma's dal"},
		"ingredients": {"200 g red lentils\r\n\r\n  1 onion, <sliced> \r\n½ tsp turmeric\r\n"},
		"steps":       {"Boil the lentils.\r\nFry the onion."},
	}
	edited := b.postRecipe(t, "self", "Dal", "")
	b.editRecipe(t, edited, typed)
	added := with(b.get("/recipes/new").filled(t), typed)
	b.post("/recipes/new", added)
	logged := with(b.get("/cooks/new").filled(t), typed)
	b.post("/cooks/new", logged)

	for _, recipe := range []string{edited, "/spaces/self/recipes/" + added.Get("tid"), "/spaces/self/recipes/" + logged.Get("tid")} {
		b.logCook(t, recipe, nil)
		p := b.get(recipe)
		if got, want := sections(t, p), []string{"Ingredients", "Steps", "Cooks"}; !slices.Equal(got, want) {
			t.Fatalf("the recipe's sections are %q, want %q", got, want)
		}
		if got, want := linesUnder(t, p, "Ingredients", "ul"), []string{"200 g red lentils", "1 onion, <sliced>", "½ tsp turmeric"}; !slices.Equal(got, want) {
			t.Errorf("ingredients = %q, want %q", got, want)
		}
		if got, want := linesUnder(t, p, "Steps", "ol"), []string{"Boil the lentils.", "Fry the onion."}; !slices.Equal(got, want) {
			t.Errorf("steps = %q, want %q", got, want)
		}
		jump := find(p.doc(t), func(n *xhtml.Node) bool { return n.Data == "a" && strings.HasPrefix(textOf(n), "cooked ") })
		if jump == nil {
			t.Fatalf("how often it was cooked isn't a link:\n%s", p.body)
		}
		if cooks := find(p.doc(t), hasID(strings.TrimPrefix(attr(jump, "href"), "#"))); cooks == nil || textOf(cooks) != "Cooks" {
			t.Errorf("%q goes to %q, want the Cooks heading", textOf(jump), attr(jump, "href"))
		}
	}
}

func TestPastedTextIsTidiedAndItsHeadingsStartTheStepNumbersAgain(t *testing.T) {
	b := signedUp(t, "George")
	dal := b.postRecipe(t, "self", "Dal", "")
	p := b.editRecipe(t, dal, url.Values{
		"ingredients": {"▢ 200 g red lentils\r\n\r\nFor the <tadka>:\r\n▢ 1 onion"},
		"steps":       {"Step 1\r\nBoil the lentils.\r\n2. Mash them.\r\n3. For the tadka:\r\n4. Fry the onion."},
	})
	if got, want := recipeLines(t, p), []string{
		"h2 Ingredients", "ul 200 g red lentils", "h3 For the <tadka>", "ul 1 onion",
		"h2 Steps", "ol Boil the lentils. | Mash them.", "h3 For the tadka", "ol Fry the onion.",
	}; !slices.Equal(got, want) {
		t.Errorf("the recipe's page reads\n%q\nwant\n%q", got, want)
	}

	form := b.get(dal + "/edit").filled(t)
	if got, want := form.Get("ingredients"), "200 g red lentils\r\nFor the <tadka>:\r\n1 onion"; got != want {
		t.Errorf("the ingredients box has %q, want %q", got, want)
	}
	if got, want := form.Get("steps"), "Boil the lentils.\r\nMash them.\r\nFor the tadka:\r\nFry the onion."; got != want {
		t.Errorf("the steps box has %q, want %q", got, want)
	}
	b.post(dal+"/edit", form).wantAt(t, dal)
	if n := versionCount(t, dal); n != 2 {
		t.Errorf("saving the tidied text again left %d versions, want 2: the first and the paste", n)
	}
}

func recipeLines(t *testing.T, p page) []string {
	t.Helper()
	var read []string
	for _, n := range findAll(find(p.doc(t), tag("main")), func(n *xhtml.Node) bool {
		return slices.Contains([]string{"h2", "h3", "ul", "ol"}, n.Data)
	}) {
		text := textOf(n)
		if n.Data == "ul" || n.Data == "ol" {
			var items []string
			for _, item := range findAll(n, tag("li")) {
				items = append(items, textOf(item))
			}
			text = strings.Join(items, " | ")
		}
		read = append(read, n.Data+" "+text)
	}
	return read
}

func TestARecipeWithoutIngredientsOrStepsHasNoSectionsForThem(t *testing.T) {
	b := signedUp(t, "George")
	dal := b.postRecipe(t, "self", "Dal", "")
	if got := sections(t, b.get(dal)); len(got) != 0 {
		t.Errorf("a recipe with only a title has sections %q, want none", got)
	}
	if got := sections(t, b.editRecipe(t, dal, url.Values{"ingredients": {" \r\n "}, "steps": {"Boil."}})); !slices.Equal(got, []string{"Steps"}) {
		t.Errorf("a recipe with only steps has sections %q, want Steps", got)
	}
}

func TestTheLongestIngredientsAndStepsSaveTogetherInAnyLanguage(t *testing.T) {
	b := signedUp(t, "George")
	// Why: a lemon is 4 bytes, sent as 12, the most a character can take.
	lemons := func(n int) string { return strings.Repeat("🍋", n) }
	ingredients, steps := lemons(4999)+"\r\n"+lemons(5000), lemons(9999)+"\r\n"+lemons(10_000)
	longestLink := "example.com/" + lemons(2000-len("example.com/"))
	for path, note := range map[string]url.Values{
		"/recipes/new": nil,
		"/cooks/new":   {"note": {lemons(2000)}},
		b.postRecipe(t, "self", "Dal", "") + "/edit": nil,
	} {
		sent := with(with(b.get(path).filled(t), note), url.Values{
			"title": {lemons(200)}, "link": {longestLink}, "image": {longestLink}, "description": {lemons(1000)},
			"ingredients": {ingredients}, "steps": {steps},
		})
		for field, over := range map[string]struct{ text, message string }{
			"ingredients": {ingredients + "é", "10,001 characters. Make it 10,000 or fewer."},
			"steps":       {steps + "é", "20,001 characters. Make it 20,000 or fewer."},
		} {
			tooLong := with(sent, url.Values{field: {over.text}})
			p := b.post(path, tooLong)
			if got := p.fieldError(t, field); p.status != http.StatusUnprocessableEntity || got != over.message {
				t.Errorf("%s with one character too many in %s: %d %q, want 422 %q", path, field, p.status, got, over.message)
			}
			if !reflect.DeepEqual(p.filled(t), tooLong) {
				t.Errorf("%s with one character too many in %s didn't keep everything typed", path, field)
			}
		}

		recipe := strings.TrimSuffix(path, "/edit")
		if sent.Has("tid") {
			recipe = "/spaces/self/recipes/" + sent.Get("tid")
		}
		if p := b.post(path, sent); p.status != http.StatusOK {
			t.Fatalf("%s with the longest text answers %d, want it saved", path, p.status)
		}
		form := b.get(recipe + "/edit").filled(t)
		if form.Get("ingredients") != ingredients || form.Get("steps") != steps {
			t.Errorf("%s: the ingredients or steps didn't save whole", path)
		}
	}
}

func TestEnterSavesInsteadOfFetching(t *testing.T) {
	b := signedUp(t, "George")
	for _, path := range []string{"/recipes/new", "/cooks/new", b.postRecipe(t, "self", "Dal", "") + "/edit"} {
		form := find(find(b.get(path).doc(t), tag("main")), tag("form"))
		first := find(form, func(n *xhtml.Node) bool { return n.Data == "button" && attr(n, "type") == "submit" })
		if attr(first, "name") == "fetch" {
			t.Errorf("Enter on %s presses Fetch details, the form's first submit button", path)
		}
	}
}
