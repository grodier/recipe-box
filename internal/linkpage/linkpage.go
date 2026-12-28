// Package linkpage reads a recipe's title, image and description from the web
// page its link opens.
package linkpage

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"slices"
	"strings"
	"syscall"
	"time"

	"golang.org/x/net/html"
	"golang.org/x/net/html/charset"
)

// Details are what a page says about its recipe. Image is an http or https
// address. Image and Description are "" when the page has none.
type Details struct {
	Title, Image, Description string
}

// Read returns the details of the recipe on the page at link. It connects
// only to public addresses. A page without a title is an error.
func Read(ctx context.Context, link string) (Details, error) {
	return read(ctx, newClient(refusePrivate), link)
}

func newClient(checkAddress func(network, address string, c syscall.RawConn) error) *http.Client {
	// Why: the check runs on the address being dialed, so neither a redirect
	// nor a host name that points somewhere private gets past it. A proxy from
	// the environment would be dialed instead of the page, so there is none.
	dialer := &net.Dialer{Control: checkAddress}
	return &http.Client{
		Timeout: 5 * time.Second,
		Transport: &http.Transport{
			DialContext:       dialer.DialContext,
			ForceAttemptHTTP2: true,
			DisableKeepAlives: true,
		},
	}
}

func read(ctx context.Context, client *http.Client, link string) (Details, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, link, nil)
	if err != nil {
		return Details{}, fmt.Errorf("read link's page: %w", err)
	}
	req.Header.Set("User-Agent", "RecipeBox/1.0")
	req.Header.Set("Accept", "text/html,application/xhtml+xml")
	resp, err := client.Do(req)
	if err != nil {
		return Details{}, fmt.Errorf("read link's page: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return Details{}, fmt.Errorf("read link's page: %s answered %s", link, resp.Status)
	}
	contentType := resp.Header.Get("Content-Type")
	if t, _, _ := mime.ParseMediaType(contentType); t != "text/html" && t != "application/xhtml+xml" {
		return Details{}, fmt.Errorf("read link's page: %s is %q, not a web page", link, contentType)
	}
	// Why: a longer page is cut, not refused: its title and recipe data are
	// usually near the top.
	body, err := io.ReadAll(io.LimitReader(resp.Body, 3<<20))
	if err != nil {
		return Details{}, fmt.Errorf("read link's page: %w", err)
	}
	text, err := charset.NewReader(bytes.NewReader(body), contentType)
	if err != nil {
		return Details{}, fmt.Errorf("read link's page: %w", err)
	}
	d := parse(text, resp.Request.URL)
	if d.Title == "" {
		return Details{}, fmt.Errorf("read link's page: %s has no title", link)
	}
	return d, nil
}

func parse(page io.Reader, pageURL *url.URL) Details {
	var recipe, preview, plain Details
	z := html.NewTokenizer(page)
	// Why: a crafted tag or recipe-data script can take about 60 times its size
	// in memory, and production has 512 MB in all. Reading stops at any longer
	// tag, script, comment or text, and what follows it is lost.
	z.SetMaxBuf(512 << 10)
	for z.Next() != html.ErrorToken {
		t := z.Token()
		if t.Type != html.StartTagToken && t.Type != html.SelfClosingTagToken {
			continue
		}
		switch t.Data {
		case "title":
			if plain.Title == "" && z.Next() == html.TextToken {
				plain.Title = plainText(z.Token().Data)
			}
		case "script":
			if recipe == (Details{}) && strings.EqualFold(attr(t, "type"), "application/ld+json") && z.Next() == html.TextToken {
				recipe = recipeData(z.Raw())
			}
		case "meta":
			content := attr(t, "content")
			switch strings.ToLower(cmp.Or(attr(t, "property"), attr(t, "name"))) {
			case "og:title":
				preview.Title = cmp.Or(preview.Title, plainText(content))
			case "og:image":
				preview.Image = cmp.Or(preview.Image, content)
			case "og:description":
				preview.Description = cmp.Or(preview.Description, plainText(content))
			case "description":
				plain.Description = cmp.Or(plain.Description, plainText(content))
			}
		}
	}
	return Details{
		Title:       cmp.Or(recipe.Title, preview.Title, plain.Title),
		Image:       cmp.Or(webAddress(pageURL, recipe.Image), webAddress(pageURL, preview.Image)),
		Description: cmp.Or(recipe.Description, preview.Description, plain.Description),
	}
}

func attr(t html.Token, key string) string {
	for _, a := range t.Attr {
		if a.Key == key {
			return a.Val
		}
	}
	return ""
}

// Why: sites put tags and escaped characters, like &#8217;, in text that
// should have neither.
func plainText(s string) string {
	var b strings.Builder
	z := html.NewTokenizer(strings.NewReader(s))
	for {
		switch z.Next() {
		case html.ErrorToken:
			return strings.Join(strings.Fields(b.String()), " ")
		case html.TextToken:
			b.Write(z.Text())
		default:
			b.WriteByte(' ')
		}
	}
}

func webAddress(pageURL *url.URL, address string) string {
	address = strings.TrimSpace(address)
	u, err := pageURL.Parse(address)
	if err != nil || address == "" || u.Scheme != "http" && u.Scheme != "https" {
		return ""
	}
	return u.String()
}

func recipeData(jsonLD []byte) Details {
	var data any
	if json.Unmarshal(jsonLD, &data) != nil {
		return Details{}
	}
	recipe := findRecipe(data)
	title, _ := recipe["name"].(string)
	description, _ := recipe["description"].(string)
	return Details{Title: plainText(title), Image: imageAddress(recipe["image"]), Description: plainText(description)}
}

func findRecipe(data any) map[string]any {
	switch data := data.(type) {
	case []any:
		for _, item := range data {
			if recipe := findRecipe(item); recipe != nil {
				return recipe
			}
		}
	case map[string]any:
		types, _ := data["@type"].([]any)
		if data["@type"] == "Recipe" || slices.Contains(types, any("Recipe")) {
			return data
		}
		return findRecipe(data["@graph"])
	}
	return nil
}

func imageAddress(image any) string {
	switch image := image.(type) {
	case string:
		return image
	case []any:
		if len(image) > 0 {
			return imageAddress(image[0])
		}
	case map[string]any:
		return imageAddress(image["url"])
	}
	return ""
}

func refusePrivate(_, address string, _ syscall.RawConn) error {
	ap, err := netip.ParseAddrPort(address)
	if err != nil {
		return err
	}
	addr := ap.Addr().Unmap().WithZone("")
	if !addr.IsGlobalUnicast() || addr.IsPrivate() ||
		slices.ContainsFunc(rangesNetipMisses, func(p netip.Prefix) bool { return p.Contains(addr) }) {
		return fmt.Errorf("not a public address: %s", address)
	}
	return nil
}

// Why: addresses in 64:ff9b::/96, 64:ff9b:1::/48, 2001::/32 and 2002::/16 can
// lead to a private IPv4 address.
var rangesNetipMisses = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),
	netip.MustParsePrefix("100.64.0.0/10"),
	netip.MustParsePrefix("192.0.0.0/24"),
	netip.MustParsePrefix("198.18.0.0/15"),
	netip.MustParsePrefix("240.0.0.0/4"),
	netip.MustParsePrefix("64:ff9b::/96"),
	netip.MustParsePrefix("64:ff9b:1::/48"),
	netip.MustParsePrefix("2001::/32"),
	netip.MustParsePrefix("2001:db8::/32"),
	netip.MustParsePrefix("2002::/16"),
	netip.MustParsePrefix("fec0::/10"),
}
