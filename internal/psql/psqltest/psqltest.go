// Package psqltest provides helpers for tests that need a real database.
package psqltest

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"os"
	"sync/atomic"
	"testing"
	"time"

	"github.com/lib/pq"
)

// DSN skips the test when RECIPEBOX_TEST_DB_DSN is unset, except in CI, where
// it fails so database tests can't silently stop running.
func DSN(t *testing.T) string {
	t.Helper()
	dsn := os.Getenv("RECIPEBOX_TEST_DB_DSN")
	if dsn == "" {
		if os.Getenv("CI") != "" {
			t.Fatal("RECIPEBOX_TEST_DB_DSN must be set in CI")
		}
		t.Skip("RECIPEBOX_TEST_DB_DSN not set; skipping database test")
	}
	return dsn
}

// NewDB's database is migrated once and shared by every test, so each test
// creates uniquely named rows, deletes them in t.Cleanup, and never truncates.
func NewDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("postgres", DSN(t))
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	t.Cleanup(func() { db.Close() })

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		t.Fatalf("connect to test database: %v", err)
	}
	return db
}

// NewSchemaDSN gives a test its own empty schema, so it can run migrations
// without touching the shared one.
func NewSchemaDSN(t *testing.T) string {
	t.Helper()
	admin := NewDB(t)
	schema := fmt.Sprintf("schema_test_%d", Unique())
	name := pq.QuoteIdentifier(schema)
	if _, err := admin.Exec(`CREATE SCHEMA ` + name); err != nil {
		t.Fatalf("create schema: %v", err)
	}
	t.Cleanup(func() {
		if _, err := admin.Exec(`DROP SCHEMA IF EXISTS ` + name + ` CASCADE`); err != nil {
			t.Errorf("drop schema: %v", err)
		}
	})
	return withSearchPath(DSN(t), schema+",public")
}

var last atomic.Int64

// Unique names test rows. Unlike time.Now().UnixNano(), two parallel tests
// never get the same value.
func Unique() int64 {
	for {
		prev := last.Load()
		next := max(time.Now().UnixNano(), prev+1)
		if last.CompareAndSwap(prev, next) {
			return next
		}
	}
}

func withSearchPath(dsn, path string) string {
	if u, err := url.Parse(dsn); err == nil && (u.Scheme == "postgres" || u.Scheme == "postgresql") {
		q := u.Query()
		q.Set("search_path", path)
		u.RawQuery = q.Encode()
		return u.String()
	}
	return dsn + " search_path=" + path
}
