package main

import (
	"bytes"
	"context"
	"io"
	"strings"
	"testing"

	"github.com/grodier/recipe-box/internal/psql/psqltest"
)

func noEnv(string) string { return "" }

func TestRunMigrateRequiresDSN(t *testing.T) {
	var stderr bytes.Buffer
	if code := run(context.Background(), []string{"migrate"}, noEnv, io.Discard, &stderr); code != 2 {
		t.Fatalf("run() = %d, want 2", code)
	}
	if want := "database DSN must not be empty"; !strings.Contains(stderr.String(), want) {
		t.Errorf("stderr = %q, want it to contain %q", stderr.String(), want)
	}
}

func TestRunMigrate(t *testing.T) {
	dsn := psqltest.NewSchemaDSN(t)
	migrate := func() string {
		t.Helper()
		var stdout, stderr bytes.Buffer
		if code := run(context.Background(), []string{"migrate", "-db-dsn", dsn}, noEnv, &stdout, &stderr); code != 0 {
			t.Fatalf("run() = %d, want 0; stdout:\n%s\nstderr:\n%s", code, stdout.String(), stderr.String())
		}
		return stdout.String()
	}

	if out := migrate(); !strings.Contains(out, "file=00001_init.sql") || !strings.Contains(out, "applied=1") {
		t.Errorf("first migrate: want 00001_init.sql applied; stdout:\n%s", out)
	}
	if out := migrate(); strings.Contains(out, "applied migration") || !strings.Contains(out, "applied=0") {
		t.Errorf("second migrate: want nothing applied; stdout:\n%s", out)
	}
}

func TestRunMigrateFromEnvironment(t *testing.T) {
	dsn := psqltest.NewSchemaDSN(t)
	getenv := func(k string) string {
		if k == "RECIPEBOX_DB_DSN" {
			return dsn
		}
		return ""
	}
	var stdout bytes.Buffer
	if code := run(context.Background(), []string{"migrate"}, getenv, &stdout, io.Discard); code != 0 {
		t.Fatalf("run() = %d, want 0; stdout:\n%s", code, stdout.String())
	}
}
