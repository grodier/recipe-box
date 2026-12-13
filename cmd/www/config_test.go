package main

import (
	"bytes"
	"context"
	"io"
	"strings"
	"testing"
)

var dsnFlag = []string{"-db-dsn", "pg"}

func TestParseConfig(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		env     map[string]string
		want    config
		wantErr bool
	}{
		{"defaults", dsnFlag, nil, config{env: "development", port: 8080, dsn: "pg"}, false},
		{"flags", []string{"-port", "9000", "-env", "production", "-db-dsn", "pg"}, nil, config{env: "production", port: 9000, dsn: "pg"}, false},
		{"environment", nil, map[string]string{"RECIPEBOX_PORT": "9001", "RECIPEBOX_ENV": "production", "RECIPEBOX_DB_DSN": "pg"}, config{env: "production", port: 9001, dsn: "pg"}, false},
		{"signup emails flag", []string{"-signup-emails", "a@example.com,b@example.com", "-db-dsn", "pg"}, nil, config{env: "development", port: 8080, dsn: "pg", signupEmails: "a@example.com,b@example.com"}, false},
		{"signup emails environment", dsnFlag, map[string]string{"RECIPEBOX_SIGNUP_EMAILS": "a@example.com"}, config{env: "development", port: 8080, dsn: "pg", signupEmails: "a@example.com"}, false},
		{"flag beats environment", []string{"-port", "9002", "-db-dsn", "flag"}, map[string]string{"RECIPEBOX_PORT": "9001", "RECIPEBOX_DB_DSN": "env"}, config{env: "development", port: 9002, dsn: "flag"}, false},
		{"proxy hops flag", []string{"-proxy-hops", "2", "-db-dsn", "pg"}, nil, config{env: "development", port: 8080, dsn: "pg", proxyHops: 2}, false},
		{"proxy hops environment", dsnFlag, map[string]string{"RECIPEBOX_PROXY_HOPS": "3"}, config{env: "development", port: 8080, dsn: "pg", proxyHops: 3}, false},
		{"proxy hops negative", []string{"-proxy-hops", "-1", "-db-dsn", "pg"}, nil, config{}, true},
		{"proxy hops too many", []string{"-proxy-hops", "4", "-db-dsn", "pg"}, nil, config{}, true},
		{"missing DSN", nil, nil, config{}, true},
		{"version", []string{"-version"}, nil, config{env: "development", port: 8080, showVersion: true}, false},
		{"version has no variable", nil, map[string]string{"RECIPEBOX_VERSION": "true", "RECIPEBOX_DB_DSN": "pg"}, config{env: "development", port: 8080, dsn: "pg"}, false},
		{"invalid env", []string{"-env", "staging", "-db-dsn", "pg"}, nil, config{}, true},
		{"port zero", []string{"-port", "0", "-db-dsn", "pg"}, nil, config{}, true},
		{"port too high", []string{"-port", "65536", "-db-dsn", "pg"}, nil, config{}, true},
		{"port not a number", nil, map[string]string{"RECIPEBOX_PORT": "abc", "RECIPEBOX_DB_DSN": "pg"}, config{}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseConfig(tt.args, func(k string) string { return tt.env[k] }, io.Discard)
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestRunVersion(t *testing.T) {
	var stdout bytes.Buffer
	code := run(context.Background(), []string{"-version"}, func(string) string { return "" }, &stdout, io.Discard)
	if code != 0 || stdout.String() != "dev\n" {
		t.Errorf("run -version = %d, %q; want 0, %q", code, stdout.String(), "dev\n")
	}
}

func TestRunInvalidConfig(t *testing.T) {
	var stderr bytes.Buffer
	code := run(context.Background(), []string{"-port", "0"}, func(string) string { return "" }, io.Discard, &stderr)
	if code != 2 || !strings.Contains(stderr.String(), "invalid port") {
		t.Errorf("run -port 0 = %d, %q; want 2 and the reason", code, stderr.String())
	}
}
