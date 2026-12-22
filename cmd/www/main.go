// Command www serves the app.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"

	"github.com/grodier/recipe-box/internal/cli"
	"github.com/grodier/recipe-box/internal/psql"
	"github.com/grodier/recipe-box/internal/server"
)

var version = "dev"

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	os.Exit(run(ctx, os.Args[1:], os.Getenv, os.Stdout, os.Stderr))
}

func run(ctx context.Context, args []string, getenv func(string) string, stdout, stderr io.Writer) int {
	if len(args) > 0 && args[0] == "migrate" {
		return runMigrate(ctx, args[1:], getenv, stdout, stderr)
	}

	cfg, err := parseConfig(args, getenv, stderr)
	if errors.Is(err, flag.ErrHelp) {
		return 0
	}
	if err != nil {
		return 2
	}
	if cfg.showVersion {
		fmt.Fprintln(stdout, version)
		return 0
	}

	logger := cli.NewLogger(stdout, cfg.env)
	db, err := psql.OpenDB(ctx, cfg.dsn)
	if err != nil {
		logger.Error(fmt.Sprintf("open database: %v", err))
		return 1
	}
	defer db.Close()

	srv := server.New(server.Config{Port: cfg.port, Env: cfg.env, Version: version, SignupEmails: cfg.signupEmails, ProxyHops: cfg.proxyHops}, logger, server.NewSessionManager(db, cfg.env), server.Stores{Accounts: &psql.AccountStore{DB: db}, Spaces: &psql.SpaceStore{DB: db}, Recipes: &psql.RecipeStore{DB: db}, Cooks: &psql.CookStore{DB: db}})
	if err := srv.Serve(ctx); err != nil {
		logger.Error(err.Error())
		return 1
	}
	return 0
}
