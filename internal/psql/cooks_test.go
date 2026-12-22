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
		if err := cooks.Create(ctx, c, nil); err != nil {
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
		wg.Go(func() { errs[i] = store.Create(ctx, c, &r) })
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
	if err := store.Create(ctx, failing, &r); err == nil {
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
		e := pq.As(store.Create(ctx, c, nil), pqerror.ForeignKeyViolation, pqerror.CheckViolation)
		if e == nil || e.Constraint != tt.constraint {
			t.Errorf("%s: error = %v, want %s refused", tt.name, e, tt.constraint)
		}
	}
}
