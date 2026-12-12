package cli

import (
	"flag"
	"strings"
	"testing"
)

func TestSetFlagsFromEnv(t *testing.T) {
	env := map[string]string{"RECIPEBOX_DB_DSN": "postgres://x", "RECIPEBOX_PORT": "9000", "RECIPEBOX_VERSION": "true"}
	fs := flag.NewFlagSet("test", flag.ContinueOnError)
	dsn := fs.String("db-dsn", "", "DSN")
	port := fs.Int("port", 8080, "Port")
	version := fs.Bool("version", false, "Print the version")

	if err := SetFlagsFromEnv(fs, func(k string) string { return env[k] }, "version"); err != nil {
		t.Fatal(err)
	}
	if *dsn != "postgres://x" || *port != 9000 {
		t.Errorf("got dsn %q, port %d; want postgres://x, 9000", *dsn, *port)
	}
	if *version {
		t.Error("-version was set from the environment; it has no variable")
	}
	if u := fs.Lookup("port").Usage; !strings.HasSuffix(u, "(env RECIPEBOX_PORT)") {
		t.Errorf("port usage %q doesn't name its variable", u)
	}
	if u := fs.Lookup("version").Usage; strings.Contains(u, "env") {
		t.Errorf("version usage %q names a variable", u)
	}
}

func TestSetFlagsFromEnvInvalid(t *testing.T) {
	fs := flag.NewFlagSet("test", flag.ContinueOnError)
	fs.Int("port", 8080, "Port")
	err := SetFlagsFromEnv(fs, func(string) string { return "abc" })
	if err == nil || !strings.Contains(err.Error(), "RECIPEBOX_PORT") {
		t.Errorf("got %v; want an error naming RECIPEBOX_PORT", err)
	}
}
