package main

import (
	"bytes"
	"context"
	"io"
	"strings"
	"testing"
)

func TestRunWithUnreachableDatabase(t *testing.T) {
	const password = "hunter2-s3cret"
	// Why: port 1 refuses connections at once, so the test needn't wait for a timeout.
	dsn := "postgres://recipebox:" + password + "@127.0.0.1:1/recipebox?sslmode=disable"

	var stdout, stderr bytes.Buffer
	code := run(context.Background(), []string{"-db-dsn", dsn, "-port", "18081"}, noEnv, &stdout, &stderr)
	if code != 1 {
		t.Fatalf("run() = %d, want 1; stdout:\n%s\nstderr:\n%s", code, stdout.String(), stderr.String())
	}
	out := stdout.String() + stderr.String()
	if !strings.Contains(out, "open database") {
		t.Errorf("output doesn't say \"open database\":\n%s", out)
	}
	if strings.Contains(out, password) {
		t.Errorf("output contains the password:\n%s", out)
	}
}

func TestRunWithMalformedDSNHidesPassword(t *testing.T) {
	const password = "hunter2-s3cret"
	var stdout, stderr bytes.Buffer
	code := run(context.Background(), []string{"-db-dsn", "host=127.0.0.1 port=1 password=" + password + " bogus", "-port", "18081"}, noEnv, &stdout, io.Discard)
	if code != 1 {
		t.Fatalf("run() = %d, want 1; stdout:\n%s\nstderr:\n%s", code, stdout.String(), stderr.String())
	}
	if out := stdout.String(); !strings.Contains(out, "open database") || strings.Contains(out, password) {
		t.Errorf("want an \"open database\" message without the password:\n%s", out)
	}
}
