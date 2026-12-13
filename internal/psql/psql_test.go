package psql

import (
	"context"
	"database/sql"
	"io"
	"io/fs"
	"log/slog"
	"testing"

	"github.com/grodier/recipe-box/internal/psql/psqltest"
	"github.com/grodier/recipe-box/migrations"
)

func TestMigrate(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db, err := OpenDB(ctx, psqltest.NewSchemaDSN(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })

	sources, err := fs.Glob(migrations.FS, "*.sql")
	if err != nil {
		t.Fatal(err)
	}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	for run := 1; run <= 2; run++ {
		if err := Migrate(ctx, db, migrations.FS, logger); err != nil {
			t.Fatalf("run %d: Migrate() error = %v", run, err)
		}
		if got := applied(t, db); got != len(sources) {
			t.Errorf("run %d: applied %d migrations, want %d", run, got, len(sources))
		}
	}
}

func TestOpenDBUnreachable(t *testing.T) {
	t.Parallel()
	_, err := OpenDB(context.Background(), "postgres://nobody@127.0.0.1:1/none?sslmode=disable&connect_timeout=1")
	if err == nil {
		t.Error("OpenDB() of an unreachable database: want an error")
	}
}

func applied(t *testing.T, db *sql.DB) int {
	t.Helper()
	var n int
	if err := db.QueryRow(`SELECT count(*) FROM goose_db_version WHERE version_id > 0`).Scan(&n); err != nil {
		t.Fatalf("count applied migrations: %v", err)
	}
	return n
}
