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
	"strings"
)

// The build's two entries: every page links the stylesheet, then the script.
const (
	Stylesheet = "src/styles.css"
	Script     = "src/main.ts"
)

const staticPrefix = "/static/"

type Assets struct {
	fsys     fs.FS
	versions map[string]string
	tags     template.HTML
}

type manifestEntry struct {
	File string   `json:"file"`
	CSS  []string `json:"css"`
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
	stylesheet, ok := manifest[Stylesheet]
	if !ok {
		return nil, fmt.Errorf(".vite/manifest.json has no %s", Stylesheet)
	}
	script, ok := manifest[Script]
	if !ok {
		return nil, fmt.Errorf(".vite/manifest.json has no %s", Script)
	}
	if len(script.CSS) > 0 {
		return nil, fmt.Errorf("%s imports CSS; stylesheets are an entry of their own, so @import it from %s instead", Script, Stylesheet)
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

	for _, src := range []string{Stylesheet, Script} {
		if f := manifest[src].File; a.versions[f] == "" {
			return nil, fmt.Errorf(".vite/manifest.json: %s names a missing file %q", src, f)
		}
	}
	a.tags = template.HTML(fmt.Sprintf(`<link rel="stylesheet" href="%s" />`+"\n  "+`<script type="module" src="%s"></script>`,
		html.EscapeString(staticPrefix+stylesheet.File), html.EscapeString(staticPrefix+script.File)))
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
