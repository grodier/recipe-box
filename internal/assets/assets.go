// Package assets reads the frontend build (package web) from its Vite
// manifest: the tags that load its stylesheets and script, and how /static
// serves its files.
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
	"strings"
)

// Entry is the source path of the build's one entry, its manifest key.
const Entry = "src/main.ts"

const staticPrefix = "/static/"

// Assets describes one build, read once at startup.
type Assets struct {
	fsys fs.FS
	// versions maps every file /static serves, by its path in fsys, to the
	// first 12 hex digits of its content's SHA-256: its ETag.
	versions map[string]string
	tags     template.HTML
}

type manifestEntry struct {
	File string   `json:"file"`
	CSS  []string `json:"css"`
}

// MustLoad is Load, panicking on an error: `make assets` builds the frontend,
// and without a build package web doesn't compile.
func MustLoad(fsys fs.FS) *Assets {
	a, err := Load(fsys)
	if err != nil {
		panic(fmt.Sprintf("load static files: %v", err))
	}
	return a
}

// Load reads the build in fsys.
func Load(fsys fs.FS) (*Assets, error) {
	b, err := fs.ReadFile(fsys, ".vite/manifest.json")
	if err != nil {
		return nil, err
	}
	var manifest map[string]manifestEntry
	if err := json.Unmarshal(b, &manifest); err != nil {
		return nil, fmt.Errorf("parse .vite/manifest.json: %w", err)
	}
	entry, ok := manifest[Entry]
	if !ok {
		return nil, fmt.Errorf(".vite/manifest.json has no %s", Entry)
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

	var tags []string
	for _, f := range append(entry.CSS, entry.File) {
		if _, ok := a.versions[f]; !ok {
			return nil, fmt.Errorf(".vite/manifest.json: %s names a missing file %q", Entry, f)
		}
	}
	for _, css := range entry.CSS {
		tags = append(tags, fmt.Sprintf(`<link rel="stylesheet" href="%s" />`, html.EscapeString(staticPrefix+css)))
	}
	tags = append(tags, fmt.Sprintf(`<script type="module" src="%s"></script>`, html.EscapeString(staticPrefix+entry.File)))
	a.tags = template.HTML(strings.Join(tags, "\n  "))
	return a, nil
}

// Tags returns the tags that load the build's stylesheets and script, for a
// page's head.
func (a *Assets) Tags() template.HTML {
	return a.tags
}

// Serve serves the build's file at r's path under /static/, and reports
// whether there was one; when there wasn't, it writes nothing, so the caller
// answers with its own 404. Hashed files (under assets/) are cached for a
// year; anything else must be revalidated against the ETag (embedded files
// have no modification time). Directories and the manifest aren't served.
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
