package psql

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/grodier/recipe-box/internal/cook"
	"github.com/grodier/recipe-box/internal/psql/psqltest"
	"github.com/grodier/recipe-box/internal/recipe"
	"github.com/grodier/recipe-box/internal/tid"
	"github.com/lib/pq"
	"github.com/lib/pq/pqerror"
)

func december(day int) time.Time { return time.Date(2026, time.December, day, 0, 0, 0, 0, time.UTC) }

func TestCookDateHasNoTimeOfDay(t *testing.T) {
	var columnType string
	err := psqltest.NewDB(t).QueryRow(`
		SELECT data_type FROM information_schema.columns
		WHERE table_schema = 'public' AND table_name = 'cooks' AND column_name = 'cooked_on'`).Scan(&columnType)
	if err != nil {
		t.Fatal(err)
	}
	if columnType != "date" {
		t.Errorf("cooks.cooked_on is a %q column, want date", columnType)
	}
}

func TestCookStoreCreateGetAndList(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db := psqltest.NewDB(t)
	cooks, recipes := &CookStore{DB: db}, &RecipeStore{DB: db}
	george, personal := newMember(t, "George")
	alex, _ := newMember(t, "Alex")
	kitchen, _ := psqltest.NewSharedSpace(t, db, "Rodier kitchen", george, alex)
	dal := recipe.Recipe{SpaceID: kitchen, TID: tid.New(), AuthorID: alex, Title: "Dal"}
	uncooked := recipe.Recipe{SpaceID: kitchen, TID: tid.New(), AuthorID: alex, Title: "Noodles"}
	soup := recipe.Recipe{SpaceID: kitchen, TID: tid.New(), AuthorID: alex, Title: "Soup"}
	for _, r := range []recipe.Recipe{dal, soup, uncooked} {
		if err := recipes.Create(ctx, r); err != nil {
			t.Fatal(err)
		}
	}
	latest := cook.Cook{SpaceID: kitchen, TID: tid.New(), AuthorID: george, RecipeTID: dal.TID, Date: december(17), Changes: "Doubled garlic."}
	earlier := cook.Cook{SpaceID: kitchen, TID: tid.New(), AuthorID: alex, RecipeTID: dal.TID, Date: december(5)}
	sameDay := cook.Cook{SpaceID: kitchen, TID: tid.New(), AuthorID: alex, RecipeTID: dal.TID, Date: december(5)}
	soupCook := cook.Cook{SpaceID: kitchen, TID: tid.New(), AuthorID: alex, RecipeTID: soup.TID, Date: december(9)}
	for _, c := range []cook.Cook{latest, earlier, sameDay, soupCook} {
		if err := cooks.Create(ctx, c, nil, nil); err != nil {
			t.Fatalf("Create() error = %v", err)
		}
	}

	got, err := cooks.ListForRecipe(ctx, kitchen, dal.TID)
	for i := range got {
		got[i].Date = got[i].Date.UTC()
	}
	if want := []cook.Cook{latest, sameDay, earlier}; err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("ListForRecipe() = %+v, %v\nwant only the dal's, last cooked first, then last saved: %+v", got, err, want)
	}
	if got, err := cooks.Get(ctx, kitchen, earlier.TID); err != nil || got.TID != earlier.TID || !got.Date.Equal(earlier.Date) {
		t.Errorf("Get() = %+v, %v, want %+v", got, err, earlier)
	}
	if _, err := cooks.Get(ctx, personal.ID, latest.TID); !errors.Is(err, cook.ErrNotFound) {
		t.Errorf("Get() from another space error = %v, want ErrNotFound", err)
	}

	listed, err := recipes.List(ctx, []string{kitchen})
	if err != nil || len(listed) != 3 {
		t.Fatalf("recipes.List() = %v, %v, want all three recipes", listed, err)
	}
	if r := listed[0]; r.CookCount != 0 || !r.LastCooked.IsZero() {
		t.Errorf("the uncooked recipe has %d cooks, last on %v, want none", r.CookCount, r.LastCooked)
	}
	if r := listed[2]; r.CookCount != 3 || !r.LastCooked.Equal(december(17)) {
		t.Errorf("the dal has %d cooks, last on %v, want 3, last on 17 December", r.CookCount, r.LastCooked)
	}
	for _, want := range listed {
		got, err := recipes.Get(ctx, kitchen, want.TID)
		if err != nil || got.CookCount != want.CookCount || !got.LastCooked.Equal(want.LastCooked) {
			t.Errorf("recipes.Get(%q) has %d cooks, last on %v, %v, want the same as the list: %d, %v", want.Title, got.CookCount, got.LastCooked, err, want.CookCount, want.LastCooked)
		}
	}
}

func TestCookStoreSavesACookAndItsNewRecipeOnce(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db := psqltest.NewDB(t)
	store := &CookStore{DB: db}
	george, personal := newMember(t, "George")
	id := tid.New()
	r := recipe.Recipe{SpaceID: personal.ID, TID: id, AuthorID: george, Title: "Dal"}
	c := cook.Cook{SpaceID: personal.ID, TID: id, AuthorID: george, RecipeTID: id, Date: december(17)}

	const saves = 5
	errs := make([]error, saves)
	var wg sync.WaitGroup
	for i := range saves {
		wg.Go(func() { errs[i] = store.Create(ctx, c, &r, nil) })
	}
	wg.Wait()
	saved := 0
	for _, err := range errs {
		if err == nil {
			saved++
		} else if !errors.Is(err, cook.ErrDuplicateTID) {
			t.Errorf("a repeat save error = %v, want ErrDuplicateTID", err)
		}
	}
	if saved != 1 {
		t.Errorf("%d of %d saves at once succeeded, want 1", saved, saves)
	}

	failing := c
	failing.TID, failing.RecipeTID = tid.New(), tid.New()
	r.TID = failing.RecipeTID
	failing.Changes = strings.Repeat("a", 2001)
	if err := store.Create(ctx, failing, &r, nil); err == nil {
		t.Fatal("Create() with changes that are too long succeeded")
	}
	if _, err := (&RecipeStore{DB: db}).Get(ctx, personal.ID, r.TID); !errors.Is(err, recipe.ErrNotFound) {
		t.Errorf("a cook that failed to save left its new recipe behind: %v", err)
	}
}

func TestCookRules(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db := psqltest.NewDB(t)
	store := &CookStore{DB: db}
	george, personal := newMember(t, "George")
	alex, alexSpace := newMember(t, "Alex")
	mine := recipe.Recipe{SpaceID: personal.ID, TID: tid.New(), AuthorID: george, Title: "Dal"}
	alexs := recipe.Recipe{SpaceID: alexSpace.ID, TID: tid.New(), AuthorID: alex, Title: "Dal"}
	for _, r := range []recipe.Recipe{mine, alexs} {
		if err := (&RecipeStore{DB: db}).Create(ctx, r); err != nil {
			t.Fatal(err)
		}
	}

	for _, tt := range []struct {
		name       string
		change     func(*cook.Cook)
		constraint string
	}{
		{"a recipe in another space", func(c *cook.Cook) { c.RecipeTID = alexs.TID }, "recipe_is_in_the_cooks_space"},
		{"an author who isn't a member", func(c *cook.Cook) { c.AuthorID = alex }, "cook_author_is_a_member"},
		{"changes that are too long", func(c *cook.Cook) { c.Changes = strings.Repeat("a", 2001) }, "cooks_changes_check"},
	} {
		c := cook.Cook{SpaceID: personal.ID, TID: tid.New(), AuthorID: george, RecipeTID: mine.TID, Date: december(17)}
		tt.change(&c)
		e := pq.As(store.Create(ctx, c, nil, nil), pqerror.ForeignKeyViolation, pqerror.CheckViolation)
		if e == nil || e.Constraint != tt.constraint {
			t.Errorf("%s: error = %v, want %s refused", tt.name, e, tt.constraint)
		}
	}
}

func TestReactionRules(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db := psqltest.NewDB(t)
	store := &CookStore{DB: db}
	george, personal := newMember(t, "George")
	alex, _ := newMember(t, "Alex")
	outsider, _ := newMember(t, "Sam")
	kitchen, _ := psqltest.NewSharedSpace(t, db, "Rodier kitchen", george, alex)
	newCook := func(spaceID string) tid.TID {
		id := tid.New()
		dal := recipe.Recipe{SpaceID: spaceID, TID: id, AuthorID: george, Title: "Dal"}
		if err := store.Create(ctx, cook.Cook{SpaceID: spaceID, TID: id, AuthorID: george, RecipeTID: id, Date: december(17)}, &dal, nil); err != nil {
			t.Fatal(err)
		}
		return id
	}
	dal, soup, mine := newCook(kitchen), newCook(kitchen), newCook(personal.ID)
	georges := cook.Reaction{SpaceID: kitchen, TID: tid.New(), AuthorID: george, CookTID: dal, Stars: 5, Note: "Best yet."}
	alexs := cook.Reaction{SpaceID: kitchen, TID: tid.New(), AuthorID: alex, CookTID: dal, Stars: 1}
	for _, r := range []cook.Reaction{georges, alexs} {
		if err := store.SaveReaction(ctx, r); err != nil {
			t.Fatal(err)
		}
	}

	for _, tt := range []struct {
		name       string
		change     func(*cook.Reaction)
		constraint string
	}{
		{"minus one star", func(r *cook.Reaction) { r.Stars = -1 }, "reactions_stars_check"},
		{"six stars", func(r *cook.Reaction) { r.Stars = 6 }, "reactions_stars_check"},
		{"neither stars nor a note", func(r *cook.Reaction) { r.Stars = 0 }, "reaction_has_stars_or_a_note"},
		{"a note that is too long", func(r *cook.Reaction) { r.Note = strings.Repeat("a", 2001) }, "reactions_note_check"},
		{"an author who isn't a member", func(r *cook.Reaction) { r.AuthorID = outsider }, "reaction_author_is_a_member"},
		{"a cook in another space", func(r *cook.Reaction) { r.CookTID = mine }, "cook_is_in_the_reactions_space"},
	} {
		r := cook.Reaction{SpaceID: kitchen, TID: tid.New(), AuthorID: george, CookTID: soup, Stars: 3}
		tt.change(&r)
		e := pq.As(store.SaveReaction(ctx, r), pqerror.ForeignKeyViolation, pqerror.CheckViolation)
		if e == nil || e.Constraint != tt.constraint {
			t.Errorf("%s: error = %v, want %s refused", tt.name, e, tt.constraint)
		}
	}

	second := cook.Reaction{SpaceID: kitchen, TID: tid.New(), AuthorID: george, CookTID: dal, Stars: 2}
	_, err := db.Exec(`INSERT INTO reactions (space_id, tid, author_id, cook_tid, stars) VALUES ($1, $2, $3, $4, $5)`,
		second.SpaceID, second.TID, second.AuthorID, second.CookTID, second.Stars)
	if e := pq.As(err, pqerror.UniqueViolation); e == nil || e.Constraint != "one_reaction_per_person_on_a_cook" {
		t.Errorf("a second reaction by George on one cook: error = %v, want one_reaction_per_person_on_a_cook refused", err)
	}
	if err := store.SaveReaction(ctx, second); !errors.Is(err, cook.ErrAlreadyReacted) {
		t.Errorf("SaveReaction() with a second reaction error = %v, want ErrAlreadyReacted", err)
	}

	notAlexs, moved := georges, georges
	notAlexs.AuthorID, notAlexs.Stars = alex, 1
	moved.CookTID, moved.Stars = soup, 1
	for name, r := range map[string]cook.Reaction{"George's reaction saved by Alex": notAlexs, "a reaction moved to another cook": moved} {
		if err := store.SaveReaction(ctx, r); !errors.Is(err, cook.ErrNotYourReaction) {
			t.Errorf("%s: error = %v, want ErrNotYourReaction", name, err)
		}
	}

	georges.Stars = 0
	if err := store.SaveReaction(ctx, georges); err != nil {
		t.Errorf("George changing George's reaction: %v", err)
	}
	georges.AuthorName, alexs.AuthorName = "George", "Alex"
	if got, err := store.ListReactions(ctx, kitchen, dal); err != nil || !reflect.DeepEqual(got, []cook.Reaction{georges, alexs}) {
		t.Errorf("ListReactions() = %+v, %v\nwant first saved first, with George's change: %+v", got, err, []cook.Reaction{georges, alexs})
	}
}

func TestCookStoreSavesACookAndItsReactionTogether(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store := &CookStore{DB: psqltest.NewDB(t)}
	george, personal := newMember(t, "George")
	for _, stars := range []int{4, 6} {
		id := tid.New()
		dal := recipe.Recipe{SpaceID: personal.ID, TID: id, AuthorID: george, Title: "Dal"}
		c := cook.Cook{SpaceID: personal.ID, TID: id, AuthorID: george, RecipeTID: id, Date: december(17)}
		r := cook.Reaction{SpaceID: personal.ID, TID: id, AuthorID: george, CookTID: id, Stars: stars}
		createErr := store.Create(ctx, c, &dal, &r)
		_, getErr := store.Get(ctx, personal.ID, id)
		reactions, err := store.ListReactions(ctx, personal.ID, id)
		if err != nil {
			t.Fatal(err)
		}
		if stars == 4 && (createErr != nil || getErr != nil || len(reactions) != 1) {
			t.Errorf("4 stars: Create() error = %v, Get() error = %v, %d reactions, want both saved", createErr, getErr, len(reactions))
		}
		if stars == 6 && (createErr == nil || !errors.Is(getErr, cook.ErrNotFound)) {
			t.Errorf("6 stars: Create() error = %v, Get() error = %v, want neither saved", createErr, getErr)
		}
	}
}
