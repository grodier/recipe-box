package conventions

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestCommentsOnlyOnPublicAPI(t *testing.T) {
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	var found []string
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			switch d.Name() {
			case ".git", "node_modules", "testdata", "web":
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") {
			return nil
		}
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, path, nil, parser.ParseComments)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, path)
		for _, name := range unexportedWithComment(f) {
			found = append(found, rel+":"+strconv.Itoa(fset.Position(name.Pos()).Line)+": "+name.Name)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(found) > 0 {
		t.Errorf("comments on unexported names:\n\t%s\n\n"+
			"Comments go only on public API. Delete these, or start one with \"// Why:\"\n"+
			"when it says something the code can't.", strings.Join(found, "\n\t"))
	}
}

func TestUnexportedWithComment(t *testing.T) {
	src := `package p

// Exported is fine.
func Exported() {}

// helper says what it does.
func helper() {}

// Why: the reason stays.
func kept() {}

//go:noinline
func directiveOnly() {}

// T is fine.
type T struct{}

// method says what it does.
func (T) method() {}

// Group comment.
var (
	A = 1
	b = 2
)

const (
	// C is fine.
	C = 1
	// d says what it is.
	d = 2
)

func bare() {}
`
	f, err := parser.ParseFile(token.NewFileSet(), "p.go", src, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, n := range unexportedWithComment(f) {
		got = append(got, n.Name)
	}
	want := []string{"helper", "method", "b", "d"}
	if strings.Join(got, " ") != strings.Join(want, " ") {
		t.Errorf("flagged %v, want %v", got, want)
	}
}

func unexportedWithComment(f *ast.File) []*ast.Ident {
	var out []*ast.Ident
	check := func(name *ast.Ident, doc *ast.CommentGroup) {
		if !name.IsExported() && name.Name != "_" && !allowed(doc) {
			out = append(out, name)
		}
	}
	for _, decl := range f.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			check(d.Name, d.Doc)
		case *ast.GenDecl:
			for _, spec := range d.Specs {
				switch s := spec.(type) {
				case *ast.TypeSpec:
					check(s.Name, docOf(s.Doc, d))
				case *ast.ValueSpec:
					for _, n := range s.Names {
						check(n, docOf(s.Doc, d))
					}
				}
			}
		}
	}
	return out
}

func docOf(spec *ast.CommentGroup, d *ast.GenDecl) *ast.CommentGroup {
	if spec != nil {
		return spec
	}
	return d.Doc
}

func allowed(doc *ast.CommentGroup) bool {
	if doc == nil {
		return true
	}
	for _, c := range doc.List {
		if strings.HasPrefix(c.Text, "//go:") || strings.HasPrefix(c.Text, "//nolint") {
			continue
		}
		return strings.HasPrefix(c.Text, "// Why:")
	}
	return true
}
