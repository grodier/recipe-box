package web

import (
	"io/fs"
	"maps"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
)

const tokensFile = "tokens.css"

// transparent and currentColor are left out: they stay allowed.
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

// Go's regexp has no lookbehind, so "not part of a longer name" is matched as
// the start of the value or a character that can't be in a name.
var (
	rawColour = regexp.MustCompile(`(?i)#[0-9a-f]{3,8}\b|(?:^|[^-\w])(?:rgba?|hsla?)\(|(?:^|[^-\w])(?:` +
		strings.Join(namedColours, "|") + `)(?:[^-\w]|$)`)
	darkMode       = regexp.MustCompile(`(?i)prefers-color-scheme\s*:\s*dark`)
	cssComments    = regexp.MustCompile(`(?s)/\*.*?\*/`)
	cssURLs        = regexp.MustCompile(`(?i)url\((?:"[^"]*"|'[^']*'|[^)]*)\)`)
	cssStrings     = regexp.MustCompile(`"[^"]*"|'[^']*'`)
	cssDecls       = regexp.MustCompile(`([-\w]+)\s*:\s*([^;{}]+?)\s*[;}]`)
	important      = regexp.MustCompile(`(?i)\s*!important$`)
	rotateFunc     = regexp.MustCompile(`(?i)(?:^|[^-\w])rotate\(([^)]*\)?)\)`)
	singleTokenVar = regexp.MustCompile(`^var\((--[-\w]+)\)$`)
)

// stripCSS drops comments and empties url() and quoted strings, so colours
// inside inline SVG icons and words in font names don't count.
func stripCSS(css string) string {
	css = cssComments.ReplaceAllString(css, "")
	css = cssURLs.ReplaceAllString(css, "url()")
	return cssStrings.ReplaceAllString(css, `""`)
}

func tokenNames(tokensCSS, prefix string) map[string]bool {
	names := map[string]bool{}
	for _, m := range regexp.MustCompile(`(--`+prefix+`-[-\w]+)\s*:`).FindAllStringSubmatch(tokensCSS, -1) {
		names[m[1]] = true
	}
	return names
}

func isToken(value string, names map[string]bool) bool {
	m := singleTokenVar.FindStringSubmatch(strings.TrimSpace(value))
	return m != nil && names[m[1]]
}

// tokenViolations checks the stylesheets in files, by name, against the token
// rules: only tokens.css writes raw colours, shadows and tilts, and nothing
// has a dark-mode rule yet.
func tokenViolations(files map[string]string) []string {
	tokensCSS := stripCSS(files[tokensFile])
	shadows := tokenNames(tokensCSS, "shadow")
	tilts := tokenNames(tokensCSS, "tilt")
	var problems []string

	for _, file := range slices.Sorted(maps.Keys(files)) {
		css := stripCSS(files[file])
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
			if property == "box-shadow" && value != "none" && !isToken(value, shadows) {
				problems = append(problems, at+" isn't a shadow token; use var(--shadow-…) from "+tokensFile+" or none")
			}
			var angles []string
			if property == "rotate" {
				angles = []string{value}
			} else {
				for _, r := range rotateFunc.FindAllStringSubmatch(value, -1) {
					angles = append(angles, r[1])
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
	const tokens = `:root { --bg: #efe6d2; --shadow-plate: 3px 3px 0 #1f2731; --shadow-pressed: none;
    --tilt-1: -1.5deg; }`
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
		{"allows tokens and the colour keywords", `#space-name { color: var(--bg); border: 2px solid currentColor; background: transparent;
        box-shadow: var(--shadow-plate); rotate: var(--tilt-1); font-family: "Rose Red", sans-serif; }
        a:hover { box-shadow: var(--shadow-pressed) !important; transform: rotate(var(--tilt-1)); }
        .icon { background: url("data:image/svg+xml,%3Csvg fill='%23fff'%3E") }
        .flat { box-shadow: none; rotate: none; }`, nil},
		{"names the file and the token rule for a raw hex colour", "body { color: #fff; }", []string{
			`page.css: "color: #fff" writes a raw colour; use a colour token from tokens.css`,
		}},
	}
	for _, value := range []string{"rgb(0 0 0)", "rgba(0,0,0,.5)", "hsl(10 50% 50%)", "white", "Tomato", "1px solid red"} {
		tests = append(tests, testCase{"rejects the raw colour " + value, "p { color: " + value + "; }", []string{
			`page.css: "color: ` + value + `" writes a raw colour; use a colour token from tokens.css`,
		}})
	}
	for _, value := range []string{"2px 2px 0 var(--bg)", "var(--shadow-nope)"} {
		tests = append(tests, testCase{"rejects the shadow " + value, ".card { box-shadow: " + value + "; }", []string{
			`page.css: "box-shadow: ` + value + `" isn't a shadow token; use var(--shadow-…) from tokens.css or none`,
		}})
	}
	for _, decl := range []string{"rotate: 2deg", "transform: translateY(1px) rotate(-3deg)"} {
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
