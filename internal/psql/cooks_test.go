package psql

import (
	"context"
	"errors"
	"reflect"
	"slices"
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
	latest := cook.Cook{SpaceID: kitchen, TID: tid.New(), AuthorID: george, RecipeTID: dal.TID, RecipeTitle: dal.Title, Date: december(17)}
	earlier := cook.Cook{SpaceID: kitchen, TID: tid.New(), AuthorID: alex, RecipeTID: dal.TID, RecipeTitle: dal.Title, Date: december(5)}
	sameDay := cook.Cook{SpaceID: kitchen, TID: tid.New(), AuthorID: alex, RecipeTID: dal.TID, RecipeTitle: dal.Title, Date: december(5)}
	soupCook := cook.Cook{SpaceID: kitchen, TID: tid.New(), AuthorID: alex, RecipeTID: soup.TID, RecipeTitle: soup.Title, Date: december(9)}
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

func TestCookStoreListForDays(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db := psqltest.NewDB(t)
	store := &CookStore{DB: db}
	george, personal := newMember(t, "George")
	kitchen, _ := psqltest.NewSharedSpace(t, db, "Rodier kitchen", george)
	club, _ := psqltest.NewSharedSpace(t, db, "Soup club", george)
	for _, c := range []struct {
		title, spaceID string
		day            int
	}{
		{"last day", kitchen, 20},
		{"logged first", kitchen, 14},
		{"logged second", personal.ID, 14},
		{"first day", personal.ID, 7},
		{"too early", personal.ID, 6},
		{"too late", kitchen, 21},
		{"another space", club, 14},
	} {
		id := tid.New()
		r := recipe.Recipe{SpaceID: c.spaceID, TID: id, AuthorID: george, Title: c.title}
		if err := store.Create(ctx, cook.Cook{SpaceID: c.spaceID, TID: id, AuthorID: george, RecipeTID: id, Date: december(c.day)}, &r, nil); err != nil {
			t.Fatal(err)
		}
	}

	cooks, err := store.ListForDays(ctx, []string{personal.ID, kitchen}, december(7), december(20))
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, c := range cooks {
		got = append(got, c.RecipeTitle)
	}
	if want := []string{"first day", "logged first", "logged second", "last day"}; !slices.Equal(got, want) {
		t.Errorf("ListForDays(7 to 20 December) = %q, want %q", got, want)
	}
}

func TestSavingACooksDateLeavesOtherCooksAlone(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db := psqltest.NewDB(t)
	store := &CookStore{DB: db}
	george, personal := newMember(t, "George")
	kitchen, _ := psqltest.NewSharedSpace(t, db, "Rodier kitchen", george)
	edited, other := tid.New(), tid.New()
	cooks := []struct {
		name, spaceID string
		id            tid.TID
		want          time.Time
	}{
		{"the edited cook", kitchen, edited, december(20)},
		{"another cook in its space", kitchen, other, december(14)},
		{"a cook with its TID in another space", personal.ID, edited, december(14)},
	}
	for _, c := range cooks {
		r := recipe.Recipe{SpaceID: c.spaceID, TID: c.id, AuthorID: george, Title: "Dal"}
		if err := store.Create(ctx, cook.Cook{SpaceID: c.spaceID, TID: c.id, AuthorID: george, RecipeTID: c.id, Date: december(14)}, &r, nil); err != nil {
			t.Fatal(err)
		}
	}

	if err := store.SaveDate(ctx, kitchen, edited, december(20)); err != nil {
		t.Fatal(err)
	}
	for _, c := range cooks {
		if got, err := store.Get(ctx, c.spaceID, c.id); err != nil || !got.Date.Equal(c.want) {
			t.Errorf("%s is on %v, %v, want %v", c.name, got.Date, err, c.want)
		}
	}
}

func TestDeletingACookTakesItsReactionsAndNothingElse(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db := psqltest.NewDB(t)
	store := &CookStore{DB: db}
	george, personal := newMember(t, "George")
	alex, _ := newMember(t, "Alex")
	kitchen, _ := psqltest.NewSharedSpace(t, db, "Rodier kitchen", george, alex)
	dal, deleted, other := tid.New(), tid.New(), tid.New()
	cooks := []struct {
		name, spaceID string
		id            tid.TID
		people        []string
		kept          bool
	}{
		{"the deleted cook", kitchen, deleted, []string{george, alex}, false},
		{"another cook of its recipe", kitchen, other, []string{george, alex}, true},
		{"a cook with its TID in another space", personal.ID, deleted, []string{george}, true},
	}
	for _, spaceID := range []string{kitchen, personal.ID} {
		if err := (&RecipeStore{DB: db}).Create(ctx, recipe.Recipe{SpaceID: spaceID, TID: dal, AuthorID: george, Title: "Dal"}); err != nil {
			t.Fatal(err)
		}
	}
	for _, c := range cooks {
		if err := store.Create(ctx, cook.Cook{SpaceID: c.spaceID, TID: c.id, AuthorID: george, RecipeTID: dal, Date: december(14)}, nil, nil); err != nil {
			t.Fatal(err)
		}
		for _, person := range c.people {
			if err := store.SaveStars(ctx, cook.Reaction{SpaceID: c.spaceID, TID: tid.New(), AuthorID: person, CookTID: c.id, Stars: 4}); err != nil {
				t.Fatal(err)
			}
		}
	}

	if err := store.Delete(ctx, kitchen, deleted); err != nil {
		t.Fatal(err)
	}
	for _, c := range cooks {
		_, err := store.Get(ctx, c.spaceID, c.id)
		if c.kept && err != nil || !c.kept && !errors.Is(err, cook.ErrNotFound) {
			t.Errorf("%s: Get() error = %v, want it kept: %t", c.name, err, c.kept)
		}
		want := 0
		if c.kept {
			want = len(c.people)
		}
		if got, err := store.ListReactions(ctx, []cook.Cook{{SpaceID: c.spaceID, TID: c.id}}); err != nil || len(got) != want {
			t.Errorf("%s has %d reactions, %v, want %d", c.name, len(got), err, want)
		}
	}
	if _, err := (&RecipeStore{DB: db}).Get(ctx, kitchen, dal); err != nil {
		t.Errorf("the deleted cook's recipe: Get() error = %v, want it kept", err)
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
	tooLong := cook.Reaction{SpaceID: personal.ID, TID: failing.TID, AuthorID: george, CookTID: failing.TID, Note: strings.Repeat("a", 2001)}
	if err := store.Create(ctx, failing, &r, &tooLong); err == nil {
		t.Fatal("Create() with a note that is too long succeeded")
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
	georges := cook.Reaction{SpaceID: kitchen, TID: tid.New(), AuthorID: george, CookTID: dal, Note: "Best yet."}
	alexs := cook.Reaction{SpaceID: kitchen, TID: tid.New(), AuthorID: alex, CookTID: dal, Stars: 1}
	if err := store.SaveNote(ctx, georges); err != nil {
		t.Fatal(err)
	}
	if err := store.SaveStars(ctx, alexs); err != nil {
		t.Fatal(err)
	}

	for _, tt := range []struct {
		name       string
		save       func(context.Context, cook.Reaction) error
		change     func(*cook.Reaction)
		constraint string
	}{
		{"minus one star", store.SaveStars, func(r *cook.Reaction) { r.Stars = -1 }, "reactions_stars_check"},
		{"six stars", store.SaveStars, func(r *cook.Reaction) { r.Stars = 6 }, "reactions_stars_check"},
		{"a note that is too long", store.SaveNote, func(r *cook.Reaction) { r.Note = strings.Repeat("a\r\n", 1000) + "a" }, "reactions_note_check"},
		{"an author who isn't a member", store.SaveStars, func(r *cook.Reaction) { r.AuthorID = outsider }, "reaction_author_is_a_member"},
		{"a cook in another space", store.SaveStars, func(r *cook.Reaction) { r.CookTID = mine }, "cook_is_in_the_reactions_space"},
	} {
		r := cook.Reaction{SpaceID: kitchen, TID: tid.New(), AuthorID: george, CookTID: soup, Stars: 3, Note: "Too salty."}
		tt.change(&r)
		e := pq.As(tt.save(ctx, r), pqerror.ForeignKeyViolation, pqerror.CheckViolation)
		if e == nil || e.Constraint != tt.constraint {
			t.Errorf("%s: error = %v, want %s refused", tt.name, e, tt.constraint)
		}
	}

	insert := func(cookTID tid.TID, stars any) error {
		_, err := db.Exec(`INSERT INTO reactions (space_id, tid, author_id, cook_tid, stars) VALUES ($1, $2, $3, $4, $5)`,
			kitchen, tid.New(), george, cookTID, stars)
		return err
	}
	if e := pq.As(insert(dal, 2), pqerror.UniqueViolation); e == nil || e.Constraint != "one_reaction_per_person_on_a_cook" {
		t.Errorf("a second reaction by George on one cook: error = %v, want one_reaction_per_person_on_a_cook refused", e)
	}
	if e := pq.As(insert(soup, nil), pqerror.CheckViolation); e == nil || e.Constraint != "reaction_has_stars_or_a_note" {
		t.Errorf("neither stars nor a note: error = %v, want reaction_has_stars_or_a_note refused", e)
	}

	notAlexs, moved := georges, georges
	notAlexs.AuthorID, notAlexs.Note = alex, "Awful."
	moved.CookTID = soup
	for name, r := range map[string]cook.Reaction{"George's note saved by Alex": notAlexs, "a note moved to another cook": moved} {
		if err := store.SaveNote(ctx, r); !errors.Is(err, cook.ErrNotYourReaction) {
			t.Errorf("%s: error = %v, want ErrNotYourReaction", name, err)
		}
	}
}

func TestStarsAndNotesAreSavedAndClearedSeparately(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db := psqltest.NewDB(t)
	store := &CookStore{DB: db}
	george, _ := newMember(t, "George")
	alex, _ := newMember(t, "Alex")
	kitchen, _ := psqltest.NewSharedSpace(t, db, "Rodier kitchen", george, alex)
	id := tid.New()
	dal := recipe.Recipe{SpaceID: kitchen, TID: id, AuthorID: george, Title: "Dal"}
	alexs := cook.Reaction{SpaceID: kitchen, TID: tid.New(), AuthorID: alex, AuthorName: "Alex", CookTID: id, Stars: 1, Note: "Too salty."}
	if err := store.Create(ctx, cook.Cook{SpaceID: kitchen, TID: id, AuthorID: george, RecipeTID: id, Date: december(17)}, &dal, &alexs); err != nil {
		t.Fatal(err)
	}

	georges := cook.Reaction{SpaceID: kitchen, TID: tid.New(), AuthorID: george, AuthorName: "George", CookTID: id}
	setStars := func(n int) func() error {
		return func() error {
			r := georges
			r.TID, r.Stars = tid.New(), n
			return store.SaveStars(ctx, r)
		}
	}
	setNote := func(note string) func() error {
		return func() error {
			r := georges
			r.Note = note
			return store.SaveNote(ctx, r)
		}
	}
	for _, step := range []struct {
		name  string
		save  func() error
		stars int
		note  string
	}{
		{"a note", setNote("Best yet."), 0, "Best yet."},
		{"stars beside it", setStars(5), 5, "Best yet."},
		{"other stars", setStars(3), 3, "Best yet."},
		{"another note", setNote("Fine."), 3, "Fine."},
		{"no stars", setStars(0), 0, "Fine."},
		{"stars again", setStars(4), 4, "Fine."},
		{"no note", setNote(""), 4, ""},
		{"a note again", setNote("Fine."), 4, "Fine."},
		{"no stars, before no note", setStars(0), 0, "Fine."},
		{"neither", setNote(""), 0, ""},
		{"still neither", setNote(""), 0, ""},
		{"no stars, with none saved", setStars(0), 0, ""},
	} {
		if err := step.save(); err != nil {
			t.Fatalf("%s: %v", step.name, err)
		}
		want := []cook.Reaction{alexs}
		if step.stars != 0 || step.note != "" {
			r := georges
			r.Stars, r.Note = step.stars, step.note
			want = append(want, r)
		}
		if got, err := store.ListReactions(ctx, []cook.Cook{{SpaceID: kitchen, TID: id}}); err != nil || !reflect.DeepEqual(got, want) {
			t.Fatalf("after %s: ListReactions() = %+v, %v\nwant %+v", step.name, got, err, want)
		}
	}

	if err := setStars(2)(); err != nil {
		t.Fatal(err)
	}
	if err := setStars(0)(); err != nil {
		t.Fatal(err)
	}
	if got, err := store.ListReactions(ctx, []cook.Cook{{SpaceID: kitchen, TID: id}}); err != nil || !reflect.DeepEqual(got, []cook.Reaction{alexs}) {
		t.Errorf("after clearing stars that had no note: ListReactions() = %+v, %v, want only Alex's", got, err)
	}
}

func TestSavingStarsAndANoteAtOnceKeepsOneReaction(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store := &CookStore{DB: psqltest.NewDB(t)}
	george, personal := newMember(t, "George")
	id := tid.New()
	dal := recipe.Recipe{SpaceID: personal.ID, TID: id, AuthorID: george, Title: "Dal"}
	if err := store.Create(ctx, cook.Cook{SpaceID: personal.ID, TID: id, AuthorID: george, RecipeTID: id, Date: december(17)}, &dal, nil); err != nil {
		t.Fatal(err)
	}
	r := cook.Reaction{SpaceID: personal.ID, TID: tid.New(), AuthorID: george, CookTID: id, Stars: 4, Note: "Too salty."}
	const taps = 8
	errs := make([]error, 2*taps)
	var wg sync.WaitGroup
	for i := range taps {
		wg.Go(func() { errs[i] = store.SaveNote(ctx, r) })
		wg.Go(func() {
			tapped := r
			tapped.TID = tid.New()
			errs[taps+i] = store.SaveStars(ctx, tapped)
		})
	}
	wg.Wait()
	if err := errors.Join(errs...); err != nil {
		t.Errorf("saving stars and a note at once: %v", err)
	}
	got, err := store.ListReactions(ctx, []cook.Cook{{SpaceID: personal.ID, TID: id}})
	if err != nil || len(got) != 1 || got[0].Stars != 4 || got[0].Note != "Too salty." {
		t.Errorf("ListReactions() = %+v, %v, want one with both", got, err)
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
		reactions, err := store.ListReactions(ctx, []cook.Cook{{SpaceID: personal.ID, TID: id}})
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
