package recipe

import (
	"regexp"
	"strings"
)

type Section struct {
	Heading string
	Lines   []string
}

var (
	bullet         = regexp.MustCompile(`^([▢☐□•◦▪●]\p{Mn}?|\[[ xX]\]|[-–—*+](?: |$))`)
	stepNumber     = regexp.MustCompile(`^(\d{1,2}[.)]+)(?:[^\d.)]|$)`)
	stepLabel      = regexp.MustCompile(`(?i)^(step \d+ ?[.,:;)–—-]+)(?:[^\d.)]|$)`)
	loneStepNumber = regexp.MustCompile(`(?i)^((?:step )?\d+)$`)

	startsWithAmount = regexp.MustCompile(`^\.?\pN`)
)

func TidyIngredients(text string) []string { return tidyLines(text, bullet) }

func TidySteps(text string) []string {
	return tidyLines(text, bullet, stepNumber, stepLabel, loneStepNumber)
}

func tidyLines(text string, marks ...*regexp.Regexp) []string {
	var lines []string
	for line := range strings.SplitSeq(text, "\n") {
		singleSpaced := strings.Join(strings.Fields(line), " ")
		if line = removeMarks(singleSpaced, marks); line != "" {
			lines = append(lines, line)
		}
	}
	return lines
}

func removeMarks(line string, marks []*regexp.Regexp) string {
	for _, mark := range marks {
		if m := mark.FindStringSubmatch(line); m != nil {
			return removeMarks(strings.TrimSpace(strings.TrimPrefix(line, m[1])), marks)
		}
	}
	return line
}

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
