package server

import "testing"

func TestAvatarLetter(t *testing.T) {
	for name, want := range map[string]string{
		"ada Lovelace": "A",
		"  émile":      "É",
		"李雷":           "李",
		"(Bob)":        "B",
		"":             "",
	} {
		if got := avatarLetter(name); got != want {
			t.Errorf("avatarLetter(%q) = %q, want %q", name, got, want)
		}
	}
}
