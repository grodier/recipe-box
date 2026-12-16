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
			case ".git", "node_modules", "testdata":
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
			found = append(found, rel+":"+strconv.Itoa(fset.Position(name.Pos()).Line)+": comment on "+name.Name)
		}
		for _, c := range bodyComments(f) {
			found = append(found, rel+":"+strconv.Itoa(fset.Position(c.Pos()).Line)+": comment in a function body")
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(found) > 0 {
		t.Errorf("comments that aren't public API:\n\t%s\n\n"+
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

func TestBodyComments(t *testing.T) {
	src := `package p

func f() {
	// Says what the next line does.
	x := 1 // trailing
	// Why: the reason stays.
	//nolint:errcheck
	g := func() {
		/* in a closure */
	}
	_, _ = x, g
}

var h = func() {
	// in a top-level closure
}
`
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "p.go", src, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, c := range bodyComments(f) {
		got = append(got, strconv.Itoa(fset.Position(c.Pos()).Line))
	}
	want := []string{"4", "5", "9", "15"}
	if strings.Join(got, " ") != strings.Join(want, " ") {
		t.Errorf("flagged lines %v, want %v", got, want)
	}
}

// Why: a comment inside a function can't be public API, so it must give a
// reason; the comments of an unexported declaration are checked separately.
func bodyComments(f *ast.File) []*ast.CommentGroup {
	var bodies []*ast.BlockStmt
	ast.Inspect(f, func(n ast.Node) bool {
		switch fn := n.(type) {
		case *ast.FuncDecl:
			if fn.Body != nil {
				bodies = append(bodies, fn.Body)
			}
			return false
		case *ast.FuncLit:
			bodies = append(bodies, fn.Body)
			return false
		}
		return true
	})
	var out []*ast.CommentGroup
	for _, c := range f.Comments {
		for _, b := range bodies {
			if c.Pos() > b.Lbrace && c.End() < b.Rbrace {
				if !allowed(c) {
					out = append(out, c)
				}
				break
			}
		}
	}
	return out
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
