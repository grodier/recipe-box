package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"

	"github.com/grodier/recipe-box/internal/cli"
	"github.com/grodier/recipe-box/internal/psql"
	"github.com/grodier/recipe-box/migrations"
)

// runMigrate runs "www migrate [flags]": it applies the embedded migrations
// the database doesn't have yet and returns the exit code: 2 for invalid
// flags, 1 when the database or a migration fails.
func runMigrate(ctx context.Context, args []string, getenv func(string) string, stdout, stderr io.Writer) int {
	env := "development"
	var dsn string

	fs := flag.NewFlagSet("www migrate", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.StringVar(&env, "env", env, "Environment (development|production)")
	fs.StringVar(&dsn, "db-dsn", dsn, "PostgreSQL DSN")

	if err := cli.SetFlagsFromEnv(fs, getenv); err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	// fs.Parse reports its own errors to stderr.
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}

	var errs []error
	if env != "development" && env != "production" {
		errs = append(errs, fmt.Errorf("invalid environment %q: must be development or production", env))
	}
	if dsn == "" {
		errs = append(errs, errors.New("database DSN must not be empty"))
	}
	if err := errors.Join(errs...); err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}

	logger := cli.NewLogger(stdout, env)
	db, err := psql.OpenDB(ctx, dsn)
	if err != nil {
		logger.Error(fmt.Sprintf("open database: %v", err))
		return 1
	}
	defer db.Close()

	if err := psql.Migrate(ctx, db, migrations.FS, logger); err != nil {
		logger.Error(err.Error())
		return 1
	}
	return 0
}
