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
