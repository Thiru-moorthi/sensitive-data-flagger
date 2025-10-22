package detector

import (
	"fmt"
	"regexp"
)

// SSN patterns
var (
	// Pattern for SSN with dashes: XXX-XX-XXXX
	ssnWithDashesPattern = regexp.MustCompile(`\b\d{3}-\d{2}-\d{4}\b`)

	// Pattern for SSN without dashes: XXXXXXXXX (9 consecutive digits)
	// Using word boundaries to avoid matching longer numbers
	ssnWithoutDashesPattern = regexp.MustCompile(`\b\d{9}\b`)
)

// Match represents a detected sensitive data match with location and value
type Match struct {
	Start int
	End   int
	Text  string
}

// DetectSSN finds all Social Security Numbers in the given content
// Supports formats: XXX-XX-XXXX and XXXXXXXXX
// Returns slices of offsets (in "start-end" format) and the matched text
func DetectSSN(content string) ([]string, []string) {
	var matches []Match

	// Find SSNs with dashes
	dashMatches := ssnWithDashesPattern.FindAllStringIndex(content, -1)
	for _, match := range dashMatches {
		matches = append(matches, Match{
			Start: match[0],
			End:   match[1],
			Text:  content[match[0]:match[1]],
		})
	}

	// Find SSNs without dashes
	noDashMatches := ssnWithoutDashesPattern.FindAllStringIndex(content, -1)
	for _, match := range noDashMatches {
		matches = append(matches, Match{
			Start: match[0],
			End:   match[1],
			Text:  content[match[0]:match[1]],
		})
	}

	// Sort matches by position to maintain order
	// (Already in order since we scan left to right)

	// Convert to offset and text arrays
	var offsets []string
	var texts []string

	for _, match := range matches {
		offsets = append(offsets, fmt.Sprintf("%d-%d", match.Start, match.End))
		texts = append(texts, match.Text)
	}

	return offsets, texts
}
