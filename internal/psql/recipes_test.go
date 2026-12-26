package psql

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/grodier/recipe-box/internal/cook"
	"github.com/grodier/recipe-box/internal/psql/psqltest"
	"github.com/grodier/recipe-box/internal/recipe"
	"github.com/grodier/recipe-box/internal/space"
	"github.com/grodier/recipe-box/internal/tid"
	"github.com/lib/pq"
	"github.com/lib/pq/pqerror"
)

func newMember(t *testing.T, name string) (accountID string, personal space.Space) {
	t.Helper()
	ctx := context.Background()
	db := psqltest.NewDB(t)
	id, err := (&AccountStore{DB: db}).CreateWithPassword(ctx, name, uniqueEmail(), "correct horse battery")
	if err != nil {
		t.Fatal(err)
	}
	deleteAccount(t, db, id)
	spaces, err := (&SpaceStore{DB: db}).List(ctx, id)
	if err != nil || len(spaces) != 1 {
		t.Fatalf("spaces of a new account = %v, %v, want its personal space", spaces, err)
	}
	return id, spaces[0]
}

func TestRecipeStoreCreateAndGet(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store := &RecipeStore{DB: psqltest.NewDB(t)}
	george, personal := newMember(t, "George")

	withLink := recipe.Recipe{SpaceID: personal.ID, TID: tid.New(), AuthorID: george,
		Title: "Chicken thighs with lemon", Link: "https://www.bonappetit.com/recipe/lemon-chicken"}
	noLink := recipe.Recipe{SpaceID: personal.ID, TID: tid.New(), AuthorID: george, Title: "Grandma's dal"}
	before := time.Now().Add(-time.Minute)
	for _, want := range []recipe.Recipe{withLink, noLink} {
		if err := store.Create(ctx, want); err != nil {
			t.Fatalf("Create(%q) error = %v", want.Title, err)
		}
		got, err := store.Get(ctx, personal.ID, want.TID)
		if err != nil {
			t.Fatalf("Get(%q) error = %v", want.Title, err)
		}
		if got.CreatedAt.Before(before) || got.CreatedAt.After(time.Now().Add(time.Minute)) {
			t.Errorf("Get(%q).CreatedAt = %v, want about now", want.Title, got.CreatedAt)
		}
		want.AuthorName, want.CreatedAt = "George", got.CreatedAt
		if got != want {
			t.Errorf("Get() = %+v, want %+v", got, want)
		}
	}

	if _, err := store.Get(ctx, personal.ID, tid.New()); !errors.Is(err, recipe.ErrNotFound) {
		t.Errorf("Get() of an unknown TID error = %v, want ErrNotFound", err)
	}
	_, otherSpace := newMember(t, "Alex")
	if _, err := store.Get(ctx, otherSpace.ID, withLink.TID); !errors.Is(err, recipe.ErrNotFound) {
		t.Errorf("Get() from another space error = %v, want ErrNotFound", err)
	}
}

func TestRecipeStoreRefusesASecondRecipeWithTheSameTIDInASpace(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db := psqltest.NewDB(t)
	store := &RecipeStore{DB: db}
	sam, samSpace := newMember(t, "Sam")
	alex, alexSpace := newMember(t, "Alex")

	first := recipe.Recipe{SpaceID: samSpace.ID, TID: tid.New(), AuthorID: sam, Title: "Miso butter noodles"}
	if err := store.Create(ctx, first); err != nil {
		t.Fatal(err)
	}

	again := first
	again.Title = "Miso noodles"
	if err := store.Create(ctx, again); !errors.Is(err, recipe.ErrDuplicateTID) {
		t.Errorf("Create() with a TID already in the space error = %v, want ErrDuplicateTID", err)
	}
	if got, _ := store.Get(ctx, samSpace.ID, first.TID); got.Title != first.Title {
		t.Errorf("the second save changed the title to %q, want %q kept", got.Title, first.Title)
	}

	_, err := db.Exec(`INSERT INTO recipes (space_id, tid, author_id, title) VALUES ($1, $2, $3, 'Copy')`,
		samSpace.ID, first.TID, sam)
	if e := pq.As(err, pqerror.UniqueViolation); e == nil || e.Constraint != "one_recipe_per_tid_in_a_space" {
		t.Errorf("a raw insert with a TID already in the space got %v, want a unique violation of one_recipe_per_tid_in_a_space", err)
	}

	sameTIDElsewhere := recipe.Recipe{SpaceID: alexSpace.ID, TID: first.TID, AuthorID: alex, Title: "Miso butter noodles"}
	if err := store.Create(ctx, sameTIDElsewhere); err != nil {
		t.Errorf("Create() with the same TID in another space error = %v, want it saved", err)
	}
}

func TestRecipeRules(t *testing.T) {
	t.Parallel()
	db := psqltest.NewDB(t)
	sam, samSpace := newMember(t, "Sam")
	alex, _ := newMember(t, "Alex")
	insert := func(author, tid, title string, link any) error {
		_, err := db.Exec(`INSERT INTO recipes (space_id, tid, author_id, title, link) VALUES ($1, $2, $3, $4, $5)`,
			samSpace.ID, tid, author, title, link)
		return err
	}

	for name, tt := range map[string]struct {
		err  error
		code pqerror.Code
	}{
		"author not a member of the space": {insert(alex, string(tid.New()), "Dal", nil), pqerror.ForeignKeyViolation},
		"blank title":                      {insert(sam, string(tid.New()), "  ", nil), pqerror.CheckViolation},
		"title over 200 characters":        {insert(sam, string(tid.New()), strings.Repeat("a", 201), nil), pqerror.CheckViolation},
		"link over 2,008 characters":       {insert(sam, string(tid.New()), "Dal", "https://example.com/"+strings.Repeat("a", 1989)), pqerror.CheckViolation},
		"TID that isn't one":               {insert(sam, "not-a-tid-at1", "Dal", nil), pqerror.CheckViolation},
		"javascript: link":                 {insert(sam, string(tid.New()), "Dal", "javascript:alert(1)"), pqerror.CheckViolation},
		"ftp: link":                        {insert(sam, string(tid.New()), "Dal", "ftp://example.com/dal"), pqerror.CheckViolation},
	} {
		if pq.As(tt.err, tt.code) == nil {
			t.Errorf("%s: got %v, want %s", name, tt.err, tt.code.Name())
		}
	}

	if err := insert(sam, string(tid.New()), "Dal", "HTTPS://example.com/dal"); err != nil {
		t.Errorf("a raw insert of an upper-case HTTPS link got %v, want it saved", err)
	}
}

func TestRecipeStoreListsNewestSavedFirst(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store := &RecipeStore{DB: psqltest.NewDB(t)}
	sam, samSpace := newMember(t, "Sam")
	alex, alexSpace := newMember(t, "Alex")

	if got, err := store.List(ctx, []string{samSpace.ID}); err != nil || len(got) != 0 {
		t.Fatalf("List() of an empty space = %v, %v, want none", got, err)
	}

	// Why: each TID claims the opposite of when it was saved, so sorting by TID
	// fails this test.
	saved := []recipe.Recipe{
		{SpaceID: samSpace.ID, TID: "jzzzzzzzzzzzz", AuthorID: sam, Title: "Saved first, TID from the far future",
			Link: "https://www.bonappetit.com/recipe/lemon-chicken"},
		{SpaceID: samSpace.ID, TID: tid.New(), AuthorID: sam, Title: "Saved second, TID from now"},
		{SpaceID: samSpace.ID, TID: "2222222222222", AuthorID: sam, Title: "Saved third, TID from 1970"},
	}
	for _, r := range saved {
		if err := store.Create(ctx, r); err != nil {
			t.Fatalf("Create(%q) error = %v", r.Title, err)
		}
	}
	if err := store.Create(ctx, recipe.Recipe{SpaceID: alexSpace.ID, TID: tid.New(), AuthorID: alex, Title: "Alex's dal"}); err != nil {
		t.Fatal(err)
	}

	got, err := store.List(ctx, []string{samSpace.ID})
	if err != nil {
		t.Fatal(err)
	}
	var titles []string
	for _, r := range got {
		titles = append(titles, r.Title)
	}
	want := []string{saved[2].Title, saved[1].Title, saved[0].Title}
	if strings.Join(titles, "\n") != strings.Join(want, "\n") {
		t.Fatalf("List() titles = %q, want %q", titles, want)
	}
	last := got[2]
	if last.CreatedAt.IsZero() {
		t.Errorf("List() row has no CreatedAt")
	}
	oldest := saved[0]
	oldest.AuthorName, oldest.CreatedAt = "Sam", last.CreatedAt
	if last != oldest {
		t.Errorf("List() row = %+v, want %+v", last, oldest)
	}
}

func TestRecipeStoreListsSeveralSpacesTogether(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db := psqltest.NewDB(t)
	store := &RecipeStore{DB: db}
	sam, samSpace := newMember(t, "Sam")
	alex, alexSpace := newMember(t, "Alex")
	kitchen, _ := psqltest.NewSharedSpace(t, db, "Kitchen", sam, alex)

	saved := []recipe.Recipe{
		{SpaceID: samSpace.ID, TID: tid.New(), AuthorID: sam, Title: "Sam's dal"},
		{SpaceID: kitchen, TID: tid.New(), AuthorID: alex, Title: "Alex's noodles in the kitchen"},
		{SpaceID: alexSpace.ID, TID: tid.New(), AuthorID: alex, Title: "Alex's own tacos"},
		{SpaceID: kitchen, TID: tid.New(), AuthorID: sam, Title: "Sam's gnocchi in the kitchen"},
	}
	for _, r := range saved {
		if err := store.Create(ctx, r); err != nil {
			t.Fatalf("Create(%q) error = %v", r.Title, err)
		}
	}

	got, err := store.List(ctx, []string{samSpace.ID, kitchen})
	if err != nil {
		t.Fatal(err)
	}
	var rows []string
	for _, r := range got {
		rows = append(rows, r.SpaceID+" "+r.Title)
	}
	want := []string{
		kitchen + " Sam's gnocchi in the kitchen",
		kitchen + " Alex's noodles in the kitchen",
		samSpace.ID + " Sam's dal",
	}
	if !slices.Equal(rows, want) {
		t.Errorf("List() of Sam's spaces = %q\nwant both spaces' recipes, newest saved first, without Alex's own:\n%q", rows, want)
	}
}

func TestARecipesRatingsLeaveOutSpacesYouAreNotIn(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db := psqltest.NewDB(t)
	recipes, cooks := &RecipeStore{DB: db}, &CookStore{DB: db}
	george, personal := newMember(t, "George")
	alex, _ := newMember(t, "Alex")
	sam, _ := newMember(t, "Sam")
	kitchen, _ := psqltest.NewSharedSpace(t, db, "Rodier kitchen", george, alex)
	club, _ := psqltest.NewSharedSpace(t, db, "Sam's club", sam, alex)

	dal, first, second := tid.New(), tid.New(), tid.New()
	for _, r := range []recipe.Recipe{
		{SpaceID: kitchen, AuthorID: george},
		{SpaceID: club, AuthorID: sam},
	} {
		r.TID, r.Title, r.Link = dal, "Dal", "https://example.com/dal"
		if err := recipes.Create(ctx, r); err != nil {
			t.Fatal(err)
		}
	}
	unrated := recipe.Recipe{SpaceID: personal.ID, TID: tid.New(), AuthorID: george, Title: "Noodles"}
	if err := recipes.Create(ctx, unrated); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		cook      cook.Cook
		reactions []cook.Reaction
	}{
		{cook.Cook{SpaceID: kitchen, TID: first, AuthorID: george, Date: december(5)},
			[]cook.Reaction{{AuthorID: george, Stars: 5}, {AuthorID: alex, Stars: 4}}},
		{cook.Cook{SpaceID: kitchen, TID: second, AuthorID: george, Date: december(17)},
			[]cook.Reaction{{AuthorID: george, Stars: 2}, {AuthorID: alex, Note: "Too salty."}}},
		{cook.Cook{SpaceID: club, TID: first, AuthorID: sam, Date: december(20)},
			[]cook.Reaction{{AuthorID: sam, Stars: 1}, {AuthorID: alex, Stars: 1}}},
	} {
		c.cook.RecipeTID = dal
		if err := cooks.Create(ctx, c.cook, nil, nil); err != nil {
			t.Fatal(err)
		}
		for _, r := range c.reactions {
			r.SpaceID, r.TID, r.CookTID = c.cook.SpaceID, tid.New(), c.cook.TID
			save := cooks.SaveStars
			if r.Stars == 0 {
				save = cooks.SaveNote
			}
			if err := save(ctx, r); err != nil {
				t.Fatal(err)
			}
		}
	}

	listed, err := recipes.List(ctx, []string{personal.ID, kitchen})
	if err != nil || len(listed) != 2 {
		t.Fatalf("List() of George's spaces = %+v, %v, want the noodles and the kitchen's dal", listed, err)
	}
	if r := listed[0]; r.StarTotal != 0 || r.RatingCount != 0 {
		t.Errorf("the noodles have %d stars from %d ratings, want none", r.StarTotal, r.RatingCount)
	}
	opened, err := recipes.Get(ctx, kitchen, dal)
	if err != nil {
		t.Fatal(err)
	}
	for name, r := range map[string]recipe.Recipe{"List()": listed[1], "Get()": opened} {
		if r.StarTotal != 11 || r.RatingCount != 3 {
			t.Errorf("%s: the kitchen's dal has %d stars from %d ratings, want 11 from 3: its own 5, 4 and 2, and nothing from the club's",
				name, r.StarTotal, r.RatingCount)
		}
		if r.CookCount != 2 || !r.LastCooked.Equal(december(17)) {
			t.Errorf("%s: the kitchen's dal has %d cooks, last on %v, want 2, last on 17 December", name, r.CookCount, r.LastCooked)
		}
	}
}
