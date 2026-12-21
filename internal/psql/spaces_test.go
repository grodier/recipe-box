package psql

import (
	"context"
	"database/sql"
	"errors"
	"io"
	"log/slog"
	"slices"
	"strings"
	"testing"

	"github.com/grodier/recipe-box/internal/account"
	"github.com/grodier/recipe-box/internal/psql/psqltest"
	"github.com/grodier/recipe-box/internal/space"
	"github.com/grodier/recipe-box/internal/tid"
	"github.com/grodier/recipe-box/migrations"
	"github.com/lib/pq"
	"github.com/lib/pq/pqerror"
	"github.com/pressly/goose/v3"
)

func TestSpaceStoreListsPersonalThenSharedSpacesByName(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db := psqltest.NewDB(t)
	store := &SpaceStore{DB: db}
	ada, err := (&AccountStore{DB: db}).CreateWithPassword(ctx, "Ada", uniqueEmail(), "correct horse battery")
	if err != nil {
		t.Fatal(err)
	}
	deleteAccount(t, db, ada)
	alex, err := (&AccountStore{DB: db}).CreateWithPassword(ctx, "Alex", uniqueEmail(), "correct horse battery")
	if err != nil {
		t.Fatal(err)
	}
	deleteAccount(t, db, alex)

	got, err := store.List(ctx, ada)
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if len(got) != 1 || got[0].ID == "" || got[0].Key != "self" || got[0].Kind != space.Personal || got[0].Name != "Personal" {
		t.Fatalf("List() of a new account = %+v, want only a personal space named Personal with key self", got)
	}
	personal := got[0]

	clubID, clubKey := psqltest.NewSharedSpace(t, db, "recipe club", ada, alex)
	kitchenID, kitchenKey := psqltest.NewSharedSpace(t, db, "Rodier kitchen", ada)
	psqltest.NewSharedSpace(t, db, "Alex's own", alex)

	got, err = store.List(ctx, ada)
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	want := []space.Space{
		personal,
		{ID: clubID, Key: clubKey, Kind: space.Shared, Name: "recipe club"},
		{ID: kitchenID, Key: kitchenKey, Kind: space.Shared, Name: "Rodier kitchen"},
	}
	if !slices.Equal(got, want) {
		t.Errorf("List() = %+v\nwant Personal, then the shared spaces Ada is in by name, ignoring case:\n%+v", got, want)
	}

	if got, err := store.List(ctx, "00000000-0000-0000-0000-000000000000"); err != nil || len(got) != 0 {
		t.Errorf("List() of an unknown account = %v, %v, want none", got, err)
	}
}

func TestPersonalSpaceRules(t *testing.T) {
	t.Parallel()
	db := psqltest.NewDB(t)
	newAccount := func() string {
		t.Helper()
		var id string
		if err := db.QueryRow(`INSERT INTO accounts (name) VALUES ('Rules') RETURNING id`).Scan(&id); err != nil {
			t.Fatal(err)
		}
		deleteAccount(t, db, id)
		return id
	}
	newPersonalSpace := func(owner string) (string, error) {
		var id string
		err := db.QueryRow(`INSERT INTO spaces (kind, owner_id) VALUES ('personal', $1) RETURNING id`, owner).Scan(&id)
		return id, err
	}
	addMember := func(spaceID, kind, accountID string) error {
		_, err := db.Exec(`INSERT INTO space_members (space_id, space_kind, account_id) VALUES ($1, $2, $3)`, spaceID, kind, accountID)
		return err
	}

	owner := newAccount()
	personal, err := newPersonalSpace(owner)
	if err != nil {
		t.Fatalf("first personal space: %v", err)
	}
	if err := addMember(personal, "personal", owner); err != nil {
		t.Fatalf("owner as member of their personal space: %v", err)
	}

	wantRefused := func(t *testing.T, err error, code pqerror.Code, constraint, why string) {
		t.Helper()
		e := pq.As(err, code)
		if e == nil || e.Constraint != constraint {
			t.Errorf("got error %v, want %s from %s: %s", err, code.Name(), constraint, why)
		}
	}

	t.Run("second personal space for an account", func(t *testing.T) {
		_, err := newPersonalSpace(owner)
		wantRefused(t, err, pqerror.UniqueViolation, "one_personal_space_per_account",
			"every account has exactly one personal space")
	})
	t.Run("second member in a personal space", func(t *testing.T) {
		err := addMember(personal, "personal", newAccount())
		wantRefused(t, err, pqerror.ForeignKeyViolation, "personal_space_member_is_its_owner",
			"a personal space can't be shared, so its owner is its only member")
	})
	t.Run("personal space joined as if shared", func(t *testing.T) {
		err := addMember(personal, "shared", newAccount())
		wantRefused(t, err, pqerror.ForeignKeyViolation, "space_members_space_id_space_kind_fkey",
			"a member row must carry its space's real kind, or the one-member rule could be skipped")
	})
	t.Run("personal space with a TID", func(t *testing.T) {
		_, err := db.Exec(`INSERT INTO spaces (kind, owner_id, tid) VALUES ('personal', $1, $2)`, newAccount(), string(tid.New()))
		wantRefused(t, err, pqerror.CheckViolation, "only_shared_spaces_have_a_tid",
			`the personal space's key is always "self"`)
	})
	t.Run("shared space without a TID", func(t *testing.T) {
		_, err := db.Exec(`INSERT INTO spaces (kind, name) VALUES ('shared', 'Home')`)
		wantRefused(t, err, pqerror.CheckViolation, "only_shared_spaces_have_a_tid",
			"a shared space's TID names it in addresses")
	})
	t.Run("two shared spaces with one TID", func(t *testing.T) {
		_, key := psqltest.NewSharedSpace(t, db, "Home")
		_, err := db.Exec(`INSERT INTO spaces (kind, tid, name) VALUES ('shared', $1, 'Club')`, key)
		wantRefused(t, err, pqerror.UniqueViolation, "one_space_per_tid",
			"an address must name one space")
	})
	t.Run("personal space with a name", func(t *testing.T) {
		_, err := db.Exec(`INSERT INTO spaces (kind, owner_id, name) VALUES ('personal', $1, 'Mine')`, newAccount())
		wantRefused(t, err, pqerror.CheckViolation, "personal_space_has_owner_and_no_name",
			`a personal space is always shown as "Personal" and can't be renamed`)
	})
}

func TestSpacesMigrationGivesExistingAccountsAPersonalSpace(t *testing.T) {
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
	if _, err := provider.UpTo(ctx, 3); err != nil {
		t.Fatalf("migrate to before spaces: %v", err)
	}
	var id string
	if err := db.QueryRow(`INSERT INTO accounts (name) VALUES ('Early') RETURNING id`).Scan(&id); err != nil {
		t.Fatal(err)
	}

	if err := Migrate(ctx, db, migrations.FS, slog.New(slog.NewTextHandler(io.Discard, nil))); err != nil {
		t.Fatal(err)
	}

	var members []string
	rows, err := db.Query(`SELECT m.account_id FROM spaces s JOIN space_members m ON m.space_id = s.id
		WHERE s.kind = 'personal' AND s.owner_id = $1`, id)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var m string
		if err := rows.Scan(&m); err != nil {
			t.Fatal(err)
		}
		members = append(members, m)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if len(members) != 1 || members[0] != id {
		t.Errorf("an account made before the migration has personal space members %v after it, want only %s", members, id)
	}
}

func defaultOf(t *testing.T, store *SpaceStore, accountID string) string {
	t.Helper()
	spaces, err := store.List(context.Background(), accountID)
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	var defaults []string
	for _, sp := range spaces {
		if sp.Default {
			defaults = append(defaults, sp.Name)
		}
	}
	if len(defaults) != 1 {
		t.Fatalf("List() marks %q as the default, want exactly one", defaults)
	}
	return defaults[0]
}

func TestSpaceStoreDefaultSpace(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db := psqltest.NewDB(t)
	store := &SpaceStore{DB: db}
	newAccount := func(name string) string {
		t.Helper()
		id, err := (&AccountStore{DB: db}).CreateWithPassword(ctx, name, uniqueEmail(), "correct horse battery")
		if err != nil {
			t.Fatal(err)
		}
		deleteAccount(t, db, id)
		return id
	}
	newSpace := func(accountID, name string, makeDefault bool) (id string, key tid.TID) {
		t.Helper()
		key = tid.New()
		if err := store.CreateShared(ctx, accountID, key, name, makeDefault); err != nil {
			t.Fatalf("CreateShared(%q) error = %v", name, err)
		}
		t.Cleanup(func() {
			if _, err := db.Exec(`DELETE FROM spaces WHERE tid = $1`, key); err != nil {
				t.Errorf("delete shared space: %v", err)
			}
		})
		if err := db.QueryRow(`SELECT id FROM spaces WHERE tid = $1`, key).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id, key
	}

	ada := newAccount("Ada")
	if got := defaultOf(t, store, ada); got != "Personal" {
		t.Errorf("a new account's default is %q, want Personal", got)
	}

	newSpace(ada, "Club", false)
	if got := defaultOf(t, store, ada); got != "Personal" {
		t.Errorf("after creating a shared space without making it the default, the default is %q, want Personal", got)
	}
	kitchen, kitchenKey := newSpace(ada, "Rodier kitchen", true)
	if got := defaultOf(t, store, ada); got != "Rodier kitchen" {
		t.Errorf("after creating a shared space as the default, the default is %q, want it", got)
	}
	if err := store.CreateShared(ctx, ada, kitchenKey, "Again", true); !errors.Is(err, space.ErrDuplicateTID) {
		t.Errorf("CreateShared() with a TID in use = %v, want space.ErrDuplicateTID", err)
	}

	spaces, err := store.List(ctx, ada)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.SetDefault(ctx, ada, spaces[0].ID); err != nil {
		t.Fatalf("SetDefault(Personal) error = %v", err)
	}
	if got := defaultOf(t, store, ada); got != "Personal" {
		t.Errorf("after SetDefault(Personal), the default is %q", got)
	}
	var stored sql.NullString
	if err := db.QueryRow(`SELECT default_space_id FROM accounts WHERE id = $1`, ada).Scan(&stored); err != nil {
		t.Fatal(err)
	}
	if stored.Valid {
		t.Errorf("SetDefault(Personal) stored %q, want NULL, the one way Personal is stored", stored.String)
	}

	alex := newAccount("Alex")
	theirs, _ := newSpace(alex, "Alex's own", true)
	err = store.SetDefault(ctx, ada, theirs)
	if e := pq.As(err, pqerror.ForeignKeyViolation); e == nil || e.Constraint != "default_space_is_one_of_yours" {
		t.Errorf("SetDefault() to a space Ada isn't in = %v, want default_space_is_one_of_yours refusing it", err)
	}
	if err := store.SetDefault(ctx, ada, "00000000-0000-0000-0000-000000000000"); !errors.Is(err, space.ErrNotFound) {
		t.Errorf("SetDefault() to no space = %v, want space.ErrNotFound", err)
	}
	alexsSpaces, err := store.List(ctx, alex)
	if err != nil {
		t.Fatal(err)
	}
	err = store.SetDefault(ctx, ada, alexsSpaces[0].ID)
	if e := pq.As(err, pqerror.ForeignKeyViolation); e == nil || e.Constraint != "default_space_is_one_of_yours" {
		t.Errorf("SetDefault() to Alex's Personal = %v, want default_space_is_one_of_yours refusing it", err)
	}

	if err := store.SetDefault(ctx, ada, kitchen); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`DELETE FROM space_members WHERE space_id = $1 AND account_id = $2`, kitchen, ada); err != nil {
		t.Fatal(err)
	}
	if got := defaultOf(t, store, ada); got != "Personal" {
		t.Errorf("after leaving her default space, Ada's default is %q, want Personal", got)
	}
	if _, err := db.Exec(`DELETE FROM accounts WHERE id = $1`, alex); err != nil {
		t.Errorf("deleting an account whose default is a shared space: %v", err)
	}
}

func TestSpaceStoreMembersInTheOrderTheyJoined(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db := psqltest.NewDB(t)
	var ids []string
	for _, name := range []string{"Zed", "Ada"} {
		id, err := (&AccountStore{DB: db}).CreateWithPassword(ctx, name, uniqueEmail(), "correct horse battery")
		if err != nil {
			t.Fatal(err)
		}
		deleteAccount(t, db, id)
		ids = append(ids, id)
	}
	spaceID, _ := psqltest.NewSharedSpace(t, db, "Home", ids...)

	got, err := (&SpaceStore{DB: db}).Members(ctx, spaceID)
	if err != nil {
		t.Fatalf("Members() error = %v", err)
	}
	want := []account.Account{{ID: ids[0], Name: "Zed"}, {ID: ids[1], Name: "Ada"}}
	if !slices.Equal(got, want) {
		t.Errorf("Members() = %+v, want %+v", got, want)
	}
}

func TestSharedSpaceNameLength(t *testing.T) {
	t.Parallel()
	db := psqltest.NewDB(t)
	_, err := db.Exec(`INSERT INTO spaces (kind, tid, name) VALUES ('shared', $1, $2)`, string(tid.New()), strings.Repeat("é", 101))
	if e := pq.As(err, pqerror.CheckViolation); e == nil || e.Constraint != "space_name_length" {
		t.Errorf("a name of 101 characters: got %v, want space_name_length refusing it", err)
	}
}
