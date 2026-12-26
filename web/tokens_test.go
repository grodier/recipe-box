package web

import (
	"io/fs"
	"maps"
	"math"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

const tokensFile = "tokens.css"

// Why: transparent and currentColor are left out, so they stay allowed.
var namedColours = strings.Fields(`aliceblue antiquewhite aqua aquamarine azure beige bisque black blanchedalmond
blue blueviolet brown burlywood cadetblue chartreuse chocolate coral cornflowerblue cornsilk crimson
cyan darkblue darkcyan darkgoldenrod darkgray darkgreen darkgrey darkkhaki darkmagenta darkolivegreen
darkorange darkorchid darkred darksalmon darkseagreen darkslateblue darkslategray darkslategrey
darkturquoise darkviolet deeppink deepskyblue dimgray dimgrey dodgerblue firebrick floralwhite
forestgreen fuchsia gainsboro ghostwhite gold goldenrod gray green greenyellow grey honeydew hotpink
indianred indigo ivory khaki lavender lavenderblush lawngreen lemonchiffon lightblue lightcoral
lightcyan lightgoldenrodyellow lightgray lightgreen lightgrey lightpink lightsalmon lightseagreen
lightskyblue lightslategray lightslategrey lightsteelblue lightyellow lime limegreen linen magenta
maroon mediumaquamarine mediumblue mediumorchid mediumpurple mediumseagreen mediumslateblue
mediumspringgreen mediumturquoise mediumvioletred midnightblue mintcream mistyrose moccasin
navajowhite navy oldlace olive olivedrab orange orangered orchid palegoldenrod palegreen
paleturquoise palevioletred papayawhip peru pink plum powderblue purple rebeccapurple red rosybrown
royalblue saddlebrown salmon sandybrown seagreen seashell sienna silver skyblue slateblue slategray
slategrey snow springgreen steelblue tan teal thistle tomato turquoise violet wheat white whitesmoke
yellow yellowgreen`)

// Why: Go's regexp has no lookbehind, so "not part of a longer name" is
// matched as the start of the value or a character that can't be in a name.
var (
	rawColour = regexp.MustCompile(`(?i)#[0-9a-f]{3,8}\b|(?:^|[^-\w])(?:rgba?|hsla?)\(|(?:^|[^-\w])(?:` +
		strings.Join(namedColours, "|") + `)(?:[^-\w]|$)`)
	darkMode       = regexp.MustCompile(`(?i)prefers-color-scheme\s*:\s*dark`)
	cssComments    = regexp.MustCompile(`(?s)/\*.*?\*/`)
	cssURLs        = regexp.MustCompile(`(?i)url\((?:"[^"]*"|'[^']*'|[^)]*)\)`)
	cssStrings     = regexp.MustCompile(`"[^"]*"|'[^']*'`)
	cssDecls       = regexp.MustCompile(`([-\w]+)\s*:\s*([^;{}]+?)\s*[;}]`)
	important      = regexp.MustCompile(`(?i)\s*!important$`)
	rotateFunc     = regexp.MustCompile(`(?i)([-\w]*)rotate\(([^)]*\)?)\)`)
	singleTokenVar = regexp.MustCompile(`^var\((--[-\w]+)\)$`)
)

// Why: emptying url() and strings keeps colours in inline SVG icons and words
// in font names from counting.
func stripCSS(css string) string {
	css = cssComments.ReplaceAllString(css, "")
	css = cssURLs.ReplaceAllString(css, "url()")
	return cssStrings.ReplaceAllString(css, `""`)
}

func tiltTokens(tokensCSS string) map[string]bool {
	names := map[string]bool{}
	for _, m := range regexp.MustCompile(`(--tilt-[-\w]+)\s*:`).FindAllStringSubmatch(tokensCSS, -1) {
		names[m[1]] = true
	}
	return names
}

func isToken(value string, names map[string]bool) bool {
	m := singleTokenVar.FindStringSubmatch(strings.TrimSpace(value))
	return m != nil && names[m[1]]
}

func tokenViolations(byName map[string]string) []string {
	tokensCSS := stripCSS(byName[tokensFile])
	tilts := tiltTokens(tokensCSS)
	var problems []string

	for _, file := range slices.Sorted(maps.Keys(byName)) {
		css := stripCSS(byName[file])
		if darkMode.MatchString(css) {
			problems = append(problems, file+": has a prefers-color-scheme: dark rule; the look is light only for now")
		}
		if file == tokensFile {
			continue
		}
		for _, m := range cssDecls.FindAllStringSubmatch(css, -1) {
			property := strings.ToLower(m[1])
			value := important.ReplaceAllString(m[2], "")
			at := file + `: "` + property + ": " + value + `"`
			if rawColour.MatchString(value) {
				problems = append(problems, at+" writes a raw colour; use a colour token from "+tokensFile)
			}
			if property == "box-shadow" && value != "none" {
				problems = append(problems, at+" adds a shadow; nothing has one")
			}
			var angles []string
			if property == "rotate" {
				angles = []string{value}
			} else {
				for _, r := range rotateFunc.FindAllStringSubmatch(value, -1) {
					// Why: text before rotate( makes it a longer name, like myrotate(), not rotate().
					if r[1] == "" {
						angles = append(angles, r[2])
					}
				}
			}
			for _, angle := range angles {
				if angle != "none" && !isToken(angle, tilts) {
					problems = append(problems, at+" isn't a tilt token; use var(--tilt-…) from "+tokensFile)
				}
			}
		}
	}
	return problems
}

func TestStylesheetsKeepTokenRules(t *testing.T) {
	stylesheets := map[string]string{}
	err := fs.WalkDir(os.DirFS("src"), ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".css") {
			return err
		}
		b, err := fs.ReadFile(os.DirFS("src"), p)
		stylesheets[p] = string(b)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := stylesheets[tokensFile]; !ok {
		t.Fatalf("no src/%s", tokensFile)
	}
	for _, p := range tokenViolations(stylesheets) {
		t.Error(p)
	}
}

func TestTokenViolations(t *testing.T) {
	const tokens = `:root { --bg: #ffffff; --tilt-1: -1.5deg; }`
	check := func(css string) []string {
		return tokenViolations(map[string]string{tokensFile: tokens, "page.css": css})
	}

	type testCase struct {
		name string
		css  string
		want []string
	}
	tests := []testCase{
		{"lets the tokens file write raw values", "", nil},
		{"allows tokens and the colour keywords", `#space-name { color: var(--bg); border: 2px solid currentColor; background: transparent; rotate: var(--tilt-1); font-family: "Rose Red", sans-serif; }
        a:hover { box-shadow: none !important; transform: rotate(var(--tilt-1)); }
        .icon { background: url("data:image/svg+xml,%3Csvg fill='%23fff'%3E") }
        .flat { box-shadow: none; rotate: none; }`, nil},
		{"names the file and the token rule for a raw hex colour", "body { color: #fff; }", []string{
			`page.css: "color: #fff" writes a raw colour; use a colour token from tokens.css`,
		}},
		{"rejects a shadow", ".card { box-shadow: 2px 2px 0 var(--bg); }", []string{
			`page.css: "box-shadow: 2px 2px 0 var(--bg)" adds a shadow; nothing has one`,
		}},
	}
	for _, value := range []string{"rgb(0 0 0)", "rgba(0,0,0,.5)", "hsl(10 50% 50%)", "white", "Tomato", "1px solid red"} {
		tests = append(tests, testCase{"rejects the raw colour " + value, "p { color: " + value + "; }", []string{
			`page.css: "color: ` + value + `" writes a raw colour; use a colour token from tokens.css`,
		}})
	}
	for _, decl := range []string{"rotate: 2deg", "transform: translateY(1px) rotate(-3deg)", "transform: rotate(var(--tilt-1))rotate(5deg)"} {
		tests = append(tests, testCase{"rejects " + decl, ".photo { " + decl + "; }", []string{
			`page.css: "` + decl + `" isn't a tilt token; use var(--tilt-…) from tokens.css`,
		}})
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := check(tt.css); !slices.Equal(got, tt.want) {
				t.Errorf("got\n%q\nwant\n%q", got, tt.want)
			}
		})
	}

	t.Run("rejects a dark-mode rule in any stylesheet, the tokens file included", func(t *testing.T) {
		const dark = "@media (prefers-color-scheme: dark) { body { color: var(--bg); } }"
		got := tokenViolations(map[string]string{tokensFile: tokens + dark, "page.css": dark})
		want := []string{
			"page.css: has a prefers-color-scheme: dark rule; the look is light only for now",
			"tokens.css: has a prefers-color-scheme: dark rule; the look is light only for now",
		}
		if !slices.Equal(got, want) {
			t.Errorf("got\n%q\nwant\n%q", got, want)
		}
	})
}

func tokenColour(t *testing.T, tokensCSS, name string) string {
	t.Helper()
	value := regexp.MustCompile(regexp.QuoteMeta(name) + `:\s*([^;]+);`).FindStringSubmatch(tokensCSS)
	if value == nil {
		t.Fatalf("no token %s in %s", name, tokensFile)
	}
	if other := regexp.MustCompile(`var\((--[-\w]+)\)`).FindStringSubmatch(value[1]); other != nil {
		return tokenColour(t, tokensCSS, other[1])
	}
	hex := regexp.MustCompile(`#[0-9a-f]{6}\b`).FindString(value[1])
	if hex == "" {
		t.Fatalf("%s: %s has no six-digit hex colour", name, value[1])
	}
	return hex
}

func wcagContrast(t *testing.T, a, b string) float64 {
	t.Helper()
	luminance := func(hex string) float64 {
		var sum float64
		for i, weight := range []float64{0.2126, 0.7152, 0.0722} {
			n, err := strconv.ParseUint(hex[1+2*i:3+2*i], 16, 8)
			if err != nil {
				t.Fatal(err)
			}
			c := float64(n) / 255
			if c <= 0.04045 {
				c /= 12.92
			} else {
				c = math.Pow((c+0.055)/1.055, 2.4)
			}
			sum += weight * c
		}
		return sum
	}
	la, lb := luminance(a), luminance(b)
	return (max(la, lb) + 0.05) / (min(la, lb) + 0.05)
}

func TestWCAGContrast(t *testing.T) {
	tests := []struct {
		a, b string
		want float64
	}{
		{"#000000", "#ffffff", 21},
		{"#ffffff", "#ffffff", 1},
		{"#ffffff", "#767676", 4.54},
	}
	for _, tt := range tests {
		if got := wcagContrast(t, tt.a, tt.b); math.Abs(got-tt.want) > 0.005 {
			t.Errorf("wcagContrast(%s, %s) = %.3f, want %.2f", tt.a, tt.b, got, tt.want)
		}
	}
}

func TestTokensStandOut(t *testing.T) {
	b, err := os.ReadFile("src/" + tokensFile)
	if err != nil {
		t.Fatal(err)
	}
	tokensCSS := stripCSS(string(b))
	tests := []struct {
		what, token, on string
		want            float64
	}{
		{"text", "--text", "--bg", 4.5},
		{"small print", "--muted", "--bg", 4.5},
		{"small print on what's chosen", "--muted", "--accent-soft", 4.5},
		{"small print under a pointer", "--muted", "--hover", 4.5},
		{"the main button's text", "--accent-text", "--accent", 4.5},
		{"the main button's text under a pointer", "--accent-text", "--accent-hover", 4.5},
		{"links and the main button", "--accent", "--bg", 4.5},
		{"links on what's chosen", "--accent", "--accent-soft", 4.5},
		{"an outlined button's text under a pointer", "--accent", "--hover", 4.5},
		{"error text and the edge of its field", "--danger", "--bg", 4.5},
		{"error text on its pale red", "--danger", "--danger-soft", 4.5},
		{"today", "--text", "--today", 4.5},
		{"an avatar's letter", "--text", "--avatar", 4.5},
		{"an outlined button's edge", "--edge-button", "--bg", 3},
		{"a field's edge", "--edge-field", "--bg", 3},
		{"a star's edge", "--star-edge", "--bg", 3},
		{"a star's edge on the selected day", "--star-edge", "--accent-soft", 3},
		{"the edge of a star not given", "--line-strong", "--bg", 3},
		{"the focus ring", "--focus", "--bg", 3},
	}
	for _, tt := range tests {
		got := wcagContrast(t, tokenColour(t, tokensCSS, tt.token), tokenColour(t, tokensCSS, tt.on))
		if got < tt.want {
			t.Errorf("%s: %s on %s has %.2f:1 contrast, want at least %.1f:1", tt.what, tt.token, tt.on, got, tt.want)
		}
	}
}
