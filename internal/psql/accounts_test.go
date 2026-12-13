package psql

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"testing"

	"github.com/grodier/recipe-box/internal/account"
	"github.com/grodier/recipe-box/internal/psql/psqltest"
	"github.com/lib/pq"
)

// uniqueEmail is an address no other test uses, in letter case mixed so
// tests see it lowercased.
func uniqueEmail() string {
	return fmt.Sprintf("Cook-%d@Example.com", psqltest.Unique())
}

func deleteAccount(t *testing.T, db *sql.DB, id string) {
	t.Helper()
	t.Cleanup(func() {
		if _, err := db.Exec(`DELETE FROM accounts WHERE id = $1`, id); err != nil {
			t.Errorf("delete account: %v", err)
		}
	})
}

func TestAccountStoreCreateAndAuthenticate(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db := psqltest.NewDB(t)
	store := &AccountStore{DB: db}
	email := uniqueEmail()

	id, err := store.CreateWithPassword(ctx, "Ada", "  "+email+" ", "correct horse battery")
	if err != nil {
		t.Fatalf("CreateWithPassword() error = %v", err)
	}
	deleteAccount(t, db, id)

	var subject, hash string
	if err := db.QueryRow(`SELECT subject, password_hash FROM sign_in_methods WHERE account_id = $1 AND kind = 'email'`, id).Scan(&subject, &hash); err != nil {
		t.Fatalf("read sign-in method: %v", err)
	}
	if want := account.EmailSubject(email); subject != want {
		t.Errorf("subject = %q, want %q", subject, want)
	}
	if hash == "correct horse battery" || hash == "" {
		t.Errorf("password_hash = %q, want a hash", hash)
	}

	got, err := store.Authenticate(ctx, email, "correct horse battery")
	if err != nil {
		t.Fatalf("Authenticate() error = %v", err)
	}
	if got != (account.Account{ID: id, Name: "Ada"}) {
		t.Errorf("Authenticate() = %+v, want ID %s and name Ada", got, id)
	}

	if got, err := store.Get(ctx, id); err != nil || got.Name != "Ada" {
		t.Errorf("Get() = %+v, %v; want Ada", got, err)
	}

	for name, try := range map[string][2]string{
		"wrong password": {email, "wrong horse battery"},
		"unknown email":  {uniqueEmail(), "correct horse battery"},
	} {
		if _, err := store.Authenticate(ctx, try[0], try[1]); !errors.Is(err, account.ErrWrongEmailOrPassword) {
			t.Errorf("%s: Authenticate() error = %v, want ErrWrongEmailOrPassword", name, err)
		}
	}
}

func TestAccountStoreDuplicateEmail(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db := psqltest.NewDB(t)
	store := &AccountStore{DB: db}
	email := uniqueEmail()

	id, err := store.CreateWithPassword(ctx, "Ada", email, "correct horse battery")
	if err != nil {
		t.Fatal(err)
	}
	deleteAccount(t, db, id)

	before := countAccounts(t, db)
	if _, err := store.CreateWithPassword(ctx, "Grace", account.EmailSubject(email), "another horse battery"); !errors.Is(err, account.ErrDuplicateEmail) {
		t.Fatalf("second CreateWithPassword() error = %v, want ErrDuplicateEmail", err)
	}
	if after := countAccounts(t, db); after != before {
		t.Errorf("accounts went from %d to %d; the refused sign-up left an account behind", before, after)
	}
}

func TestAccountStoreGetUnknown(t *testing.T) {
	t.Parallel()
	store := &AccountStore{DB: psqltest.NewDB(t)}
	if _, err := store.Get(context.Background(), "00000000-0000-0000-0000-000000000000"); !errors.Is(err, account.ErrNotFound) {
		t.Errorf("Get() error = %v, want ErrNotFound", err)
	}
}

func countAccounts(t *testing.T, db *sql.DB) int {
	t.Helper()
	var n int
	if err := db.QueryRow(`SELECT count(*) FROM accounts WHERE name = 'Grace'`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// The database itself refuses what the app's code also prevents, so a bug
// or a hand-written query can't get round it. These insert directly.
func TestSignInMethodRules(t *testing.T) {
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
	insert := func(accountID, kind, subject string, hash any) error {
		_, err := db.Exec(`INSERT INTO sign_in_methods (kind, subject, account_id, password_hash) VALUES ($1, $2, $3, $4)`,
			kind, subject, accountID, hash)
		return err
	}
	pgCode := func(err error) string {
		if e, ok := errors.AsType[*pq.Error](err); ok {
			return string(e.Code)
		}
		return fmt.Sprint(err)
	}

	lower := fmt.Sprintf("cook-%d@example.com", psqltest.Unique())
	if err := insert(newAccount(), "email", lower, "$argon2id$hash"); err != nil {
		t.Fatalf("first email method: %v", err)
	}

	tests := []struct {
		name          string
		kind, subject string
		hash          any
		code          string // 23505 unique_violation, 23514 check_violation
	}{
		{"same email, another account", "email", lower, "$argon2id$hash", "23505"},
		{"same email in capitals", "email", "COOK" + lower[4:], "$argon2id$hash", "23514"},
		{"email with spaces", "email", " " + lower, "$argon2id$hash", "23514"},
		{"email without a password hash", "email", "x" + lower, nil, "23514"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := insert(newAccount(), tt.kind, tt.subject, tt.hash); pgCode(err) != tt.code {
				t.Errorf("insert error = %v, want code %s", err, tt.code)
			}
		})
	}

	t.Run("another kind needs no password", func(t *testing.T) {
		if err := insert(newAccount(), "apple", fmt.Sprintf("Apple-%d", psqltest.Unique()), nil); err != nil {
			t.Errorf("insert error = %v, want none", err)
		}
	})
}
