package main

import (
	"errors"
	"flag"
	"fmt"
	"io"

	"github.com/grodier/recipe-box/internal/cli"
)

type config struct {
	env          string
	port         int
	dsn          string
	signupEmails string
	showVersion  bool
}

func (c config) validate() error {
	var errs []error
	if c.env != "development" && c.env != "production" {
		errs = append(errs, fmt.Errorf("invalid environment %q: must be development or production", c.env))
	}
	if c.port < 1 || c.port > 65535 {
		errs = append(errs, fmt.Errorf("invalid port %d: must be 1-65535", c.port))
	}
	if c.dsn == "" {
		errs = append(errs, errors.New("database DSN must not be empty"))
	}
	return errors.Join(errs...)
}

func parseConfig(args []string, getenv func(string) string, out io.Writer) (config, error) {
	cfg := config{env: "development", port: 8080}

	fs := flag.NewFlagSet("www", flag.ContinueOnError)
	fs.SetOutput(out)
	fs.StringVar(&cfg.env, "env", cfg.env, "Environment (development|production)")
	fs.IntVar(&cfg.port, "port", cfg.port, "Server port")
	fs.StringVar(&cfg.dsn, "db-dsn", cfg.dsn, "PostgreSQL DSN")
	fs.StringVar(&cfg.signupEmails, "signup-emails", "", "Emails that can sign up without an invite, separated by commas")
	fs.BoolVar(&cfg.showVersion, "version", false, "Print the version and exit")

	if err := cli.SetFlagsFromEnv(fs, getenv, "version"); err != nil {
		fmt.Fprintln(out, err)
		return config{}, err
	}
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
