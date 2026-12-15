package ui

import (
	"io/fs"
	"regexp"
	"testing"
)

// Inline styles would get past web/src/tokens.test.ts, which checks only
// stylesheets for raw colours, shadows and tilts.
func TestTemplatesHaveNoInlineStyles(t *testing.T) {
	inline := regexp.MustCompile(`(?i)<style\b|\sstyle\s*=`)
	names, err := fs.Glob(Templates, "templates/*.html")
	if err != nil {
		t.Fatal(err)
	}
	if len(names) == 0 {
		t.Fatal("no templates found")
	}
	for _, name := range names {
		b, err := fs.ReadFile(Templates, name)
		if err != nil {
			t.Fatal(err)
		}
		if loc := inline.FindIndex(b); loc != nil {
			t.Errorf("%s: has inline CSS (%q); put styles in web/src, where the token rules apply", name, b[loc[0]:loc[1]])
		}
	}
}
