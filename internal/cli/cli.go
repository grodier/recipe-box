// Package cli holds what the commands share.
package cli

import (
	"flag"
	"fmt"
	"io"
	"log/slog"
	"strings"
)

// SetFlagsFromEnv sets each flag in fs, except those in skip, from its
// RECIPEBOX_ environment variable (-db-dsn → RECIPEBOX_DB_DSN). Call it
// before fs.Parse so flags on the command line win.
func SetFlagsFromEnv(fs *flag.FlagSet, getenv func(string) string, skip ...string) error {
	var err error
	fs.VisitAll(func(f *flag.Flag) {
		for _, s := range skip {
			if f.Name == s {
				return
			}
		}
		name := envName(f.Name)
		f.Usage += " (env " + name + ")"
		if err != nil {
			return
		}
		if v := getenv(name); v != "" {
			if setErr := f.Value.Set(v); setErr != nil {
				err = fmt.Errorf("invalid value %q for %s: %w", v, name, setErr)
			}
		}
	})
	return err
}

func envName(flagName string) string {
	return "RECIPEBOX_" + strings.ToUpper(strings.ReplaceAll(flagName, "-", "_"))
}

// NewLogger logs JSON in production, for the host's log search, and text
// otherwise, for a terminal.
func NewLogger(out io.Writer, env string) *slog.Logger {
	if env == "production" {
		return slog.New(slog.NewJSONHandler(out, nil))
	}
	return slog.New(slog.NewTextHandler(out, nil))
}
