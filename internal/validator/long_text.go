package validator

import (
	"strings"
	"unicode/utf8"

	"golang.org/x/text/language"
	"golang.org/x/text/message"
)

// CheckLongText records field's error for text typed in a textarea that is
// over maxChars. A line break counts as one character, though browsers send
// it as two.
func (v *Validator) CheckLongText(field, text string, maxChars int) {
	n := utf8.RuneCountInString(strings.ReplaceAll(text, "\r\n", "\n"))
	v.CheckField(n <= maxChars, field,
		message.NewPrinter(language.English).Sprintf("%d characters. Make it %d or fewer.", n, maxChars))
}
