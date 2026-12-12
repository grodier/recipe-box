// Command www serves the app. Its flags can also be set by RECIPEBOX_
// environment variables; -version prints the build's version and exits.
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

// version identifies the build; a release build sets it to the commit SHA
// with -ldflags "-X main.version=...".
var version = "dev"

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	os.Exit(run(ctx, os.Args[1:], os.Getenv, os.Stdout, os.Stderr))
}

// run serves the app until ctx is canceled and returns the process's exit
// code: 0 on success, -help or -version, 1 when the server fails, 2 for
// invalid configuration.
func run(ctx context.Context, args []string, getenv func(string) string, stdout, stderr io.Writer) int {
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
