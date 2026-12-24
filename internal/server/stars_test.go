package server

import (
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/grodier/recipe-box/internal/cook"
)

func (b *browser) tapStar(t *testing.T, path string, n int) page {
	t.Helper()
	form := find(find(b.get(path).doc(t), tag("main")), tag("form"))
	buttons := findAll(form, tag("button"))
	if len(buttons) != 5 {
		t.Fatalf("%s has %d stars to tap, want 5", path, len(buttons))
	}
	star := buttons[n-1]
	values := url.Values{attr(star, "name"): {attr(star, "value")}}
	for _, in := range findAll(form, tag("input")) {
		values.Set(attr(in, "name"), attr(in, "value"))
	}
	return b.post(attr(form, "action"), values)
}

func stars(t *testing.T, p page) string {
	t.Helper()
	before, _, _ := strings.Cut(p.mainText(t), " Notes ")
	for _, first := range []string{"Clear your 1 star ", "1 star "} {
		if _, after, found := strings.Cut(before, " "+first); found {
			return first + after
		}
	}
	t.Fatalf("%s has no stars to tap:\n%s", p.path, p.body)
	return ""
}

func TestTappingAStarSavesItAndTappingItAgainClearsIt(t *testing.T) {
	george, alex, key := georgeAndAlex(t)
	path := george.logCook(t, george.postRecipe(t, key, "Dal", ""), url.Values{"stars": {"5"}})
	for _, tt := range []struct {
		star int
		want string
	}{
		{3, "1 star 2 stars Clear your 3 stars 4 stars 5 stars Yours George 5 stars"},
		{1, "Clear your 1 star 2 stars 3 stars 4 stars 5 stars Yours George 5 stars"},
		{1, "1 star 2 stars 3 stars 4 stars 5 stars Tap to rate George 5 stars"},
	} {
		saved := alex.tapStar(t, path, tt.star)
		saved.wantAt(t, path)
		if got := stars(t, saved); got != tt.want {
			t.Errorf("after tapping star %d the cook says %q, want %q", tt.star, got, tt.want)
		}
	}
}

func TestClearingStarsKeepsTheNote(t *testing.T) {
	b := signedUp(t, "George")
	path := b.logCook(t, b.postRecipe(t, "self", "Dal", ""), url.Values{"stars": {"4"}, "note": {"Too salty."}})
	saved := b.tapStar(t, path, 4)
	if got, want := stars(t, saved), "1 star 2 stars 3 stars 4 stars 5 stars Tap to rate"; got != want {
		t.Errorf("after clearing, the stars say %q, want %q", got, want)
	}
	if got, want := notes(t, saved), "Too salty. George (you) Edit your note"; got != want {
		t.Errorf("after clearing the stars, the notes say %q, want %q", got, want)
	}
}

func TestADoubleTapOnAStarSavesItOnce(t *testing.T) {
	b := signedUp(t, "George")
	path := b.logCook(t, b.postRecipe(t, "self", "Dal", ""), nil)
	for range 2 {
		b.post(path+"/stars", url.Values{"stars": {"4"}}).wantAt(t, path)
	}
	if got, want := stars(t, b.get(path)), "1 star 2 stars 3 stars Clear your 4 stars 5 stars Yours"; got != want {
		t.Errorf("after a double tap the stars say %q, want %q", got, want)
	}
}

func TestStarsOutsideOneToFiveAreRefused(t *testing.T) {
	b := signedUp(t, "George")
	dal := b.postRecipe(t, "self", "Dal", "")
	path := b.logCook(t, dal, nil)
	form := b.openLogCook(t, dal).filled(t)
	for _, value := range []string{"-1", "6", "x", ""} {
		for _, to := range []string{path + "/stars", "/cooks/new"} {
			if status, _ := b.unfollowed(http.MethodPost, to, with(form, url.Values{"stars": {value}})); status != http.StatusBadRequest {
				t.Errorf("stars=%q to %s gets %d, want 400", value, to, status)
			}
		}
	}
}

func TestFiveOrMoreOthersStarsShowAsAnAverage(t *testing.T) {
	given := []int{1, 4, 5, 5, 4}
	for _, tt := range []struct {
		others, yours int
		want          string
	}{
		{4, 5, "Person 1 1 star · Person 2 4 stars · Person 3 5 stars · Person 4 5 stars"},
		{5, 0, "3.8 stars from 5 people · See who Hide 5 stars Person 3, Person 4 4 stars Person 2, Person 5 1 star Person 1"},
		{5, 5, "4 stars from 6 people · See who Hide 5 stars You, Person 3, Person 4 4 stars Person 2, Person 5 1 star Person 1"},
	} {
		george, path := cookWithOthers(t, tt.others, func(n int) cook.Reaction { return cook.Reaction{Stars: given[n-1]} })
		if tt.yours != 0 {
			george.tapStar(t, path, tt.yours)
		}
		p := george.get(path)
		if got := stars(t, p); !strings.HasSuffix(got, " "+tt.want) {
			t.Errorf("with %d others and %d stars from George, the cook says\n%q\nwant it to end\n%q", tt.others, tt.yours, got, tt.want)
		}
	}
}
