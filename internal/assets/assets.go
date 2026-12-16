// Package assets reads the frontend build from its Vite manifest.
package assets

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"html"
	"html/template"
	"io/fs"
	"net/http"
	"path"
	"strings"
)

const (
	stylesheetEntry = "src/styles.css"
	scriptEntry     = "src/main.ts"
)

const staticPrefix = "/static/"

type Assets struct {
	fsys     fs.FS
	versions map[string]string
	tags     template.HTML
}

type manifestEntry struct {
	File   string   `json:"file"`
	CSS    []string `json:"css"`
	Assets []string `json:"assets"`
}

func MustLoad(fsys fs.FS) *Assets {
	a, err := Load(fsys)
	if err != nil {
		panic(fmt.Sprintf("load static files: %v", err))
	}
	return a
}

func Load(fsys fs.FS) (*Assets, error) {
	b, err := fs.ReadFile(fsys, ".vite/manifest.json")
	if err != nil {
		return nil, err
	}
	var manifest map[string]manifestEntry
	if err := json.Unmarshal(b, &manifest); err != nil {
		return nil, fmt.Errorf("parse .vite/manifest.json: %w", err)
	}
	stylesheet, ok := manifest[stylesheetEntry]
	if !ok {
		return nil, fmt.Errorf(".vite/manifest.json has no %s", stylesheetEntry)
	}
	script, ok := manifest[scriptEntry]
	if !ok {
		return nil, fmt.Errorf(".vite/manifest.json has no %s", scriptEntry)
	}
	if len(script.CSS) > 0 {
		return nil, fmt.Errorf("%s imports CSS; stylesheets are an entry of their own, so @import it from %s instead", scriptEntry, stylesheetEntry)
	}

	a := &Assets{fsys: fsys, versions: map[string]string{}}
	err = fs.WalkDir(fsys, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if p == ".vite" {
				return fs.SkipDir
			}
			return nil
		}
		b, err := fs.ReadFile(fsys, p)
		if err != nil {
			return err
		}
		sum := sha256.Sum256(b)
		a.versions[p] = hex.EncodeToString(sum[:])[:12]
		return nil
	})
	if err != nil {
		return nil, err
	}

	for _, src := range []string{stylesheetEntry, scriptEntry} {
		e := manifest[src]
		for _, f := range append([]string{e.File}, e.Assets...) {
			if a.versions[f] == "" {
				return nil, fmt.Errorf(".vite/manifest.json: %s names a missing file %q", src, f)
			}
		}
	}

	href := func(f string) string { return html.EscapeString(staticPrefix + f) }
	tags := []string{fmt.Sprintf(`<link rel="stylesheet" href="%s" />`, href(stylesheet.File))}
	// Every page uses every font the stylesheet names, and without a preload
	// the browser finds them only once the stylesheet has loaded. A font
	// preload needs crossorigin even from the same origin, or it's fetched twice.
	for _, f := range stylesheet.Assets {
		if path.Ext(f) == ".woff2" {
			tags = append(tags, fmt.Sprintf(`<link rel="preload" href="%s" as="font" type="font/woff2" crossorigin />`, href(f)))
		}
	}
	tags = append(tags, fmt.Sprintf(`<script type="module" src="%s"></script>`, href(script.File)))
	a.tags = template.HTML(strings.Join(tags, "\n  "))
	return a, nil
}

func (a *Assets) Tags() template.HTML {
	return a.tags
}

// Serve reports false, writing nothing, when there's no such file, so the
// caller can answer with its own 404. Revalidation uses ETags because embedded
// files have no modification time.
func (a *Assets) Serve(w http.ResponseWriter, r *http.Request) bool {
	name := strings.TrimPrefix(r.URL.Path, staticPrefix)
	version, ok := a.versions[name]
	if !ok {
		return false
	}
	w.Header().Set("ETag", `"`+version+`"`)
	if strings.HasPrefix(name, "assets/") {
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	} else {
		w.Header().Set("Cache-Control", "no-cache")
	}
	http.ServeFileFS(w, r, a.fsys, name)
	return true
}
