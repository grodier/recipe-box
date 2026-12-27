package conventions

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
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
		for _, c := range innerComments(f) {
			found = append(found, rel+":"+strconv.Itoa(fset.Position(c.Pos()).Line)+": comment in a function body or unexported type")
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

func TestSQLAndCSSCommentsSayWhy(t *testing.T) {
	var found []string
	for _, check := range []struct {
		files   string
		pattern *regexp.Regexp
	}{
		{"../../migrations/*.sql", sqlStringOrComment},
		{"../../web/src/*.css", cssComment},
	} {
		paths, err := filepath.Glob(check.files)
		if err != nil {
			t.Fatal(err)
		}
		if len(paths) == 0 {
			t.Errorf("no files match %s", check.files)
		}
		for _, path := range paths {
			// Why: its notes say how the design tokens are used, which no name can.
			if filepath.Base(path) == "tokens.css" {
				continue
			}
			src, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			for _, line := range commentsWithoutWhy(check.pattern, string(src)) {
				found = append(found, strings.TrimPrefix(filepath.ToSlash(path), "../../")+":"+strconv.Itoa(line))
			}
		}
	}
	if len(found) > 0 {
		t.Errorf("SQL and CSS comments that don't start with \"Why:\":\n\t%s\n\n"+
			"Delete these, or start one with \"Why:\" when it says something the code can't.", strings.Join(found, "\n\t"))
	}
}

func TestSQLCommentsWithoutWhy(t *testing.T) {
	src := `-- Says what the migration does.
-- +goose Up
-- Says what the table is.
CREATE TABLE a (
    -- Why: the reason stays,
    -- on both lines.
    b TEXT CHECK (b <> '--'), -- trailing
    c TEXT, -- Why: a trailing reason stays.
    d TEXT /* a block */
);

-- +goose Down
DROP TABLE a;
`
	got := commentsWithoutWhy(sqlStringOrComment, src)
	if want := []int{1, 3, 7, 9}; !slices.Equal(got, want) {
		t.Errorf("flagged lines %v, want %v", got, want)
	}
}

func TestCSSCommentsWithoutWhy(t *testing.T) {
	src := `/* Says what the rule does. */
a {
  --gap: 0; /* trailing */
  color: red; /* Why: a trailing reason stays. */
}
/* Why: the reason stays,
   on both lines. */
/* Two
   lines. */
`
	got := commentsWithoutWhy(cssComment, src)
	if want := []int{1, 3, 8}; !slices.Equal(got, want) {
		t.Errorf("flagged lines %v, want %v", got, want)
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

func TestInnerComments(t *testing.T) {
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

type T struct {
	// Fine on an exported type.
	A int
}

type u struct {
	// Says what the field is.
	A int
	b int // trailing
	// Why: the reason stays.
	c int
	d struct {
		// nested
		e int
	}
}

type i interface {
	// Says what the method does.
	M()
}
`
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "p.go", src, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, c := range innerComments(f) {
		got = append(got, strconv.Itoa(fset.Position(c.Pos()).Line))
	}
	want := []string{"4", "5", "9", "15", "24", "26", "30", "36"}
	if strings.Join(got, " ") != strings.Join(want, " ") {
		t.Errorf("flagged lines %v, want %v", got, want)
	}
}

// Why: a comment inside a function or an unexported type can't be public API,
// so it must give a reason; the comments of an unexported declaration are
// checked separately.
func innerComments(f *ast.File) []*ast.CommentGroup {
	var scopes []ast.Node
	ast.Inspect(f, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncDecl:
			if n.Body != nil {
				scopes = append(scopes, n.Body)
			}
			return false
		case *ast.FuncLit:
			scopes = append(scopes, n.Body)
			return false
		case *ast.TypeSpec:
			if !n.Name.IsExported() {
				scopes = append(scopes, n.Type)
				return false
			}
		}
		return true
	})
	var out []*ast.CommentGroup
	for _, c := range f.Comments {
		for _, s := range scopes {
			if c.Pos() > s.Pos() && c.End() < s.End() {
				if !allowed(c) {
					out = append(out, c)
				}
				break
			}
		}
	}
	return out
}

var (
	gooseLine = regexp.MustCompile(`(?m)^-- \+goose.*$`)
	// Why: strings are matched too, so a "--" inside one isn't taken for a comment.
	sqlStringOrComment = regexp.MustCompile(`(?s)'[^']*'|--[^\n]*(?:\n[ \t]*--[^\n]*)*|/\*.*?\*/`)
	cssComment         = regexp.MustCompile(`(?s)/\*.*?\*/`)
	saysWhy            = regexp.MustCompile(`^(?:--|/\*)\s*Why:`)
)

func commentsWithoutWhy(pattern *regexp.Regexp, src string) []int {
	src = gooseLine.ReplaceAllString(src, "")
	var lines []int
	for _, m := range pattern.FindAllStringIndex(src, -1) {
		if src[m[0]] != '\'' && !saysWhy.MatchString(src[m[0]:m[1]]) {
			lines = append(lines, 1+strings.Count(src[:m[0]], "\n"))
		}
	}
	return lines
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
