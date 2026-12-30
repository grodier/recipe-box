package recipe

import (
	"regexp"
	"strings"
)

// Section is a run of ingredients or steps. Heading is "" for lines above the
// first heading, and Lines is empty when nothing follows the heading.
type Section struct {
	Heading string
	Lines   []string
}

// Why: group 1 is what's removed; anything matched after it stays.
var (
	bullet     = regexp.MustCompile(`^([▢☐□•◦▪●]\x{FE0F}?|\[[ xX]\]|[-–—*+](?:[\s\p{Zs}]|$))`)
	stepNumber = regexp.MustCompile(`^(\d{1,2}[.)]+|(?i:step) \d+ ?[.,:;)–—-]|(?:(?i:step) )?\d+$)(?:[^\d.)]|$)`)

	startsWithAmount = regexp.MustCompile(`^\pN`)
)

// TidyIngredients splits pasted text into ingredients, without bullets or
// blank lines. A leading number stays, because it may be an amount.
func TidyIngredients(text string) []string { return tidyLines(text, bullet) }

// TidySteps splits pasted text into steps, without step numbers, bullets or
// blank lines.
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

// Why: until none is left, or saving "▢ - salt" again would change it again.
func removeMarks(line string, marks []*regexp.Regexp) string {
	for _, mark := range marks {
		if m := mark.FindStringSubmatchIndex(line); m != nil {
			return removeMarks(strings.TrimSpace(line[m[3]:]), marks)
		}
	}
	return line
}

// IngredientSections splits the ingredients at their headings. One that starts
// with an amount is never a heading.
func (r Recipe) IngredientSections() []Section {
	return sections(r.Ingredients, func(line string) bool { return !startsWithAmount.MatchString(line) })
}

// StepSections splits the steps at their headings.
func (r Recipe) StepSections() []Section {
	return sections(r.Steps, func(string) bool { return true })
}

func sections(lines []string, canBeHeading func(string) bool) []Section {
	var found []Section
	for _, line := range lines {
		heading, endsInColon := strings.CutSuffix(line, ":")
		if endsInColon && heading != "" && canBeHeading(line) {
			found = append(found, Section{Heading: strings.TrimSpace(heading)})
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
