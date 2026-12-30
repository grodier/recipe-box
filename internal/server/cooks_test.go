package server

import (
	"context"
	"maps"
	"net/http"
	"net/url"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/grodier/recipe-box/internal/cook"
	"github.com/grodier/recipe-box/internal/recipe"
	"github.com/grodier/recipe-box/internal/tid"

	xhtml "golang.org/x/net/html"
)

func logCookLink(t *testing.T, p page) string {
	t.Helper()
	link := find(topBar(t, p), func(n *xhtml.Node) bool { return n.Data == "a" && attr(n, "aria-label") == "Log a cook" })
	if link == nil {
		return ""
	}
	return attr(link, "href")
}

func (b *browser) openLogCook(t *testing.T, from string) page {
	t.Helper()
	link := logCookLink(t, b.get(from))
	if link == "" {
		t.Fatalf("%s has no Log a cook in the top bar", from)
	}
	form := b.get(link)
	form.wantAt(t, "/cooks/new")
	return form
}

// Why: browsers send every line break as \r\n.
var crlf = strings.NewReplacer("\r\n", "\r\n", "\n", "\r\n")

func (p page) filled(t *testing.T) url.Values {
	t.Helper()
	values := url.Values{}
	form := find(find(p.doc(t), tag("main")), tag("form"))
	for _, n := range findAll(form, func(n *xhtml.Node) bool { return attr(n, "name") != "" && n.Data != "button" }) {
		name := attr(n, "name")
		switch {
		case (attr(n, "type") == "radio" || attr(n, "type") == "checkbox") && !has(n, "checked"):
		case n.Data == "textarea":
			values.Add(name, crlf.Replace(textOf(n)))
		case n.Data == "select":
			options := findAll(n, tag("option"))
			chosen := options[0]
			for _, o := range options {
				if has(o, "selected") {
					chosen = o
				}
			}
			values.Add(name, attr(chosen, "value"))
		default:
			values.Add(name, crlf.Replace(attr(n, "value")))
		}
	}
	return values
}

func with(values url.Values, changes url.Values) url.Values {
	values = maps.Clone(values)
	maps.Copy(values, changes)
	return values
}

func (p page) wantSaveAgain(t *testing.T, sent url.Values, message string) url.Values {
	t.Helper()
	if p.status != http.StatusConflict {
		t.Fatalf("landed on %s with %d, want the form again with 409", p.path, p.status)
	}
	p.wantText(t, message)
	again := p.filled(t)
	if _, err := tid.Parse(again.Get("tid")); err != nil || again.Get("tid") == sent.Get("tid") {
		t.Errorf("the form came back with tid %q, want a fresh one", again.Get("tid"))
	}
	if want := with(sent, url.Values{"tid": again["tid"]}); !reflect.DeepEqual(again, want) {
		t.Errorf("the form came back with %v, want what was typed: %v", again, want)
	}
	return again
}

func savedCookLink(t *testing.T, p page) string {
	t.Helper()
	message := find(p.doc(t), func(n *xhtml.Node) bool {
		return attr(n, "role") == "status" && strings.HasPrefix(textOf(n), "Cook saved.")
	})
	if message == nil {
		return ""
	}
	return attr(find(message, tag("a")), "href")
}

func menu(t *testing.T, p page, name string) []string {
	t.Helper()
	field := find(p.doc(t), func(n *xhtml.Node) bool { return n.Data == "select" && attr(n, "name") == name })
	if field == nil {
		return nil
	}
	var options []string
	for _, o := range findAll(field, tag("option")) {
		options = append(options, screenReaderText(o))
	}
	return options
}

func cooksOnRecipe(t *testing.T, p page) (rows, links []string) {
	t.Helper()
	list := listAfter(t, p, "Cooks")
	if list == nil {
		return nil, nil
	}
	for _, a := range findAll(list, tag("a")) {
		rows, links = append(rows, screenReaderText(a)), append(links, attr(a, "href"))
	}
	return rows, links
}

func signedUpWithKitchen(t *testing.T) (b *browser, key string) {
	t.Helper()
	b = signedUp(t, "George")
	return b, b.saveSpace(t, b.get("/spaces/new"), "Rodier kitchen", false)
}

func TestLogACookFromARecipesPage(t *testing.T) {
	b, kitchen := signedUpWithKitchen(t)
	chicken := b.postRecipe(t, kitchen, "Chicken thighs with lemon", "")

	form := b.openLogCook(t, chicken)
	if got := menu(t, form, "recipe"); got != nil {
		t.Errorf("from a recipe's page the form offers other recipes: %q", got)
	}
	if got := menu(t, form, "space"); got != nil {
		t.Errorf("from a recipe's page the form offers other spaces: %q", got)
	}
	if text := form.mainText(t); !strings.HasPrefix(text, "Log a cook Recipe Chicken thighs with lemon Space Rodier kitchen Date") {
		t.Errorf("the form shows %q, want the recipe and its space as fixed text", text)
	}
	if href, text := backLink(t, form); href != chicken || text != "Chicken thighs with lemon" {
		t.Errorf("the form's back link is %q to %q, want the recipe", text, href)
	}
	if got := cancelLink(t, form); got != chicken {
		t.Errorf("Cancel goes to %q, want the recipe %q", got, chicken)
	}
	values := form.filled(t)
	saved := b.post("/cooks/new", with(values, url.Values{
		"date": {"2025-03-12"}, "note": {" Used thighs.\r\nDoubled garlic. "}}))
	saved.wantAt(t, chicken)
	rows, links := cooksOnRecipe(t, saved)
	if want := []string{"Cooked 12 March 2025 Used thighs. Doubled garlic. You"}; !slices.Equal(rows, want) {
		t.Fatalf("the recipe lists cooks %q, want %q", rows, want)
	}
	if text := saved.mainText(t); !strings.Contains(text, " cooked once · 12 March 2025 Cooks ") {
		t.Errorf("the recipe's page says %q, want how often and when it was last cooked", text)
	}
	if want := "/spaces/" + kitchen + "/cooks/" + values.Get("tid"); links[0] != want {
		t.Errorf("the cook links to %q, want %q", links[0], want)
	}

	p := b.get(links[0])
	p.wantAt(t, links[0])
	if got, want := p.mainText(t), "Wednesday 12 March 2025 Chicken thighs with lemon · Rodier kitchen 1 star 2 stars 3 stars 4 stars 5 stars Tap to rate Notes Used thighs. Doubled garlic. George (you)"; got != want {
		t.Errorf("the cook's page says %q, want %q", got, want)
	}
	p.wantText(t, "Used thighs.\r\nDoubled garlic.")
}

func TestACookOpenedFromItsRecipeGoesBackToItAndItsDateOpensTheCalendar(t *testing.T) {
	b, kitchen := signedUpWithKitchen(t)
	chicken := b.postRecipe(t, kitchen, "Chicken thighs with lemon", "")
	recipePage := b.post("/cooks/new", with(b.openLogCook(t, chicken).filled(t), url.Values{"date": {"2025-03-12"}}))
	_, links := cooksOnRecipe(t, recipePage)
	if len(links) != 1 {
		t.Fatalf("the recipe lists %d cooks, want 1", len(links))
	}

	p := b.get(links[0])
	p.wantBars(t, "Recipes", "true", "")
	if href, text := backLink(t, p); href != chicken || text != "Chicken thighs with lemon" {
		t.Errorf("the cook's back link is %q to %q, want the recipe in Rodier kitchen, %q", text, href, chicken)
	}
	if links := findAll(p.doc(t), linkTo(chicken)); len(links) != 1 {
		t.Errorf("the cook links to its recipe %d times, want only the back link", len(links))
	}
	if got := mainLink(t, p, "Wednesday 12 March 2025"); got != "/calendar?day=2025-03-12" {
		t.Errorf("the date links to %q, want its day on the calendar", got)
	}
	if got := notes(t, p); got != "Add a note" {
		t.Errorf("a cook with no notes says %q, want only an offer to add one", got)
	}
}

func TestLogACookWithANewRecipe(t *testing.T) {
	b := signedUp(t, "Ada")
	form := b.openLogCook(t, "/recipes")
	if got, want := menu(t, form, "recipe"), []string{"A new recipe…"}; !slices.Equal(got, want) {
		t.Errorf("the recipe menu offers %q, want %q", got, want)
	}
	if got := menu(t, form, "space"); got != nil {
		t.Errorf("in only Personal, the form asks for a space: %q", got)
	}
	b.post("/cooks/new", with(form.filled(t), url.Values{"title": {" Grandma's dal "}, "link": {"example.com/dal"}, "date": {"2025-03-12"}})).wantAt(t, "/recipes")

	rows := listed(t, b.get("/recipes"))
	if len(rows) != 1 || !strings.HasSuffix(rows[0], " Grandma's dal cooked once · 12 March 2025 example.com") {
		t.Fatalf("Recipes lists %q, want the new recipe, cooked once", rows)
	}
	dal, _, _ := strings.Cut(rows[0], " ")
	if got, _ := cooksOnRecipe(t, b.get(dal)); !slices.Equal(got, []string{"Cooked 12 March 2025"}) {
		t.Errorf("the new recipe lists cooks %q", got)
	}
}

func TestSavingTheSameCookFormTwiceMakesOneCookAndOneRecipe(t *testing.T) {
	b := signedUp(t, "George")
	values := with(b.openLogCook(t, "/recipes").filled(t), url.Values{
		"title": {" Dal "}, "link": {"example.com/dal"}, "stars": {"4"}, "note": {" Used red lentils.\r\nToo salty. "}})
	for range 2 {
		p := b.post("/cooks/new", values)
		p.wantAt(t, "/recipes")
		b.get(savedCookLink(t, p)).wantAt(t, "/spaces/self/cooks/"+values.Get("tid"))
	}
	if rows := listed(t, b.get("/recipes")); len(rows) != 1 || !strings.Contains(rows[0], " Dal cooked once · ") {
		t.Errorf("saving the form twice leaves %q on Recipes, want one dal, cooked once", rows)
	}
}

func TestSavingTheSameCookOfAPickedRecipeTwiceMakesOneCook(t *testing.T) {
	b := signedUp(t, "George")
	dal := b.postRecipe(t, "self", "Dal", "")
	values := with(b.openLogCook(t, dal).filled(t), url.Values{"date": {"2025-03-12"}})
	for range 2 {
		p := b.post("/cooks/new", values)
		p.wantAt(t, dal)
		if rows, _ := cooksOnRecipe(t, p); len(rows) != 1 {
			t.Errorf("the recipe lists cooks %q, want one", rows)
		}
	}
}

func TestReusingASavedCooksFormForADifferentCookAsksBeforeSaving(t *testing.T) {
	b := signedUp(t, "George")
	soup := strings.TrimPrefix(b.postRecipe(t, "self", "Soup", ""), "/spaces/self/recipes/")
	for name, change := range map[string]url.Values{
		"title":         {"title": {"Noodles"}},
		"link":          {"link": {"example.com/other"}},
		"no link":       {"link": {""}},
		"picked recipe": {"recipe": {soup}},
		"date":          {"date": {"2025-03-13"}},
		"stars":         {"stars": {"5"}},
		"no stars":      {"stars": {"0"}},
		"note":          {"note": {"Just right."}},
		"no note":       {"note": {""}},
	} {
		t.Run(name, func(t *testing.T) {
			first := with(b.openLogCook(t, "/recipes").filled(t), url.Values{
				"title": {"Dal"}, "link": {"example.com/dal"}, "date": {"2025-03-12"}, "stars": {"4"}, "note": {"Too salty."}})
			b.post("/cooks/new", first).wantAt(t, "/recipes")

			second := with(first, change)
			back := second
			if !change.Has("title") && !change.Has("link") && !change.Has("recipe") {
				back = with(second, url.Values{"recipe": first["tid"], "title": {""}, "link": {""}})
			}
			again := b.post("/cooks/new", second).wantSaveAgain(t, back, "This form already saved a cook, with different details. Save again to log this as another cook.")

			saved := b.post("/cooks/new", again)
			saved.wantAt(t, "/recipes")
			b.get(savedCookLink(t, saved)).wantAt(t, "/spaces/self/cooks/"+again.Get("tid"))
			b.get("/spaces/self/cooks/"+first.Get("tid")).wantText(t, "Too salty.")
		})
	}
}

func TestReusingASavedCooksFormForAnotherDayKeepsOneRecipe(t *testing.T) {
	b := signedUp(t, "George")
	first := with(b.openLogCook(t, "/recipes").filled(t), url.Values{"title": {"Dal"}, "date": {"2025-03-12"}})
	b.post("/cooks/new", first).wantAt(t, "/recipes")

	again := b.post("/cooks/new", with(first, url.Values{"date": {"2025-03-13"}})).filled(t)
	b.post("/cooks/new", again).wantAt(t, "/recipes")

	if rows := listed(t, b.get("/recipes")); len(rows) != 1 {
		t.Errorf("Recipes lists %q, want one dal", rows)
	}
	if rows, _ := cooksOnRecipe(t, b.get("/spaces/self/recipes/"+first.Get("tid"))); len(rows) != 2 {
		t.Errorf("the recipe lists cooks %q, want both days", rows)
	}
}

func TestResendingACookFormAfterChangingTheCookAsksBeforeSaving(t *testing.T) {
	b := signedUp(t, "George")
	values := with(b.openLogCook(t, "/recipes").filled(t), url.Values{"title": {"Dal"}})
	b.post("/cooks/new", values).wantAt(t, "/recipes")
	cookPath := "/spaces/self/cooks/" + values.Get("tid")
	b.post(cookPath+"/stars", url.Values{"stars": {"5"}}).wantAt(t, cookPath)

	if p := b.post("/cooks/new", values); p.status != http.StatusConflict {
		t.Errorf("landed on %s with %d, want the form again with 409", p.path, p.status)
	}
	if rows := listed(t, b.get("/recipes")); len(rows) != 1 || !strings.HasSuffix(rows[0], " 5 stars") {
		t.Errorf("Recipes lists %q, want one dal, still with 5 stars", rows)
	}
}

func TestPickingARecipeIgnoresWhatWasTypedForANewOne(t *testing.T) {
	b := signedUp(t, "George")
	dal := b.postRecipe(t, "self", "Dal", "")
	form := b.openLogCook(t, "/recipes?space=self")
	if got, want := menu(t, form, "recipe"), []string{"A new recipe…", "Dal"}; !slices.Equal(got, want) {
		t.Fatalf("the recipe menu offers %q, want %q", got, want)
	}
	id := strings.TrimPrefix(dal, "/spaces/self/recipes/")
	b.post("/cooks/new", with(form.filled(t), url.Values{"recipe": {id}, "title": {"Chick"}, "link": {"not a link"}})).wantAt(t, "/recipes")
	if rows := listed(t, b.get("/recipes")); len(rows) != 1 || !strings.Contains(rows[0], "cooked once") {
		t.Errorf("Recipes lists %q, want only the dal, cooked once", rows)
	}
}

func TestChangingSpaceShowsItsRecipesBeforeSaving(t *testing.T) {
	b, kitchen := signedUpWithKitchen(t)
	b.postRecipe(t, "self", "My dal", "")
	b.postRecipe(t, kitchen, "Kitchen noodles", "")

	form := b.openLogCook(t, "/recipes")
	if got, want := menu(t, form, "recipe"), []string{"A new recipe…", "My dal"}; !slices.Equal(got, want) {
		t.Fatalf("the recipe menu offers %q, want Personal's, the default space: %q", got, want)
	}
	if got, want := form.description(t, "space"), "Changes the recipes below."; got != want {
		t.Errorf("the Space field is described as %q, want %q", got, want)
	}
	if !has(form.field(t, "space"), "data-submit-on-change") {
		t.Error("the Space field isn't marked for the script that sends the form when it changes")
	}
	values := with(form.filled(t), url.Values{"space": {kitchen}, "date": {"2025-03-12"}, "stars": {"4"}, "note": {"Too salty."}})
	again := b.post("/cooks/new", values)
	again.wantAt(t, "/cooks/new")
	if got, want := again.description(t, "space"), "Showing Rodier kitchen's recipes. Not saved yet. Changes the recipes below."; got != want {
		t.Errorf("after changing space, the Space field is described as %q, want %q", got, want)
	}
	if !has(again.field(t, "space"), "autofocus") {
		t.Error("after changing space, the Space field isn't focused again")
	}
	if got, want := menu(t, again, "recipe"), []string{"A new recipe…", "Kitchen noodles"}; !slices.Equal(got, want) {
		t.Errorf("after changing space the recipe menu offers %q, want %q", got, want)
	}
	kept := again.filled(t)
	for _, name := range []string{"from", "date", "stars", "note"} {
		if !slices.Equal(kept[name], values[name]) {
			t.Errorf("after changing space, %s is %q, want %q kept", name, kept[name], values[name])
		}
	}

	b.post("/cooks/new", with(kept, url.Values{"title": {"Dal"}})).wantAt(t, "/recipes")
	if rows := listed(t, b.get("/recipes?space="+kitchen)); len(rows) != 2 || !strings.Contains(rows[0], " Dal cooked once") || !strings.HasSuffix(rows[0], " 4 stars") {
		t.Errorf("Rodier kitchen lists %q, want the new dal, cooked once with 4 stars, first", rows)
	}
}

func TestGoingBackToASpaceChangeAfterSavingLogsAnotherCook(t *testing.T) {
	b, kitchen := signedUpWithKitchen(t)
	spaceChange := with(b.openLogCook(t, "/recipes").filled(t), url.Values{"space": {kitchen}})
	for _, title := range []string{"First dish", "Second dish"} {
		form := b.post("/cooks/new", spaceChange)
		b.post("/cooks/new", with(form.filled(t), url.Values{"title": {title}})).wantAt(t, "/recipes")
	}
	rows := listed(t, b.get("/recipes?space="+kitchen))
	if len(rows) != 2 || !strings.Contains(rows[0], " Second dish cooked once") || !strings.Contains(rows[1], " First dish cooked once") {
		t.Errorf("Rodier kitchen lists %q, want both dishes, each cooked once", rows)
	}
}

func TestLogACookWithARecipesTIDAsksToSaveAgain(t *testing.T) {
	b := signedUp(t, "George")
	dal := b.postRecipe(t, "self", "Dal", "")
	taken := strings.TrimPrefix(dal, "/spaces/self/recipes/")
	values := with(b.openLogCook(t, "/recipes").filled(t), url.Values{"title": {"Soup"}, "tid": {taken}})
	again := b.post("/cooks/new", values).wantSaveAgain(t, values, "That didn't save. Please save again.")
	b.post("/cooks/new", again).wantAt(t, "/recipes")
}

func TestLogACookGoesBackWhereItWasOpened(t *testing.T) {
	b := signedUp(t, "George")
	club := b.saveSpace(t, b.get("/spaces/new"), "Recipe club", false)
	kitchen := b.saveSpace(t, b.get("/spaces/new"), "Rodier kitchen", true)
	dal := b.postRecipe(t, club, "Dal", "")
	_, links := cooksOnRecipe(t, b.post("/cooks/new", b.openLogCook(t, dal).filled(t)))

	for _, tt := range []struct{ from, name, space, saved string }{
		{"/recipes", "Recipes", kitchen, "/recipes"},
		{"/recipes?space=" + club, "Recipes", club, "/recipes?space=" + club},
		{"/calendar", "Calendar", kitchen, "/calendar?day=2025-03-12"},
		{"/calendar?day=2026-12-14", "Calendar", kitchen, "/calendar?day=2025-03-12"},
		{"/calendar?day=2026-12-14&space=" + club + "&view=week", "Calendar", club, "/calendar?day=2025-03-12&space=" + club + "&view=week"},
		{"/discover", "Discover", kitchen, "/discover"},
		{"/settings", "Settings", kitchen, "/settings"},
		{"/spaces/" + club, "Recipe club", club, "/spaces/" + club},
		{dal, "Dal", club, dal},
		{links[0], "Cook", club, links[0]},
	} {
		form := b.openLogCook(t, tt.from)
		if href, text := backLink(t, form); href != tt.from || text != tt.name {
			t.Errorf("from %s, the back link is %q to %q, want %q back there", tt.from, text, href, tt.name)
		}
		if got := cancelLink(t, form); got != tt.from {
			t.Errorf("from %s, Cancel goes to %q", tt.from, got)
		}
		values := form.filled(t)
		if got := values.Get("space"); got != tt.space {
			t.Errorf("from %s, the Space field starts on %q, want %q", tt.from, got, tt.space)
		}
		values.Set("date", "2025-03-12")
		if values.Get("recipe") == "" {
			values.Set("title", "From "+tt.from)
		}
		if _, to := b.unfollowed(http.MethodPost, "/cooks/new", values); to != tt.saved {
			t.Errorf("from %s, Save goes to %q, want %q", tt.from, to, tt.saved)
		}
		link := savedCookLink(t, b.get(tt.from))
		if got, want := b.get(link).path, "/spaces/"+tt.space+"/cooks/"+values.Get("tid"); got != want {
			t.Errorf("back on %s, Cook saved links to %q, want the new cook %q", tt.from, got, want)
		}
		if got := savedCookLink(t, b.get(tt.from)); got != "" {
			t.Errorf("%s still says Cook saved when opened again", tt.from)
		}
	}

	for _, from := range []string{
		"", "https://example.com/recipes", "//example.com/recipes", "javascript:alert(1)", "/recipes?space=someone", "/recipes?space=self&x=1",
		"/spaces/someone", "/spaces/new", "/spaces/self/recipes/" + string(tid.New()), "/spaces/self/recipes/x", "/spaces/self/cooks/" + string(tid.New()), "/spaces/self/photos/" + string(tid.New()), "/logout",
		"/calendar?day=someday", "/calendar?view=year", "/calendar?space=someone", "/calendar?day=2026-12-14&x=1", "/calendar?day=%zz",
		"//example.com/calendar?day=2026-12-14", "/calendar/new",
	} {
		if got := cancelLink(t, b.get("/cooks/new?"+url.Values{"from": {from}}.Encode())); got != "/recipes" {
			t.Errorf("from %q, Cancel goes to %q, want Recipes", from, got)
		}
		values := with(b.openLogCook(t, "/recipes").filled(t), url.Values{"title": {"Dal"}, "from": {from}})
		for _, save := range []string{"Save", "saving again"} {
			if _, to := b.unfollowed(http.MethodPost, "/cooks/new", values); to != "/recipes" {
				t.Errorf("from %q, %s goes to %q, want Recipes", from, save, to)
			}
		}
	}
}

func signedUpAt(t *testing.T, now string) *browser {
	t.Helper()
	at, err := time.Parse(time.RFC3339, now)
	if err != nil {
		t.Fatal(err)
	}
	return signedUpWith(t, browserOptions{now: func() time.Time { return at }})
}

func TestLogACookOpensOnTheDateAskedFor(t *testing.T) {
	b := signedUpAt(t, "2026-12-23T12:00:00Z")
	for _, tt := range []struct {
		address, want string
	}{
		{"/cooks/new?date=2026-12-14", "2026-12-14"},
		{"/cooks/new?date=2026-12-23", "2026-12-23"},
		{"/cooks/new", "2026-12-23"},
		{"/cooks/new?date=2026-02-30", "2026-12-23"},
		{"/cooks/new?date=2026-12-24", "2026-12-23"},
	} {
		if got := b.get(tt.address).formValue(t, "date"); got != tt.want {
			t.Errorf("%s opens on %q, want %s", tt.address, got, tt.want)
		}
	}
}

func TestLogACookFromACalendarDayStartsOnTodayAndReturnsToTheDaySaved(t *testing.T) {
	b := signedUpAt(t, "2026-12-23T12:00:00Z")
	form := b.openLogCook(t, "/calendar?day=2026-12-14")
	values := form.filled(t)
	if got := values.Get("date"); got != "2026-12-23" {
		t.Errorf("the form starts on %q, want today", got)
	}
	line := find(form.doc(t), func(n *xhtml.Node) bool { return has(n, "data-day-in-words") })
	if line == nil || !has(line, "hidden") {
		t.Fatal("the form has no line, hidden until the script fills it, to say the date's day in words")
	}
	if words := attr(form.field(t, "date"), "aria-describedby"); words == "" || find(line, hasID(words)) == nil {
		t.Errorf("the date is described by %q, want the words in its line", words)
	}
	if button := find(line, tag("button")); button == nil || screenReaderText(button) != "Use today" {
		t.Error("the date's line has no Use today")
	}
	again := b.post("/cooks/new", with(values, url.Values{"title": {""}, "date": {"2026-12-20"}}))
	if got := again.formValue(t, "date"); got != "2026-12-20" {
		t.Errorf("after an error the date is %q, want the 20th kept", got)
	}
	if _, to := b.unfollowed(http.MethodPost, "/cooks/new", with(again.filled(t), url.Values{"title": {"Dal"}})); to != "/calendar?day=2026-12-20" {
		t.Errorf("Save goes to %q, want the calendar on the day saved", to)
	}
}

func TestSavingToAnotherSpaceShowsEverySpaceOnTheCalendar(t *testing.T) {
	b, kitchen := signedUpWithKitchen(t)
	form := b.openLogCook(t, "/calendar?day=2026-12-14&space="+kitchen+"&view=week")
	moved := b.post("/cooks/new", with(form.filled(t), url.Values{"space": {"self"}}))
	values := with(moved.filled(t), url.Values{"title": {"Dal"}, "date": {"2025-03-12"}})
	for range 2 {
		if _, to := b.unfollowed(http.MethodPost, "/cooks/new", values); to != "/calendar?day=2025-03-12&view=week" {
			t.Errorf("Save goes to %q, want every space's week with the day saved", to)
		}
	}
}

func (b *browser) setTimeZone(t *testing.T, timeZone string) {
	t.Helper()
	address, err := url.Parse(b.srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	b.client.Jar.SetCookies(address, []*http.Cookie{{Name: "timezone", Value: timeZone}})
}

func TestTodayIsTheDateInTheReadersTimeZone(t *testing.T) {
	b := signedUpAt(t, "2026-12-23T01:00:00Z")
	for _, tt := range []struct{ timeZone, want string }{
		{"", "2026-12-23"},
		{"America/New_York", "2026-12-22"},
		{"Nowhere/Special", "2026-12-23"},
	} {
		if tt.timeZone != "" {
			b.setTimeZone(t, tt.timeZone)
		}
		if got := attr(b.get("/cooks/new").field(t, "date"), "value"); got != tt.want {
			t.Errorf("at 01:00 UTC with time zone %q, today is %q, want %s", tt.timeZone, got, tt.want)
		}
		if day := calendarDayLink(t, b.get("/calendar"), tt.want); attr(day, "aria-current") != "date" {
			t.Errorf("at 01:00 UTC with time zone %q, the calendar doesn't mark %s as today", tt.timeZone, tt.want)
		}
	}
}

func TestLogACookKeepsOnlyTheFirstOfARepeatedCalendarDay(t *testing.T) {
	b := signedUp(t, "George")
	from := url.Values{"from": {"/calendar?day=2026-12-14&day=someday"}}
	if got := cancelLink(t, b.get("/cooks/new?"+from.Encode())); got != "/calendar?day=2026-12-14" {
		t.Errorf("Cancel goes to %q, want only the checked day", got)
	}
}

func TestFormsLeaveLogACookOutOfTheTopBar(t *testing.T) {
	b := signedUp(t, "Ada")
	for _, path := range []string{"/recipes/new", "/spaces/new", "/cooks/new"} {
		if link := logCookLink(t, b.get(path)); link != "" {
			t.Errorf("%s has a second main button, to %s, beside Save", path, link)
		}
		blank := url.Values{"space": {"self"}, "shown_space": {"self"}, "tid": {string(tid.New())}, "stars": {"0"}}
		again := b.post(path, blank)
		if again.status != http.StatusUnprocessableEntity {
			t.Fatalf("a blank %s answers %d, want the form again with 422", path, again.status)
		}
		if link := logCookLink(t, again); link != "" {
			t.Errorf("%s with errors has a second main button, to %s, beside Save", path, link)
		}
	}
}

func TestLogACookFieldErrors(t *testing.T) {
	b, kitchen := signedUpWithKitchen(t)
	dal := b.postRecipe(t, "self", "My dal", "")
	for _, tt := range []struct {
		name, field string
		change      url.Values
		want        string
	}{
		{"no title", "title", url.Values{"title": {" "}}, "Give the recipe a title."},
		{"not a link", "link", url.Values{"link": {"Grandma's dal"}}, "That isn't a web address. Paste the link to the recipe."},
		{"no date", "date", url.Values{"date": {""}}, "Pick the day it was cooked."},
		{"not a day", "date", url.Values{"date": {"2026-02-30"}}, "Pick the day it was cooked."},
		{"a future date", "date", url.Values{"date": {time.Now().UTC().AddDate(0, 0, 2).Format(time.DateOnly)}}, "Pick today or an earlier day."},
		{"a two-digit year", "date", url.Values{"date": {"0026-03-12"}}, "Check the year."},
		{"a long note", "note", url.Values{"stars": {"4"}, "note": {strings.Repeat("a", 2440)}}, "2,440 characters. Make it 2,000 or fewer. What you changed, how it turned out."},
		{"another space's recipe", "recipe", url.Values{"recipe": {strings.TrimPrefix(dal, "/spaces/self/recipes/")}}, "That recipe isn't in this space any more. Pick another."},
	} {
		t.Run(tt.name, func(t *testing.T) {
			values := with(b.openLogCook(t, "/recipes?space="+kitchen).filled(t), url.Values{"title": {"Dal"}})
			p := b.post("/cooks/new", with(values, tt.change))
			if p.status != http.StatusUnprocessableEntity {
				t.Fatalf("landed on %s with %d, want the form again with 422", p.path, p.status)
			}
			if got := p.fieldError(t, tt.field); got != tt.want {
				t.Errorf("%s error = %q, want %q", tt.field, got, tt.want)
			}
			if got := p.formValue(t, "tid"); got != values.Get("tid") {
				t.Errorf("the form came back with tid %q, want %q kept", got, values.Get("tid"))
			}
		})
	}
	if rows := listed(t, b.get("/recipes?space="+kitchen)); rows != nil {
		t.Errorf("forms with errors saved recipes: %q", rows)
	}
}

func TestLogACookKeepsWhatYouTypedAfterAnError(t *testing.T) {
	b, kitchen := signedUpWithKitchen(t)
	b.postRecipe(t, kitchen, "Noodles", "")
	dal := b.postRecipe(t, kitchen, "Dal", "")
	b.postRecipe(t, kitchen, "Soup", "")
	form := b.openLogCook(t, "/recipes?space="+kitchen)
	sent := with(form.filled(t), url.Values{
		"recipe": {strings.TrimPrefix(dal, "/spaces/"+kitchen+"/recipes/")}, "title": {"Chick"}, "link": {"example.com/chick"},
		"date": {"2025-03-12"}, "stars": {"2"}, "note": {strings.Repeat("a", 2001)},
	})

	p := b.post("/cooks/new", sent)
	if p.status != http.StatusUnprocessableEntity {
		t.Fatalf("landed on %s with %d, want the form again with 422", p.path, p.status)
	}
	if got := p.filled(t); !reflect.DeepEqual(got, sent) {
		t.Errorf("the form came back with\n%v\nwant what was sent\n%v", got, sent)
	}
	if !has(p.field(t, "note"), "autofocus") {
		t.Error("the field with the error isn't focused")
	}
}

func TestLogACookFocusesOnlyTheFirstFieldWithAnError(t *testing.T) {
	b := signedUp(t, "George")
	long := strings.Repeat("a", 20_001)
	wrong := with(b.openLogCook(t, "/recipes").filled(t), url.Values{
		"ingredients": {long}, "steps": {long},
		"title": {""}, "link": {"Grandma's dal"}, "image": {"Grandma's dal"}, "description": {long}, "date": {""}, "note": {long},
	})
	for _, fix := range []struct{ field, value string }{
		{"link", ""}, {"title", "Dal"}, {"ingredients", ""}, {"steps", ""}, {"description", ""}, {"image", ""}, {"date", "2025-03-12"}, {"note", ""},
	} {
		focused := findAll(b.post("/cooks/new", wrong).doc(t), func(n *xhtml.Node) bool { return has(n, "autofocus") })
		if len(focused) != 1 || attr(focused[0], "name") != fix.field {
			t.Errorf("%d fields are focused, want only %s", len(focused), fix.field)
		}
		wrong.Set(fix.field, fix.value)
	}
}

func TestLogACookFocusesARecipeFieldBeforeTheDateOrNote(t *testing.T) {
	b := signedUp(t, "George")
	long := strings.Repeat("a", 20_001)
	valid := with(b.openLogCook(t, "/recipes").filled(t), url.Values{"title": {"Dal"}})
	for _, field := range []string{"recipe", "link", "title", "ingredients", "steps", "description", "image"} {
		for later, wrong := range map[string]string{"date": "", "note": long} {
			sent := with(valid, url.Values{field: {long}, later: {wrong}})
			focused := findAll(b.post("/cooks/new", sent).doc(t), func(n *xhtml.Node) bool { return has(n, "autofocus") })
			if len(focused) != 1 || attr(focused[0], "name") != field {
				t.Errorf("with %s and %s wrong, %d fields are focused, want only %s", field, later, len(focused), field)
			}
		}
	}
}

func TestTheLatestDateYouCanSaveIsYourToday(t *testing.T) {
	for _, tt := range []struct{ now, timeZone, date, want string }{
		{"2026-12-23T12:00:00Z", "America/New_York", "2026-12-24", "Pick today or an earlier day."},
		{"2026-12-23T12:00:00Z", "America/New_York", "2026-12-23", ""},
		{"2026-12-23T12:00:00Z", "Pacific/Auckland", "2026-12-24", ""},
		{"2026-12-23T12:00:00Z", "", "2026-12-24", ""},
		{"2026-12-23T12:00:00Z", "Nowhere/Special", "2026-12-24", ""},
		{"2026-12-21T09:59:00Z", "", "2026-12-21", ""},
		{"2026-12-21T09:59:00Z", "", "2026-12-22", "Pick today or an earlier day."},
		{"2026-12-21T10:00:00Z", "", "2026-12-22", ""},
		{"2026-12-21T23:59:00Z", "", "2026-12-23", "Pick today or an earlier day."},
	} {
		t.Run(tt.now+" "+tt.timeZone+" "+tt.date, func(t *testing.T) {
			b := signedUpAt(t, tt.now)
			dal := b.postRecipe(t, "self", "Dal", "")
			earlier := b.logCook(t, dal, url.Values{"date": {"2026-12-14"}})
			if tt.timeZone != "" {
				b.setTimeZone(t, tt.timeZone)
			}
			date := url.Values{"date": {tt.date}}
			for _, save := range []struct {
				form page
				path string
			}{
				{b.openLogCook(t, dal), "/cooks/new"},
				{b.get(earlier + "/edit"), earlier + "/edit"},
			} {
				p := b.post(save.path, with(save.form.filled(t), date))
				if tt.want == "" {
					if p.status != http.StatusOK || p.path == save.path {
						t.Errorf("%s answers %d at %s, want it saved", save.path, p.status, p.path)
					}
					continue
				}
				if p.status != http.StatusUnprocessableEntity {
					t.Errorf("%s answers %d at %s, want the form again with 422", save.path, p.status, p.path)
					continue
				}
				if got := p.fieldError(t, "date"); got != tt.want {
					t.Errorf("%s says %q, want %q", save.path, got, tt.want)
				}
			}
		})
	}
}

func TestDatesLeaveOutTheYearWhenItsTheReadersThisYear(t *testing.T) {
	b := signedUpAt(t, "2027-01-01T01:00:00Z")
	dal := b.postRecipe(t, "self", "Dal", "")
	cook := b.logCook(t, dal, url.Values{"date": {"2026-12-31"}})
	for _, tt := range []struct{ timeZone, want string }{
		{"UTC", "31 December 2026"},
		{"America/New_York", "31 December"},
	} {
		b.setTimeZone(t, tt.timeZone)
		if got, want := screenReaderText(find(b.get(cook).doc(t), tag("h1"))), "Thursday "+tt.want; got != want {
			t.Errorf("in %s the cook's page says %q, want %q", tt.timeZone, got, want)
		}
		if got, want := listed(t, b.get("/recipes")), []string{dal + " Dal cooked once · " + tt.want}; !slices.Equal(got, want) {
			t.Errorf("in %s Recipes lists %q, want %q", tt.timeZone, got, want)
		}
		recipe := b.get(dal)
		if text := byline(t, recipe); !strings.HasSuffix(text, " cooked once · "+tt.want) {
			t.Errorf("in %s the recipe's page says %q, want it cooked %s", tt.timeZone, text, tt.want)
		}
		if dates, _ := cooksOnRecipe(t, recipe); !slices.Equal(dates, []string{"Cooked " + tt.want}) {
			t.Errorf("in %s the recipe's page lists %q, want it cooked %s", tt.timeZone, dates, tt.want)
		}
	}
}

func TestLogACookRefusesAFormItDidntMake(t *testing.T) {
	b := signedUp(t, "George")
	for _, change := range []url.Values{{"tid": {"not-a-tid"}}, {"space": {"someone"}}, {"space": {""}}} {
		values := with(b.openLogCook(t, "/recipes").filled(t), url.Values{"title": {"Dal"}})
		if status, _ := b.unfollowed(http.MethodPost, "/cooks/new", with(values, change)); status != http.StatusBadRequest {
			t.Errorf("a form with %v answers %d, want 400", change, status)
		}
	}
}

func TestOnlyTheSpacesMembersSeeItsCooks(t *testing.T) {
	sam := signedUp(t, "Sam")
	dal := sam.postRecipe(t, "self", "Sam's dal", "")
	_, links := cooksOnRecipe(t, sam.post("/cooks/new", sam.openLogCook(t, dal).filled(t)))
	kitchen := sam.newSharedSpace(t, "Sam's kitchen")
	noodles := sam.postRecipe(t, kitchen, "Noodles", "")
	_, shared := cooksOnRecipe(t, sam.post("/cooks/new", sam.openLogCook(t, noodles).filled(t)))
	alex := signedUp(t, "Alex")
	for _, path := range []string{links[0], shared[0], "/spaces/self/cooks/not-a-tid"} {
		if status, _ := alex.unfollowed(http.MethodGet, path, nil); status != http.StatusNotFound {
			t.Errorf("Alex opening %s gets %d, want 404", path, status)
		}
	}
	out := newBrowser(t, "")
	for _, path := range []string{"/cooks/new", shared[0]} {
		out.get(path).wantAt(t, "/login")
	}
}

type someoneElsesCook struct{ CookStore }

func (someoneElsesCook) Create(context.Context, cook.Cook, *recipe.Recipe, *cook.Reaction) error {
	return cook.ErrDuplicateTID
}

func (someoneElsesCook) Get(_ context.Context, spaceID string, id tid.TID) (cook.Cook, error) {
	return cook.Cook{SpaceID: spaceID, TID: id, AuthorID: "00000000-0000-0000-0000-000000000000"}, nil
}

func TestSavingACookWithATIDSomeoneElseUsedAsksToSaveAgain(t *testing.T) {
	b := signedUpWith(t, browserOptions{cooks: func(s CookStore) CookStore { return someoneElsesCook{s} }})
	values := with(b.openLogCook(t, "/recipes").filled(t), url.Values{"title": {"Dal"}})

	b.post("/cooks/new", values).wantSaveAgain(t, values, "That didn't save. Please save again.")
}

func TestRecipesCountsCooksAcrossSpaces(t *testing.T) {
	k := newKitchen(t)
	for _, c := range []struct{ recipe, date string }{
		{k.myChicken, "2025-03-12"}, {k.myChicken, "2025-02-24"}, {k.kitchenChicken, "2025-05-02"},
		{k.kitchenDal, "2025-03-02"}, {k.kitchenDal, "2025-01-05"},
	} {
		k.b.post("/cooks/new", with(k.b.openLogCook(t, c.recipe).filled(t), url.Values{"date": {c.date}})).wantAt(t, c.recipe)
	}
	want := []string{
		k.kitchenDal + " Grandma's dal cooked twice · last 2 March 2025 Rodier kitchen",
		k.myDal + " Grandma's dal not cooked yet Personal",
		k.myChicken + " Chicken thighs with lemon cooked 3 times · last 2 May 2025 Personal · Rodier kitchen · bonappetit.com",
	}
	if got := listed(t, k.b.get("/recipes")); !slices.Equal(got, want) {
		t.Errorf("rows:\n%q\nwant\n%q", got, want)
	}
	want = []string{
		k.myDal + " Grandma's dal not cooked yet",
		k.myChicken + " Chicken thighs with lemon cooked twice · last 12 March 2025 bonappetit.com",
	}
	if got := listed(t, k.b.get("/recipes?space=self")); !slices.Equal(got, want) {
		t.Errorf("rows on ?space=self:\n%q\nwant only Personal's cooks:\n%q", got, want)
	}
}
