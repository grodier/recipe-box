package recipe

import (
	"regexp"
	"strings"
)

// Section is a heading and the lines under it. Heading is "" for lines above
// the first heading, and Lines may be empty.
type Section struct {
	Heading string
	Lines   []string
}

var (
	// Why: only group 1 is removed; the rest of the match checks what follows it.
	bullet     = regexp.MustCompile(`^([▢☐□•◦▪●][\x{FE0E}\x{FE0F}]?|\[[ xX]\]|[-–—*+](?:[\s\p{Zs}]|$))`)
	stepNumber = regexp.MustCompile(`^(\d{1,2}[.)]+|(?i:step)[\s\p{Zs}]+\d+[\s\p{Zs}]?[.,:;)–—-]+|(?:(?i:step)[\s\p{Zs}]+)?\d+$)(?:[^\d.)]|$)`)

	startsWithAmount = regexp.MustCompile(`^\.?\pN`)
)

// TidyIngredients keeps a leading number, because it may be an amount.
func TidyIngredients(text string) []string { return tidyLines(text, bullet) }

func TidySteps(text string) []string { return tidyLines(text, bullet, stepNumber) }

func tidyLines(text string, marks ...*regexp.Regexp) []string {
	var lines []string
	for line := range strings.SplitSeq(text, "\n") {
		if line = removeMarks(strings.TrimSpace(line), marks); line != "" {
			lines = append(lines, line)
		}
	}
	return lines
}

// Why: removing one mark from "▢ - salt" leaves "- salt", which the next save would change again.
func removeMarks(line string, marks []*regexp.Regexp) string {
	for _, mark := range marks {
		if m := mark.FindStringSubmatchIndex(line); m != nil {
			return removeMarks(strings.TrimSpace(line[m[3]:]), marks)
		}
	}
	return line
}

// IngredientSections never treats a line that starts with an amount as a
// heading, so "1 cup flour:" stays an ingredient.
func (r Recipe) IngredientSections() []Section {
	return sections(r.Ingredients, func(line string) bool { return !startsWithAmount.MatchString(line) })
}

func (r Recipe) StepSections() []Section {
	return sections(r.Steps, func(string) bool { return true })
}

func sections(lines []string, canBeHeading func(string) bool) []Section {
	var found []Section
	for _, line := range lines {
		heading, endsInColon := strings.CutSuffix(line, ":")
		if endsInColon && heading != "" && canBeHeading(line) {
			found = append(found, Section{Heading: heading})
			continue
		}
		if len(found) == 0 {
			found = append(found, Section{})
		}
		last := &found[len(found)-1]
		last.Lines = append(last.Lines, line)
	}
	return found
}
