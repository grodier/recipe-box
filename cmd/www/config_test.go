package main

import (
	"bytes"
	"context"
	"io"
	"strings"
	"testing"
)

func TestParseConfig(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		env     map[string]string
		want    config
		wantErr bool
	}{
		{"defaults", nil, nil, config{env: "development", port: 8080}, false},
		{"flags", []string{"-port", "9000", "-env", "production"}, nil, config{env: "production", port: 9000}, false},
		{"environment", nil, map[string]string{"RECIPEBOX_PORT": "9001", "RECIPEBOX_ENV": "production"}, config{env: "production", port: 9001}, false},
		{"flag beats environment", []string{"-port", "9002"}, map[string]string{"RECIPEBOX_PORT": "9001"}, config{env: "development", port: 9002}, false},
		{"version", []string{"-version"}, nil, config{env: "development", port: 8080, showVersion: true}, false},
		{"version has no variable", nil, map[string]string{"RECIPEBOX_VERSION": "true"}, config{env: "development", port: 8080}, false},
		{"invalid env", []string{"-env", "staging"}, nil, config{}, true},
		{"port zero", []string{"-port", "0"}, nil, config{}, true},
		{"port too high", []string{"-port", "65536"}, nil, config{}, true},
		{"port not a number", nil, map[string]string{"RECIPEBOX_PORT": "abc"}, config{}, true},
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
