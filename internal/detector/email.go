package detector

import (
	"fmt"
	"regexp"
)

// Email pattern
// Matches standard email format: user@domain.com
// This is a practical pattern that covers most common email formats
var emailPattern = regexp.MustCompile(`\b[A-Za-z0-9._%+\-]+@[A-Za-z0-9.\-]+\.[A-Za-z]{2,}\b`)

// DetectEmail finds all email addresses in the given content
// Returns slices of offsets (in "start-end" format) and the matched text
func DetectEmail(content string) ([]string, []string) {
	var matches []Match

	// Find all email matches
	emailMatches := emailPattern.FindAllStringIndex(content, -1)
	for _, match := range emailMatches {
		matches = append(matches, Match{
			Start: match[0],
			End:   match[1],
			Text:  content[match[0]:match[1]],
		})
	}

	// Convert to offset and text arrays
	var offsets []string
	var texts []string

	for _, match := range matches {
		offsets = append(offsets, fmt.Sprintf("%d-%d", match.Start, match.End))
		texts = append(texts, match.Text)
	}

	return offsets, texts
}
