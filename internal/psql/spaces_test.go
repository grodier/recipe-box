package psql

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"

	"github.com/grodier/recipe-box/internal/account"
	"github.com/grodier/recipe-box/internal/psql/psqltest"
	"github.com/grodier/recipe-box/internal/space"
	"github.com/grodier/recipe-box/migrations"
	"github.com/lib/pq"
	"github.com/lib/pq/pqerror"
	"github.com/pressly/goose/v3"
)

func TestSpaceStorePersonal(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db := psqltest.NewDB(t)
	id, err := (&AccountStore{DB: db}).CreateWithPassword(ctx, "Ada", uniqueEmail(), "correct horse battery")
	if err != nil {
		t.Fatal(err)
	}
	deleteAccount(t, db, id)

	got, err := (&SpaceStore{DB: db}).Personal(ctx, id)
	if err != nil {
		t.Fatalf("Personal() error = %v", err)
	}
	if got.ID == "" || got.Kind != space.Personal || got.Name != "Personal" {
		t.Errorf("Personal() = %+v, want a personal space named Personal", got)
	}
	if want := []account.Account{{ID: id, Name: "Ada"}}; len(got.Members) != 1 || got.Members[0] != want[0] {
		t.Errorf("Personal() members = %+v, want only %+v", got.Members, want)
	}

	if _, err := (&SpaceStore{DB: db}).Personal(ctx, "00000000-0000-0000-0000-000000000000"); !errors.Is(err, space.ErrNotFound) {
		t.Errorf("Personal() of an unknown account error = %v, want ErrNotFound", err)
	}
}

// The database refuses what the spec forbids, so a bug or a hand-written
// query can't get round it. These insert directly.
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

	got, err := (&SpaceStore{DB: db}).Personal(ctx, id)
	if err != nil {
		t.Fatalf("an account made before the migration has no personal space after it: %v", err)
	}
	if len(got.Members) != 1 || got.Members[0].ID != id {
		t.Errorf("its personal space's members = %+v, want only the account", got.Members)
	}
}
