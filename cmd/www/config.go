package main

import (
	"errors"
	"flag"
	"fmt"
	"io"

	"github.com/grodier/recipe-box/internal/cli"
)

type config struct {
	env         string
	port        int
	showVersion bool
}

func (c config) validate() error {
	var errs []error
	if c.env != "development" && c.env != "production" {
		errs = append(errs, fmt.Errorf("invalid environment %q: must be development or production", c.env))
	}
	if c.port < 1 || c.port > 65535 {
		errs = append(errs, fmt.Errorf("invalid port %d: must be 1-65535", c.port))
	}
	return errors.Join(errs...)
}

// parseConfig reads the configuration from args and, for flags not on the
// command line, from RECIPEBOX_ environment variables looked up with getenv.
// Like the flag package, it writes its errors and the -help output to out, so
// the caller only has to exit.
func parseConfig(args []string, getenv func(string) string, out io.Writer) (config, error) {
	cfg := config{env: "development", port: 8080}

	fs := flag.NewFlagSet("www", flag.ContinueOnError)
	fs.SetOutput(out)
	fs.StringVar(&cfg.env, "env", cfg.env, "Environment (development|production)")
	fs.IntVar(&cfg.port, "port", cfg.port, "Server port")
	fs.BoolVar(&cfg.showVersion, "version", false, "Print the version and exit")

	if err := cli.SetFlagsFromEnv(fs, getenv, "version"); err != nil {
		fmt.Fprintln(out, err)
		return config{}, err
	}
	// fs.Parse reports its own errors to out.
	if err := fs.Parse(args); err != nil {
		return config{}, err
	}
	if cfg.showVersion {
		return cfg, nil
	}
	if err := cfg.validate(); err != nil {
		fmt.Fprintln(out, err)
		return config{}, err
	}
	return cfg, nil
}
