// Package storage keeps files, such as photos, under keys like "a1/b2.jpg":
// in an S3-compatible bucket, or in a local folder for development and tests.
// Both behave the same.
package storage

import (
	"fmt"
	"regexp"
)

// Why: no "..", so a key can't leave its bucket or folder; no capitals, which
// a Mac's disk doesn't tell apart; and nothing a URL would escape.
var keyRX = regexp.MustCompile(`^[a-z0-9_-][a-z0-9._-]*(/[a-z0-9_-][a-z0-9._-]*)*$`)

func checkKey(key string) error {
	if !keyRX.MatchString(key) {
		return fmt.Errorf("invalid storage key %q", key)
	}
	return nil
}
