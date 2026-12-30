package server

import (
	"io"
	"log/slog"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/alexedwards/scs/v2"
)

func TestPartsPage(t *testing.T) {
	t.Run("is not served in production", func(t *testing.T) {
		cfg := Config{Port: 4000, Env: "production"}
		h := New(cfg, slog.New(slog.NewTextHandler(io.Discard, nil)), scs.New(), Stores{}).Handler()
		if rr := get(t, h, "/dev/parts"); rr.Code != http.StatusNotFound {
			t.Errorf("GET /dev/parts = %d, want 404", rr.Code)
		}
	})

	t.Run("shows the parts in development", func(t *testing.T) {
		rr := get(t, newTestServer(t), "/dev/parts")
		if rr.Code != http.StatusOK {
			t.Fatalf("GET /dev/parts = %d, want 200", rr.Code)
		}
		page := rr.Body.String()
		for _, part := range []string{
			"Log a cook", "Cancel", "Delete recipe", "Saving…", ">Recipes</a>", "That email and password don", "Cook saved.",
			"Only you can see this space.", "Chicken thighs with lemon", "Password", "At least 8 characters.", "Sort by", "Last cooked",
			"What you changed, how it turned out.", "Make this my default space", "Sam", "Alex", `href="/settings"`, `aria-current="page"`, `id="account-name"`,
			"from 6 ratings", "Personal", "Thursday 12 March",
			"Best version yet.", "Too salty.", "Show 2 more notes", "See who", "Add recipe", "added by Sam", `class="tabbar"`, `href="/calendar"`, `href="/discover"`,
			"Use today", "Your spaces", "New shared space", ", your default space", "Members", "Chicken thighs with olives",
			"March 2026", "9–15 March", "Log a cook on this day", "You can log this day once it",
		} {
			if !strings.Contains(page, part) {
				t.Errorf("parts page lacks %s", part)
			}
		}
	})

	t.Run("a field with an error is marked and points to its message", func(t *testing.T) {
		page := get(t, newTestServer(t), "/dev/parts").Body.String()
		input := regexp.MustCompile(`<input id="p-link"[^>]*>`).FindString(page)
		for _, want := range []string{`aria-invalid="true"`, `aria-describedby="p-link-error"`} {
			if !strings.Contains(input, want) {
				t.Errorf("input lacks %s: %s", want, input)
			}
		}
		if !strings.Contains(page, `id="p-link-error"`) {
			t.Error("the error message with id p-link-error is missing")
		}
	})
	t.Run("a list row is one link that reads as the recipe", func(t *testing.T) {
		p := page{path: "/dev/parts", raw: get(t, newTestServer(t), "/dev/parts").Body.String()}
		var rows []string
		for n := range p.doc(t).Descendants() {
			if linkTo("/dev/parts")(n) && strings.Contains(textOf(n), "cooked") {
				rows = append(rows, screenReaderText(n))
			}
		}
		want := []string{
			"Chicken thighs with lemon cooked 3 times · last 12 March Personal · Rodier kitchen · bonappetit.com 4.5 stars",
			"Miso butter noodles cooked once · 2 March Rodier kitchen · instagram.com 3 stars",
			"Sheet-pan gnocchi with peppers and a very long title that wraps cooked twice · last 24 February Personal · smittenkitchen.com 5 stars",
			"Crispy tofu tacos not cooked yet Personal",
		}
		if !slices.Equal(rows, want) {
			t.Errorf("list rows read as\n%q\nwant\n%q", rows, want)
		}
	})

}
