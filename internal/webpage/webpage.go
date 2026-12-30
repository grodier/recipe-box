// Package webpage reads a web page's title, image and description.
package webpage

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/charset"
)

// Details are the recipe's when the page has recipe data, with any gaps filled
// from the page's own. Any can be "". Image is otherwise a full http or https
// address.
type Details struct {
	Title, Image, Description string
}

// Read follows link wherever it redirects, so client must be from
// fetch.NewClient: even a site the app chose can redirect into the app's own
// network.
func Read(ctx context.Context, client *http.Client, link string) (Details, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, link, nil)
	if err != nil {
		return Details{}, fmt.Errorf("read web page: %w", err)
	}
	req.Header.Set("User-Agent", "RecipeBox/1.0")
	req.Header.Set("Accept", "text/html,application/xhtml+xml")
	resp, err := client.Do(req)
	if err != nil {
		return Details{}, fmt.Errorf("read web page: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return Details{}, fmt.Errorf("read web page: %s answered %s", link, resp.Status)
	}
	contentType := resp.Header.Get("Content-Type")
	if t, _, _ := mime.ParseMediaType(contentType); t != "text/html" && t != "application/xhtml+xml" {
		return Details{}, fmt.Errorf("read web page: %s is %q, not a web page", link, contentType)
	}
	// Why: a longer page is cut, not refused, because its details usually come
	// early.
	body, err := io.ReadAll(io.LimitReader(resp.Body, 3<<20))
	if err != nil {
		return Details{}, fmt.Errorf("read web page: %w", err)
	}
	text, err := charset.NewReader(bytes.NewReader(body), contentType)
	if err != nil {
		return Details{}, fmt.Errorf("read web page: %w", err)
	}
	return parse(text, resp.Request.URL), nil
}

func parse(page io.Reader, pageURL *url.URL) Details {
	var recipe, preview, plain Details
	z := html.NewTokenizer(page)
	// Why: a crafted tag or script can take 80 times its size in memory, and
	// production has 512 MB in all.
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

// Why: sites put tags and escapes, like &#8217;, where plain text belongs.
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
	// Why: some sites put raw line breaks and tabs inside JSON strings, which
	// JSON forbids. Anywhere else in JSON they mean the same as a space.
	jsonLD = bytes.Map(func(r rune) rune {
		if r == '\n' || r == '\r' || r == '\t' {
			return ' '
		}
		return r
	}, jsonLD)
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
