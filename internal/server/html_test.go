package server

import (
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
	for d := range n.Descendants() {
		if d.Type == xhtml.ElementNode && match(d) {
			return d
		}
	}
	return nil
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
	if attr(n, "aria-hidden") == "true" {
		return ""
	}
	if n.Type == xhtml.TextNode {
		return n.Data
	}
	var b strings.Builder
	for c := range n.ChildNodes() {
		b.WriteString(screenReaderText(c))
	}
	return strings.Join(strings.Fields(b.String()), " ")
}
