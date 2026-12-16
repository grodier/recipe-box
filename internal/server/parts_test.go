package server

import (
	"io"
	"log/slog"
	"net/http"
	"regexp"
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
			"Log a cook", "Cancel", "Delete recipe", "Saving…", ">Recipe box</a>", "That email and password don", "Cook saved.",
			"Only you can see this space.", "Chicken thighs with lemon", "Password", "At least 8 characters.", "Sort by", "Last cooked",
			"What you changed", "Who cooked", "Sam", "Alex", `href="/settings"`, `aria-current="page"`, `id="account-plate-name"`,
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
}
