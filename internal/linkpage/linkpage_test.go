package linkpage

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"syscall"
	"testing"
)

func serve(t *testing.T, h http.HandlerFunc) string {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	return srv.URL
}

func servePage(t *testing.T, body string) string {
	t.Helper()
	return serve(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(body))
	})
}

func TestReadPrefersRecipeDataThenPreviewTagsThenPlainOnes(t *testing.T) {
	const tags = `<title>Lemon chicken | Bon Appétit</title>
		<meta name="description" content="Plain description">
		<meta property="og:title" content="Lemon chicken - Bon Appétit">
		<meta property="og:image" content="https://img.example.com/og.jpg">
		<meta property="og:description" content="Preview description">`
	fromTags := Details{Title: "Lemon chicken - Bon Appétit", Image: "https://img.example.com/og.jpg", Description: "Preview description"}

	for name, tt := range map[string]struct {
		page string
		want Details
	}{
		"recipe data": {
			tags + `<script type="application/ld+json">{"@type": "Recipe", "name": "Lemon chicken",
				"image": "https://img.example.com/ld.jpg", "description": "Recipe description"}</script>`,
			Details{Title: "Lemon chicken", Image: "https://img.example.com/ld.jpg", Description: "Recipe description"},
		},
		"recipe data in a graph, with several types and images": {
			`<script type="application/ld+json">{"@graph": [{"@type": "WebPage", "name": "Page"},
				{"@type": ["Recipe", "NewsArticle"], "name": "Lemon chicken", "image": [{"@type": "ImageObject", "url": "https://img.example.com/1.jpg"}, "https://img.example.com/2.jpg"]}]}</script>`,
			Details{Title: "Lemon chicken", Image: "https://img.example.com/1.jpg"},
		},
		"recipe data in the second script, in a list": {
			`<script type="application/ld+json">{"@type": "Organization", "name": "Bon Appétit"}</script>
			<script type="application/ld+json">[{"@type": "BreadcrumbList"}, {"@type": "Recipe", "name": "Lemon chicken"}]</script>`,
			Details{Title: "Lemon chicken"},
		},
		"gaps in the recipe data come from the tags": {
			tags + `<script type="application/ld+json">{"@type": "Recipe", "name": "Lemon chicken"}</script>`,
			Details{Title: "Lemon chicken", Image: "https://img.example.com/og.jpg", Description: "Preview description"},
		},
		"broken recipe data": {tags + `<script type="application/ld+json">{"@type": "Recipe", "name": </script>`, fromTags},
		"recipe data without a name, before another recipe": {
			tags + `<script type="application/ld+json">{"@type": "Recipe", "description": "Recipe description"}</script>
			<script type="application/ld+json">{"@type": "Recipe", "name": "Related recipe"}</script>`,
			Details{Title: "Lemon chicken - Bon Appétit", Image: "https://img.example.com/og.jpg", Description: "Recipe description"},
		},
		"recipe data too large to decode safely": {
			tags + `<script type="application/ld+json">{"@type": "Recipe", "name": "Lemon chicken", "junk": [` + strings.Repeat(`{"":0},`, 80_000) + `0]}</script>`,
			fromTags,
		},
		"data with odd types": {
			tags + `<script type="application/ld+json">{"@type": "Recipe", "name": 7, "image": {"url": 7}, "description": ["a"]}</script>`,
			fromTags,
		},
		"preview tags": {tags, fromTags},
		"plain tags": {
			`<title> Lemon
				chicken </title><meta name="description" content="Plain description"><svg><title>Menu</title></svg>`,
			Details{Title: "Lemon chicken", Description: "Plain description"},
		},
		"escaped characters and tags in text": {
			`<script type="application/ld+json">{"@type": "Recipe", "name": "Mom&#8217;s mac &amp; cheese", "description": "<p>Rich.</p><p>Quick.</p>"}</script>`,
			Details{Title: "Mom’s mac & cheese", Description: "Rich. Quick."},
		},
		"an image that isn't a web address": {
			`<title>Dal</title><meta property="og:image" content="javascript:alert(1)">`, Details{Title: "Dal"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			got, err := read(context.Background(), newClient(nil), servePage(t, tt.page))
			if err != nil || got != tt.want {
				t.Errorf("Read() = %+v, %v\nwant %+v", got, err, tt.want)
			}
		})
	}
}

func TestReadResolvesTheImageAgainstThePageItLandsOn(t *testing.T) {
	site := serve(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/short" {
			http.Redirect(w, r, "/recipes/dal", http.StatusFound)
			return
		}
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(`<title>Dal</title><meta property="og:image" content="dal.jpg">`))
	})
	got, err := read(context.Background(), newClient(nil), site+"/short")
	if want := site + "/recipes/dal.jpg"; err != nil || got.Image != want {
		t.Errorf("Read() = %+v, %v, want the image at %s", got, err, want)
	}
}

func TestReadDecodesOtherCharacterSets(t *testing.T) {
	link := serve(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=iso-8859-1")
		_, _ = w.Write([]byte("<title>Cr\xe8me br\xfbl\xe9e</title>"))
	})
	if got, err := read(context.Background(), newClient(nil), link); err != nil || got.Title != "Crème brûlée" {
		t.Errorf("Read() = %+v, %v, want the title Crème brûlée", got, err)
	}
}

func TestReadStopsAfter3MB(t *testing.T) {
	padding := strings.Repeat(" ", 3<<20)
	got, err := read(context.Background(), newClient(nil),
		servePage(t, `<title>Dal</title>`+padding+`<meta name="description" content="Too far down">`))
	if want := (Details{Title: "Dal"}); err != nil || got != want {
		t.Errorf("Read() = %+v, %v, want %+v from the first 3 MB", got, err, want)
	}
}

func TestReadStopsAtATagTooLargeToReadSafely(t *testing.T) {
	var names strings.Builder
	for i := range 200_000 {
		fmt.Fprintf(&names, " a%x", i)
	}
	got, err := read(context.Background(), newClient(nil),
		servePage(t, `<title>Dal</title><p`+names.String()+`><meta property="og:title" content="After the tag">`))
	if want := (Details{Title: "Dal"}); err != nil || got != want {
		t.Errorf("Read() = %+v, %v, want %+v from before the tag", got, err, want)
	}
}

func TestReadFailsOnAPageItCantUse(t *testing.T) {
	for name, h := range map[string]http.HandlerFunc{
		"blocked": func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "text/html")
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte("<title>Access denied</title>"))
		},
		"not a web page": func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/pdf")
			_, _ = w.Write([]byte("<title>Dal</title>"))
		},
		"no title": func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "text/html")
			_, _ = w.Write([]byte("<p>Dal</p>"))
		},
	} {
		t.Run(name, func(t *testing.T) {
			if got, err := read(context.Background(), newClient(nil), serve(t, h)); err == nil {
				t.Errorf("Read() = %+v, want an error", got)
			}
		})
	}
}

func TestReadRefusesPrivateAddresses(t *testing.T) {
	asked := false
	local := serve(t, func(http.ResponseWriter, *http.Request) { asked = true })
	port := local[strings.LastIndex(local, ":"):]

	for _, link := range []string{local, "http://localhost" + port, "http://[::ffff:127.0.0.1]" + port} {
		if _, err := Read(context.Background(), link); err == nil {
			t.Errorf("Read(%s) error = %v, want it refused", link, err)
		}
	}

	redirect := serve(t, func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, local, http.StatusFound) })
	client := newClient(func(network, address string, c syscall.RawConn) error {
		if "http://"+address == redirect {
			return nil
		}
		return refusePrivate(network, address, c)
	})
	if _, err := read(context.Background(), client, redirect); err == nil {
		t.Errorf("Read() of a page that redirects to localhost error = %v, want it refused", err)
	}
	if asked {
		t.Error("the server on localhost got a request")
	}

	for address, want := range map[string]bool{
		"127.0.0.1:80":              false,
		"10.0.0.5:80":               false,
		"172.16.0.1:443":            false,
		"192.168.1.1:80":            false,
		"169.254.169.254:80":        false,
		"100.64.0.1:80":             false,
		"0.0.0.0:80":                false,
		"[::1]:80":                  false,
		"[fd00::1]:80":              false,
		"[fe80::1%eth0]:80":         false,
		"[::ffff:10.0.0.5]:80":      false,
		"[64:ff9b::10.0.0.5]:80":    false,
		"93.184.215.14:443":         true,
		"[2606:4700::6810:1]:443":   true,
		"[::ffff:93.184.215.14]:80": true,
	} {
		if err := refusePrivate("tcp", address, nil); (err == nil) != want {
			t.Errorf("refusePrivate(%s) = %v, want allowed: %v", address, err, want)
		}
	}
}
