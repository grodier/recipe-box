package psql

import (
	"context"
	"errors"
	"log/slog"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/grodier/recipe-box/internal/cook"
	"github.com/grodier/recipe-box/internal/psql/psqltest"
	"github.com/grodier/recipe-box/internal/recipe"
	"github.com/grodier/recipe-box/internal/space"
	"github.com/grodier/recipe-box/internal/tid"
	"github.com/grodier/recipe-box/migrations"
	"github.com/lib/pq"
	"github.com/lib/pq/pqerror"
	"github.com/pressly/goose/v3"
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
		Title: "Chicken thighs with lemon", Link: "https://www.bonappetit.com/recipe/lemon-chicken",
		Image: "https://img.example.com/chicken.jpg", Description: "Crisp skin, sharp sauce.",
		Ingredients: []string{`8 thighs, "bone in"`, "2 lemons, {sliced}"}, Steps: []string{"Roast.", "NULL", `Rest \ eat.`}}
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
		if got.SavedAt.Before(before) || got.SavedAt.After(time.Now().Add(time.Minute)) {
			t.Errorf("Get(%q).SavedAt = %v, want about now", want.Title, got.SavedAt)
		}
		want.AuthorName, want.SavedAt, want.VersionTID = "George", got.SavedAt, want.TID
		if !reflect.DeepEqual(got, want) {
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

	_, err := db.Exec(`INSERT INTO recipes (space_id, tid, author_id) VALUES ($1, $2, $3)`,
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
	insert := func(author, tid string) error {
		_, err := db.Exec(`INSERT INTO recipes (space_id, tid, author_id) VALUES ($1, $2, $3)`, samSpace.ID, tid, author)
		return err
	}
	wantRefused(t, insert(alex, string(tid.New())), pqerror.ForeignKeyViolation, "author_is_a_member",
		"only a member adds recipes to a space")
	wantRefused(t, insert(sam, "not-a-tid-at1"), pqerror.CheckViolation, "recipes_tid_check",
		"a recipe's address needs a real TID")
}

func TestRecipeVersionRules(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db := psqltest.NewDB(t)
	sam, samSpace := newMember(t, "Sam")
	alex, _ := newMember(t, "Alex")
	dal := recipe.Recipe{SpaceID: samSpace.ID, TID: tid.New(), AuthorID: sam, Title: "Dal"}
	soup := recipe.Recipe{SpaceID: samSpace.ID, TID: tid.New(), AuthorID: sam, Title: "Soup"}
	for _, r := range []recipe.Recipe{dal, soup} {
		if err := (&RecipeStore{DB: db}).Create(ctx, r); err != nil {
			t.Fatal(err)
		}
	}
	type version struct {
		tid, author, title       string
		replaces                 any
		link, image, description any
		ingredients, steps       []string
	}
	save := func(change func(*version)) error {
		v := version{tid: string(tid.New()), author: sam, title: "Smoky dal", replaces: dal.TID}
		change(&v)
		_, err := db.Exec(`
			INSERT INTO recipe_versions (space_id, tid, author_id, recipe_tid, replaces_tid, title, link, image, description, ingredients, steps)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`,
			samSpace.ID, v.tid, v.author, dal.TID, v.replaces, v.title, v.link, v.image, v.description, pq.Array(v.ingredients), pq.Array(v.steps))
		return err
	}
	tooLong := "https://example.com/" + strings.Repeat("a", 1989)

	for _, tt := range []struct {
		name       string
		change     func(*version)
		code       pqerror.Code
		constraint string
	}{
		{"a second first version", func(v *version) { v.replaces = nil }, pqerror.UniqueViolation, "one_version_replaces_each"},
		{"replacing another recipe's version", func(v *version) { v.replaces = soup.TID }, pqerror.ForeignKeyViolation, "replaced_version_is_the_same_recipes"},
		{"replacing itself", func(v *version) { v.replaces = v.tid }, pqerror.CheckViolation, "version_never_replaces_itself"},
		{"author not a member of the space", func(v *version) { v.author = alex }, pqerror.ForeignKeyViolation, "version_author_is_a_member"},
		{"TID already in the space", func(v *version) { v.tid = string(soup.TID) }, pqerror.UniqueViolation, "one_version_per_tid_in_a_space"},
		{"TID that isn't one", func(v *version) { v.tid = "not-a-tid-at1" }, pqerror.CheckViolation, "recipe_versions_tid_check"},
		{"blank title", func(v *version) { v.title = "  " }, pqerror.CheckViolation, "recipe_versions_title_check"},
		{"title over 200 characters", func(v *version) { v.title = strings.Repeat("a", 201) }, pqerror.CheckViolation, "recipe_versions_title_check"},
		{"link over 2,008 characters", func(v *version) { v.link = tooLong }, pqerror.CheckViolation, "recipe_versions_link_check"},
		{"javascript: link", func(v *version) { v.link = "javascript:alert(1)" }, pqerror.CheckViolation, "recipe_versions_link_check"},
		{"ftp: link", func(v *version) { v.link = "ftp://example.com/dal" }, pqerror.CheckViolation, "recipe_versions_link_check"},
		{"image over 2,008 characters", func(v *version) { v.image = tooLong }, pqerror.CheckViolation, "recipe_versions_image_check"},
		{"javascript: image", func(v *version) { v.image = "javascript:alert(1)" }, pqerror.CheckViolation, "recipe_versions_image_check"},
		{"blank description", func(v *version) { v.description = "  " }, pqerror.CheckViolation, "recipe_versions_description_check"},
		{"description over 1,000 characters", func(v *version) { v.description = strings.Repeat("a\r\n", 500) + "a" }, pqerror.CheckViolation, "recipe_versions_description_check"},
		{"ingredients with no lines", func(v *version) { v.ingredients = []string{} }, pqerror.CheckViolation, "recipe_versions_ingredients_check"},
		{"a blank ingredient", func(v *version) { v.ingredients = []string{"Lentils", " ", "Salt"} }, pqerror.CheckViolation, "recipe_versions_ingredients_check"},
		{"a line break inside one of the ingredients", func(v *version) { v.ingredients = []string{"Lentils\nLime"} }, pqerror.CheckViolation, "recipe_versions_ingredients_check"},
		{"ingredients over 10,000 characters", func(v *version) { v.ingredients = []string{strings.Repeat("é", 5000), strings.Repeat("é", 5000)} }, pqerror.CheckViolation, "recipe_versions_ingredients_check"},
		{"steps with no lines", func(v *version) { v.steps = []string{} }, pqerror.CheckViolation, "recipe_versions_steps_check"},
		{"a blank last step", func(v *version) { v.steps = []string{"Boil.", ""} }, pqerror.CheckViolation, "recipe_versions_steps_check"},
		{"a line break inside one of the steps", func(v *version) { v.steps = []string{"Lentils\nLime"} }, pqerror.CheckViolation, "recipe_versions_steps_check"},
		{"steps over 20,000 characters", func(v *version) { v.steps = []string{strings.Repeat("é", 10000), strings.Repeat("é", 10000)} }, pqerror.CheckViolation, "recipe_versions_steps_check"},
	} {
		wantRefused(t, save(tt.change), tt.code, tt.constraint, tt.name)
	}

	if err := save(func(v *version) { v.link = "HTTPS://example.com/dal" }); err != nil {
		t.Errorf("replacing the first version, with an upper-case HTTPS link: got %v, want it saved", err)
	}
	wantRefused(t, save(func(*version) {}), pqerror.UniqueViolation, "one_version_replaces_each",
		"a second save can't replace the same version")
}

func TestARecipeAndItsFirstVersionSaveTogether(t *testing.T) {
	t.Parallel()
	db := psqltest.NewDB(t)
	sam, samSpace := newMember(t, "Sam")
	blank := recipe.Recipe{SpaceID: samSpace.ID, TID: tid.New(), AuthorID: sam, Title: " "}
	wantRefused(t, (&RecipeStore{DB: db}).Create(context.Background(), blank), pqerror.CheckViolation,
		"recipe_versions_title_check", "a version needs a title")
	var left int
	if err := db.QueryRow(`SELECT count(*) FROM recipes WHERE space_id = $1`, samSpace.ID).Scan(&left); err != nil || left != 0 {
		t.Errorf("a version that failed to save left %d recipes behind, %v, want 0", left, err)
	}
}

func TestARecipeShowsTheVersionNothingHasReplaced(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db := psqltest.NewDB(t)
	recipes, cooks := &RecipeStore{DB: db}, &CookStore{DB: db}
	sam, samSpace := newMember(t, "Sam")
	id := tid.New()
	dal := recipe.Recipe{SpaceID: samSpace.ID, TID: id, AuthorID: sam, Title: "Dal", Link: "https://example.com/dal"}
	logged := cook.Cook{SpaceID: samSpace.ID, TID: id, AuthorID: sam, RecipeTID: id, Date: december(17)}
	stars := cook.Reaction{SpaceID: samSpace.ID, TID: id, AuthorID: sam, CookTID: id, Stars: 4}
	if err := cooks.Create(ctx, logged, &dal, &stars); err != nil {
		t.Fatal(err)
	}
	for _, v := range []recipe.Version{
		{TID: "jzzzzzzzzzzzz", ReplacesTID: id, Title: "Smoky dal"},
		{TID: "2222222222222", ReplacesTID: "jzzzzzzzzzzzz", Title: "Smoky dal with lime"},
	} {
		v.SpaceID, v.AuthorID, v.RecipeTID = samSpace.ID, sam, id
		if err := recipes.SaveVersion(ctx, v); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := db.Exec(`UPDATE recipe_versions SET created_at = '2001-01-01' WHERE space_id = $1 AND tid = '2222222222222'`, samSpace.ID); err != nil {
		t.Fatal(err)
	}

	got, err := recipes.Get(ctx, samSpace.ID, id)
	if err != nil {
		t.Fatal(err)
	}
	want := recipe.Recipe{SpaceID: samSpace.ID, TID: id, AuthorID: sam, AuthorName: "Sam", Title: "Smoky dal with lime",
		CookCount: 1, LastCooked: got.LastCooked, StarTotal: 4, RatingCount: 1,
		VersionTID: "2222222222222", SavedAt: got.SavedAt, ChangedByName: "Sam"}
	if got.SavedAt.UTC().Format(time.DateOnly) != "2001-01-01" {
		t.Errorf("Get().SavedAt = %v, want when the newest version was saved, 1 January 2001", got.SavedAt)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Get() = %+v, want %+v", got, want)
	}
	if list, err := recipes.List(ctx, []string{samSpace.ID}); err != nil || !reflect.DeepEqual(list, []recipe.Recipe{want}) {
		t.Errorf("List() = %+v, %v, want only %+v", list, err, want)
	}
	middle, err := recipes.GetVersion(ctx, samSpace.ID, id, "jzzzzzzzzzzzz")
	if err != nil || middle.Title != "Smoky dal" {
		t.Errorf("GetVersion() = %+v, %v, want the version that was replaced, Smoky dal", middle, err)
	}
	if _, err := recipes.GetVersion(ctx, samSpace.ID, id, tid.New()); !errors.Is(err, recipe.ErrNotFound) {
		t.Errorf("GetVersion() of an unknown TID error = %v, want ErrNotFound", err)
	}
	first, err := recipes.GetFirstVersion(ctx, samSpace.ID, id)
	if err != nil || first.Title != "Dal" || first.Link != "https://example.com/dal" || first.ChangedByName != "" {
		t.Errorf("GetFirstVersion() = %+v, %v, want the dal as it was added", first, err)
	}

	forRecipe, err := cooks.ListForRecipe(ctx, samSpace.ID, id)
	if err != nil {
		t.Fatal(err)
	}
	forDays, err := cooks.ListForDays(ctx, []string{samSpace.ID}, december(1), december(31))
	if err != nil {
		t.Fatal(err)
	}
	one, err := cooks.Get(ctx, samSpace.ID, id)
	if err != nil {
		t.Fatal(err)
	}
	for name, got := range map[string][]cook.Cook{"the recipe's cooks": forRecipe, "the calendar": forDays, "the cook": {one}} {
		if len(got) != 1 || got[0].RecipeTitle != "Smoky dal with lime" {
			t.Errorf("%s: %+v, want one cook of Smoky dal with lime", name, got)
		}
	}
}

func TestOnlyOneSaveCanReplaceAVersion(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db := psqltest.NewDB(t)
	store := &RecipeStore{DB: db}
	sam, _ := newMember(t, "Sam")
	alex, _ := newMember(t, "Alex")
	kitchen, _ := psqltest.NewSharedSpace(t, db, "Kitchen", sam, alex)
	id := tid.New()
	if err := store.Create(ctx, recipe.Recipe{SpaceID: kitchen, TID: id, AuthorID: sam, Title: "Dal"}); err != nil {
		t.Fatal(err)
	}
	alexs := recipe.Version{SpaceID: kitchen, TID: tid.New(), AuthorID: alex, RecipeTID: id, ReplacesTID: id,
		Title: "Smoky dal", Link: "https://example.com/dal", Image: "https://example.com/dal.jpg", Description: "Quick.",
		Ingredients: []string{"Red lentils"}, Steps: []string{"Boil.", "Fry."}}
	if err := store.SaveVersion(ctx, alexs); err != nil {
		t.Fatal(err)
	}
	sams := recipe.Version{SpaceID: kitchen, TID: tid.New(), AuthorID: sam, RecipeTID: id, ReplacesTID: id, Title: "Dal with lime"}
	if err := store.SaveVersion(ctx, sams); !errors.Is(err, recipe.ErrVersionReplaced) {
		t.Errorf("SaveVersion() replacing a version already replaced error = %v, want ErrVersionReplaced", err)
	}
	got, err := store.Get(ctx, kitchen, id)
	if err != nil {
		t.Fatal(err)
	}
	want := recipe.Recipe{SpaceID: kitchen, TID: id, AuthorID: sam, AuthorName: "Sam",
		Title: "Smoky dal", Link: "https://example.com/dal", Image: "https://example.com/dal.jpg", Description: "Quick.",
		Ingredients: []string{"Red lentils"}, Steps: []string{"Boil.", "Fry."},
		VersionTID: alexs.TID, SavedAt: got.SavedAt, ChangedByName: "Alex"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Get() = %+v, want Alex's version %+v", got, want)
	}
}

func TestDeletingARecipeDeletesItsVersions(t *testing.T) {
	t.Parallel()
	db := psqltest.NewDB(t)
	sam, samSpace := newMember(t, "Sam")
	dal := recipe.Recipe{SpaceID: samSpace.ID, TID: tid.New(), AuthorID: sam, Title: "Dal"}
	store := &RecipeStore{DB: db}
	if err := store.Create(context.Background(), dal); err != nil {
		t.Fatal(err)
	}
	smoky := recipe.Version{SpaceID: samSpace.ID, TID: tid.New(), AuthorID: sam, RecipeTID: dal.TID, ReplacesTID: dal.TID, Title: "Smoky dal"}
	if err := store.SaveVersion(context.Background(), smoky); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`DELETE FROM recipes WHERE space_id = $1 AND tid = $2`, samSpace.ID, dal.TID); err != nil {
		t.Fatal(err)
	}
	var left int
	if err := db.QueryRow(`SELECT count(*) FROM recipe_versions WHERE space_id = $1`, samSpace.ID).Scan(&left); err != nil || left != 0 {
		t.Errorf("deleting the recipe left %d versions, %v, want 0", left, err)
	}
}

func TestVersionsMigrationKeepsEachRecipesDetailsAsItsFirstVersion(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db, err := OpenDB(ctx, psqltest.NewSchemaDSN(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	provider, err := goose.NewProvider(goose.DialectPostgres, db, migrations.FS)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := provider.UpTo(ctx, 12); err != nil {
		t.Fatalf("migrate to before versions: %v", err)
	}
	var ada, spaceID string
	if err := db.QueryRow(`INSERT INTO accounts (name) VALUES ('Ada') RETURNING id`).Scan(&ada); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(`INSERT INTO spaces (kind, owner_id) VALUES ('personal', $1) RETURNING id`, ada).Scan(&spaceID); err != nil {
		t.Fatal(err)
	}
	added := time.Date(2026, time.March, 12, 18, 30, 0, 0, time.UTC)
	chicken := recipe.Recipe{SpaceID: spaceID, TID: "3jzfcijpj2z2a", VersionTID: "3jzfcijpj2z2a", AuthorID: ada, AuthorName: "Ada", SavedAt: added.Add(time.Hour),
		Title: "Chicken", Link: "https://example.com/chicken", Image: "https://example.com/chicken.jpg", Description: "Crisp.\r\nSharp."}
	dal := recipe.Recipe{SpaceID: spaceID, TID: "3jzfcijpj2z2b", VersionTID: "3jzfcijpj2z2b", AuthorID: ada, AuthorName: "Ada", SavedAt: added, Title: "Dal"}
	if _, err := db.Exec(`
		WITH member AS (INSERT INTO space_members (space_id, space_kind, account_id) VALUES ($1, 'personal', $2))
		INSERT INTO recipes (space_id, tid, author_id, title, link, image, description, created_at) VALUES
			($1, '3jzfcijpj2z2a', $2, 'Chicken', 'https://example.com/chicken', 'https://example.com/chicken.jpg', E'Crisp.\r\nSharp.', $3),
			($1, '3jzfcijpj2z2b', $2, 'Dal', NULL, NULL, NULL, $4)`,
		spaceID, ada, chicken.SavedAt, dal.SavedAt); err != nil {
		t.Fatal(err)
	}

	if err := Migrate(ctx, db, migrations.FS, slog.New(slog.DiscardHandler)); err != nil {
		t.Fatal(err)
	}

	store := &RecipeStore{DB: db}
	got, err := store.List(ctx, []string{spaceID})
	if err != nil {
		t.Fatal(err)
	}
	for i := range got {
		got[i].SavedAt = got[i].SavedAt.UTC()
	}
	if want := []recipe.Recipe{chicken, dal}; !reflect.DeepEqual(got, want) {
		t.Errorf("List() after the migration = %+v\nwant %+v", got, want)
	}
	for _, want := range []recipe.Recipe{chicken, dal} {
		var author string
		var saved time.Time
		if err := db.QueryRow(`SELECT author_id, created_at FROM recipe_versions
			WHERE space_id = $1 AND tid = $2 AND recipe_tid = $2 AND replaces_tid IS NULL`, spaceID, want.TID).Scan(&author, &saved); err != nil {
			t.Fatalf("%s's first version: %v", want.Title, err)
		}
		if author != ada || !saved.Equal(want.SavedAt) {
			t.Errorf("%s's first version is by %s at %v, want by Ada when the recipe was added, %v", want.Title, author, saved, want.SavedAt)
		}
	}
}

func TestRecipeStoreListsNewestAddedFirst(t *testing.T) {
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
	if last.SavedAt.IsZero() {
		t.Errorf("List() row has no SavedAt")
	}
	oldest := saved[0]
	oldest.AuthorName, oldest.SavedAt, oldest.VersionTID = "Sam", last.SavedAt, oldest.TID
	if !reflect.DeepEqual(last, oldest) {
		t.Errorf("List() row = %+v, want %+v", last, oldest)
	}

	edit := recipe.Version{SpaceID: samSpace.ID, TID: tid.New(), AuthorID: sam, RecipeTID: oldest.TID, ReplacesTID: oldest.TID, Title: "Edited"}
	if err := store.SaveVersion(ctx, edit); err != nil {
		t.Fatal(err)
	}
	if got, err := store.List(ctx, []string{samSpace.ID}); err != nil || len(got) != 3 || got[2].Title != "Edited" {
		t.Errorf("List() after editing the oldest = %+v, %v, want it still last", got, err)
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
		t.Errorf("List() of Sam's spaces = %q\nwant both spaces' recipes, newest added first, without Alex's own:\n%q", rows, want)
	}
}

func TestARecipesRatingsLeaveOutSpacesYouAreNotIn(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db := psqltest.NewDB(t)
	george, georgeSpace := newMember(t, "George")
	sam, samSpace := newMember(t, "Sam")
	id := tid.New()
	for _, r := range []cook.Reaction{
		{SpaceID: georgeSpace.ID, AuthorID: george, Stars: 5},
		{SpaceID: samSpace.ID, AuthorID: sam, Stars: 1},
	} {
		r.TID, r.CookTID = id, id
		dal := recipe.Recipe{SpaceID: r.SpaceID, TID: id, AuthorID: r.AuthorID, Title: "Dal"}
		c := cook.Cook{SpaceID: r.SpaceID, TID: id, AuthorID: r.AuthorID, RecipeTID: id, Date: december(17)}
		if err := (&CookStore{DB: db}).Create(ctx, c, &dal, &r); err != nil {
			t.Fatal(err)
		}
	}

	got, err := (&RecipeStore{DB: db}).List(ctx, []string{georgeSpace.ID})
	if err != nil || len(got) != 1 {
		t.Fatalf("List() of George's space = %+v, %v, want his dal", got, err)
	}
	if got[0].StarTotal != 5 || got[0].RatingCount != 1 {
		t.Errorf("George's dal has %d stars from %d ratings, want 5 from 1, without the star Sam gave a cook with the same TID",
			got[0].StarTotal, got[0].RatingCount)
	}
}
