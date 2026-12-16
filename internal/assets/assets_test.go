package assets

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

func testBuild() fstest.MapFS {
	return fstest.MapFS{
		".vite/manifest.json": {Data: []byte(`{"src/styles.css":{"file":"assets/styles-def.css",` +
			`"assets":["assets/font-a1.woff2","assets/photo-b2.png"]},"src/main.ts":{"file":"assets/main-abc.js"}}`)},
		"assets/font-a1.woff2":  {Data: []byte("wOF2")},
		"assets/photo-b2.png":   {Data: []byte("PNG")},
		"assets/main-abc.js":    {Data: []byte("console.log(1)")},
		"assets/styles-def.css": {Data: []byte("body{}")},
		"robots.txt":            {Data: []byte("User-agent: *")},
	}
}

func TestTags(t *testing.T) {
	a, err := Load(testBuild())
	if err != nil {
		t.Fatal(err)
	}
	want := `<link rel="stylesheet" href="/static/assets/styles-def.css" />` + "\n  " +
		`<link rel="preload" href="/static/assets/font-a1.woff2" as="font" type="font/woff2" crossorigin />` + "\n  " +
		`<script type="module" src="/static/assets/main-abc.js"></script>`
	if got := string(a.Tags()); got != want {
		t.Errorf("Tags() =\n%s\nwant\n%s", got, want)
	}
}

func TestTagsPreloadOnlyFonts(t *testing.T) {
	a, err := Load(testBuild())
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(a.Tags()), "photo-b2.png") {
		t.Error("Tags() preloads an image the stylesheet uses; only fonts are preloaded, as every page uses them")
	}
}

func TestLoadMissingFile(t *testing.T) {
	for _, file := range []string{"assets/styles-def.css", "assets/font-a1.woff2"} {
		t.Run(file, func(t *testing.T) {
			build := testBuild()
			delete(build, file)
			if _, err := Load(build); err == nil || !strings.Contains(err.Error(), file) {
				t.Errorf("got %v; want an error naming the missing file", err)
			}
		})
	}
}

func TestLoadMissingEntry(t *testing.T) {
	for _, entry := range []string{"src/styles.css", "src/main.ts"} {
		t.Run(entry, func(t *testing.T) {
			build := testBuild()
			build[".vite/manifest.json"] = &fstest.MapFile{Data: []byte(
				strings.Replace(`{"src/styles.css":{"file":"assets/styles-def.css"},"src/main.ts":{"file":"assets/main-abc.js"}}`, entry, "src/other", 1))}
			if _, err := Load(build); err == nil || !strings.Contains(err.Error(), "has no "+entry) {
				t.Errorf("got %v; want an error naming %s", err, entry)
			}
		})
	}
}

func TestLoadScriptImportsCSS(t *testing.T) {
	build := testBuild()
	build[".vite/manifest.json"] = &fstest.MapFile{Data: []byte(
		`{"src/styles.css":{"file":"assets/styles-def.css"},"src/main.ts":{"file":"assets/main-abc.js","css":["assets/main-xyz.css"]}}`)}
	if _, err := Load(build); err == nil || !strings.Contains(err.Error(), "src/main.ts imports CSS") {
		t.Errorf("got %v; want an error saying the script imports CSS", err)
	}
}

func TestServe(t *testing.T) {
	a, err := Load(testBuild())
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		path      string
		served    bool
		cache     string
		wantBytes string
	}{
		{"/static/assets/styles-def.css", true, "public, max-age=31536000, immutable", "body{}"},
		{"/static/robots.txt", true, "no-cache", "User-agent: *"},
		{"/static/.vite/manifest.json", false, "", ""},
		{"/static/assets/", false, "", ""},
		{"/static/missing.js", false, "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			rr := httptest.NewRecorder()
			served := a.Serve(rr, httptest.NewRequest(http.MethodGet, tt.path, nil))
			if served != tt.served {
				t.Fatalf("served = %v, want %v", served, tt.served)
			}
			if !served {
				if rr.Body.Len() > 0 {
					t.Errorf("wrote %q for a file it didn't serve", rr.Body.String())
				}
				return
			}
			if rr.Code != http.StatusOK || rr.Body.String() != tt.wantBytes {
				t.Errorf("got %d %q, want 200 %q", rr.Code, rr.Body.String(), tt.wantBytes)
			}
			if got := rr.Header().Get("Cache-Control"); got != tt.cache {
				t.Errorf("Cache-Control = %q, want %q", got, tt.cache)
			}
			if rr.Header().Get("ETag") == "" {
				t.Error("no ETag")
			}
		})
	}
}
