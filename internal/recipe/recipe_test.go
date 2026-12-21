package recipe

import "testing"

func TestParseLink(t *testing.T) {
	for in, want := range map[string]string{
		"https://www.bonappetit.com/recipe/lemon-chicken": "https://www.bonappetit.com/recipe/lemon-chicken",
		"http://smittenkitchen.com/2024/01/gnocchi":       "http://smittenkitchen.com/2024/01/gnocchi",
		"bonappetit.com/recipe/lemon-chicken":             "https://bonappetit.com/recipe/lemon-chicken",
		"www.instagram.com/p/abc":                         "https://www.instagram.com/p/abc",
		"HTTPS://Example.com/Dal":                         "HTTPS://Example.com/Dal",
		"example.com:8080/dal":                            "https://example.com:8080/dal",
		"bonappetit.com/dal?ref=https://x.com":            "https://bonappetit.com/dal?ref=https://x.com",
	} {
		got, ok := ParseLink(in)
		if !ok || got != want {
			t.Errorf("ParseLink(%q) = %q, %v; want %q, true", in, got, ok, want)
		}
	}
}

func TestParseLinkRefusesWhatIsNotAWebAddress(t *testing.T) {
	for _, in := range []string{
		"javascript:alert(1)",
		"ftp://example.com/dal",
		"file:///etc/passwd",
		"mailto:cook@example.com",
		"data:text/html,hello",
		"Grandma's dal",
		"chicken",
		"https://",
		"https://cook@example.com/dal",
		"http://exa mple.com",
	} {
		if got, ok := ParseLink(in); ok {
			t.Errorf("ParseLink(%q) = %q, true; want it refused", in, got)
		}
	}
}

func TestLinkKey(t *testing.T) {
	for _, tt := range []struct {
		a, b string
		same bool
	}{
		{"https://www.bonappetit.com/recipe/lemon-chicken?utm_source=instagram", "https://www.bonappetit.com/recipe/lemon-chicken", true},
		{"https://cooking.nytimes.com/recipes/1?utm_medium=social&utm_campaign=x", "https://cooking.nytimes.com/recipes/1?utm_source=email", true},
		{"https://example.com/dal?UTM_Source=ig", "https://example.com/dal", true},
		{"https://smittenkitchen.com/gnocchi#jump-to-recipe", "https://smittenkitchen.com/gnocchi", true},
		{"https://example.com/dal?id=3&utm_source=ig&page=2#print", "https://example.com/dal?id=3&page=2", true},
		{"HTTPS://Example.com/dal", "https://example.com/dal", true},
		{"https://example.com/dal?", "https://example.com/dal", true},

		{"https://www.youtube.com/watch?v=abc", "https://www.youtube.com/watch?v=xyz", false},
		{"https://example.com/dal?id=3", "https://example.com/dal", false},
		{"https://example.com/Dal", "https://example.com/dal", false},
		{"https://example.com/dal", "https://example.com/dal/2", false},
		{"https://example.com/dal?source=ig", "https://example.com/dal", false},
		{"https://www.example.com/dal", "https://example.com/dal", false},
		{"http://example.com/dal", "https://example.com/dal", false},
	} {
		if got := LinkKey(tt.a) == LinkKey(tt.b); got != tt.same {
			t.Errorf("LinkKey(%q) == LinkKey(%q) is %v, want %v (keys %q and %q)", tt.a, tt.b, got, tt.same, LinkKey(tt.a), LinkKey(tt.b))
		}
	}
}
