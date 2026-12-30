package server

import (
	"slices"
	"strings"
	"testing"

	xhtml "golang.org/x/net/html"
)

func (p page) doc(t *testing.T) *xhtml.Node {
	t.Helper()
	doc, err := xhtml.Parse(strings.NewReader(p.raw))
	if err != nil {
		t.Fatal(err)
	}
	return doc
}

func (p page) element(t *testing.T, id string) (text string, links []string) {
	t.Helper()
	n := find(p.doc(t), hasID(id))
	if n == nil {
		t.Fatalf("%s has no element with id %q:\n%s", p.path, id, p.body)
	}
	for a := range n.Descendants() {
		if href := attr(a, "href"); a.Type == xhtml.ElementNode && a.Data == "a" && href != "" {
			links = append(links, href)
		}
	}
	return textOf(n), links
}

func find(n *xhtml.Node, match func(*xhtml.Node) bool) *xhtml.Node {
	if n == nil {
		return nil
	}
	for d := range n.Descendants() {
		if d.Type == xhtml.ElementNode && match(d) {
			return d
		}
	}
	return nil
}

func findAll(n *xhtml.Node, match func(*xhtml.Node) bool) []*xhtml.Node {
	var found []*xhtml.Node
	for d := range n.Descendants() {
		if d.Type == xhtml.ElementNode && match(d) {
			found = append(found, d)
		}
	}
	return found
}

func hasID(id string) func(*xhtml.Node) bool {
	return func(n *xhtml.Node) bool { return attr(n, "id") == id }
}

func attr(n *xhtml.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val
		}
	}
	return ""
}

func has(n *xhtml.Node, key string) bool {
	return slices.ContainsFunc(n.Attr, func(a xhtml.Attribute) bool { return a.Key == key })
}

func textOf(n *xhtml.Node) string {
	var b strings.Builder
	for d := range n.Descendants() {
		if d.Type == xhtml.TextNode {
			b.WriteString(d.Data)
		}
	}
	return b.String()
}

func screenReaderText(n *xhtml.Node) string {
	return strings.Join(strings.Fields(unhiddenText(n)), " ")
}

func unhiddenText(n *xhtml.Node) string {
	if attr(n, "aria-hidden") == "true" {
		return ""
	}
	if n.Type == xhtml.TextNode {
		return n.Data
	}
	var b strings.Builder
	for c := range n.ChildNodes() {
		b.WriteString(unhiddenText(c))
	}
	return b.String()
}

func topBar(t *testing.T, p page) *xhtml.Node {
	t.Helper()
	bar := find(p.doc(t), tag("header"))
	if bar == nil {
		t.Fatalf("%s has no header:\n%s", p.path, p.body)
	}
	return bar
}

func cancelLink(t *testing.T, p page) string {
	t.Helper()
	save := find(p.doc(t), func(n *xhtml.Node) bool {
		return n.Data == "button" && attr(n, "type") == "submit" && strings.TrimSpace(textOf(n)) == "Save"
	})
	if save == nil {
		t.Fatalf("%s has no Save button:\n%s", p.path, p.body)
	}
	cancel := find(save.Parent, func(n *xhtml.Node) bool { return n.Data == "a" && strings.TrimSpace(textOf(n)) == "Cancel" })
	if cancel == nil {
		t.Fatalf("%s has no Cancel beside Save:\n%s", p.path, p.body)
	}
	return attr(cancel, "href")
}

func backLink(t *testing.T, p page) (href, text string) {
	t.Helper()
	back := find(find(p.doc(t), tag("main")), tag("a"))
	if back == nil {
		t.Fatalf("%s doesn't start with a back link:\n%s", p.path, p.body)
	}
	return attr(back, "href"), screenReaderText(back)
}

func tag(name string) func(*xhtml.Node) bool {
	return func(n *xhtml.Node) bool { return n.Data == name }
}

func linkTo(href string) func(*xhtml.Node) bool {
	return func(n *xhtml.Node) bool { return n.Data == "a" && attr(n, "href") == href }
}

func (p page) wantAccount(t *testing.T, name string) {
	t.Helper()
	link := find(topBar(t, p), linkTo("/settings"))
	if link == nil {
		t.Fatalf("%s's top bar has no link to /settings:\n%s", p.path, p.body)
	}
	if got, want := attr(link, "aria-label"), name+": spaces and settings"; got != want {
		t.Errorf("top bar's settings link says %q, want %q", got, want)
	}
}

func (p page) input(t *testing.T, name string) *xhtml.Node {
	t.Helper()
	in := find(p.doc(t), func(n *xhtml.Node) bool { return n.Data == "input" && attr(n, "name") == name })
	if in == nil {
		t.Fatalf("%s has no input named %q:\n%s", p.path, name, p.body)
	}
	return in
}

func (p page) formValue(t *testing.T, name string) string {
	t.Helper()
	return attr(p.input(t, name), "value")
}

func (p page) checked(t *testing.T, name string) bool {
	t.Helper()
	for _, a := range p.input(t, name).Attr {
		if a.Key == "checked" {
			return true
		}
	}
	return false
}

func (p page) field(t *testing.T, name string) *xhtml.Node {
	t.Helper()
	in := find(p.doc(t), func(n *xhtml.Node) bool { return attr(n, "name") == name })
	if in == nil {
		t.Fatalf("%s has no field named %q:\n%s", p.path, name, p.body)
	}
	return in
}

func (p page) fieldError(t *testing.T, name string) string {
	t.Helper()
	if attr(p.field(t, name), "aria-invalid") != "true" {
		return ""
	}
	return p.description(t, name)
}

func (p page) description(t *testing.T, name string) string {
	t.Helper()
	var text []string
	for id := range strings.FieldsSeq(attr(p.field(t, name), "aria-describedby")) {
		if n := find(p.doc(t), hasID(id)); n != nil {
			text = append(text, screenReaderText(n))
		}
	}
	return strings.TrimSpace(strings.Join(text, " "))
}

func (p page) mainText(t *testing.T) string {
	t.Helper()
	var text []string
	for n := range find(p.doc(t), tag("main")).ChildNodes() {
		if n.Type == xhtml.ElementNode && find(n, func(a *xhtml.Node) bool { return attr(a, "class") == "back" }) == nil {
			text = append(text, unhiddenText(n))
		}
	}
	return strings.Join(strings.Fields(strings.Join(text, " ")), " ")
}

func spaceLinks(t *testing.T, p page) []string {
	t.Helper()
	nav := find(p.doc(t), func(n *xhtml.Node) bool { return n.Data == "nav" && attr(n, "aria-label") == "Spaces" })
	if nav == nil {
		return nil
	}
	var links []string
	for _, a := range findAll(nav, tag("a")) {
		links = append(links, screenReaderText(a)+" "+attr(a, "href")+" "+attr(a, "aria-current"))
	}
	return links
}

func byline(t *testing.T, p page) string {
	t.Helper()
	added := find(p.doc(t), tag("time"))
	if added == nil {
		t.Fatalf("%s doesn't say when the recipe was added:\n%s", p.path, p.body)
	}
	return strings.Join(strings.Fields(textOf(added.Parent)), " ")
}

// Why: returns nil rather than failing, so a test can check that a page
// lacks the list.
func listAfter(t *testing.T, p page, heading string) *xhtml.Node {
	t.Helper()
	if n := elementAfter(t, p, heading); n != nil && n.Data == "ul" {
		return n
	}
	return nil
}

func elementAfter(t *testing.T, p page, heading string) *xhtml.Node {
	t.Helper()
	h := find(p.doc(t), func(n *xhtml.Node) bool {
		return (n.Data == "h2" || n.Data == "h3") && screenReaderText(n) == heading
	})
	if h == nil {
		return nil
	}
	for n := h.NextSibling; n != nil; n = n.NextSibling {
		if n.Type == xhtml.ElementNode {
			return n
		}
	}
	return nil
}
