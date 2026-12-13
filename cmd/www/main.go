// Command www serves the app, and its migrate subcommand applies the
// database migrations.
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
	"github.com/grodier/recipe-box/internal/server"
)

var version = "dev"

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	os.Exit(run(ctx, os.Args[1:], os.Getenv, os.Stdout, os.Stderr))
}

// run runs the command in args and returns the process's exit code: 0 on
// success or -help, 1 when the command fails, 2 for invalid configuration.
// "www migrate [flags]" applies the database migrations; "www [flags]" serves
// the app.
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
	srv := server.New(server.Config{Port: cfg.port, Env: cfg.env, Version: version}, logger)
	if err := srv.Serve(ctx); err != nil {
		logger.Error(err.Error())
		return 1
	}
	return 0
}
