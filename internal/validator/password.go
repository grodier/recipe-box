package validator

import (
	_ "embed"
	"slices"
	"strings"
	"sync"

	"golang.org/x/text/unicode/norm"
)

// CheckNewPassword records field's error for a new password: 8 to 256
// characters, not a common password, and not the account's email. Password
// reset and change will use it too, so the rules stay the same everywhere.
func (v *Validator) CheckNewPassword(field, password, email string) {
	v.CheckField(NotBlank(password), field, "Password is required")
	v.CheckField(MinChars(password, 8), field, "Password must be at least 8 characters long")
	v.CheckField(MaxChars(password, 256), field, "Password must not be more than 256 characters long")
	v.CheckField(!strings.EqualFold(password, email), field, "Your password can't be your email address.")
	v.CheckField(!isCommonPassword(password), field, "This password is too common. Try a longer one, or a few unrelated words.")
}

//go:embed common_passwords.txt
var commonPasswordsFile string

var commonPasswords = sync.OnceValue(func() []string {
	return strings.Split(strings.TrimSuffix(commonPasswordsFile, "\n"), "\n")
})

func isCommonPassword(pw string) bool {
	_, found := slices.BinarySearch(commonPasswords(), strings.ToLower(norm.NFKC.String(pw)))
	return found
}
