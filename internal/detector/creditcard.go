package detector

import (
	"fmt"
	"regexp"
	"strings"
)

// Credit card patterns
// Matches numbers with optional separators (dashes or spaces)
var (
	// Visa: starts with 4, 16 digits
	visaPattern = regexp.MustCompile(`\b4\d{3}[\s\-]?\d{4}[\s\-]?\d{4}[\s\-]?\d{4}\b`)

	// MasterCard: starts with 51-55 or 2221-2720, 16 digits
	mastercardPattern = regexp.MustCompile(`\b(?:5[1-5]\d{2}|2(?:22[1-9]|2[3-9]\d|[3-6]\d{2}|7[01]\d|720))[\s\-]?\d{4}[\s\-]?\d{4}[\s\-]?\d{4}\b`)

	// American Express: starts with 34 or 37, 15 digits
	amexPattern = regexp.MustCompile(`\b3[47]\d{2}[\s\-]?\d{6}[\s\-]?\d{5}\b`)

	// Discover: starts with 6011, 644-649, or 65, 16 digits
	discoverPattern = regexp.MustCompile(`\b(?:6011|64[4-9]\d|65\d{2})[\s\-]?\d{4}[\s\-]?\d{4}[\s\-]?\d{4}\b`)
)

// DetectCreditCard finds all credit card numbers in the given content
// Supports Visa, MasterCard, American Express, and Discover
// Validates using Luhn algorithm to reduce false positives
// Returns slices of offsets (in "start-end" format) and the matched text
func DetectCreditCard(content string) ([]string, []string) {
	var matches []Match

	// Collect all potential credit card matches from all patterns
	patterns := []*regexp.Regexp{
		visaPattern,
		mastercardPattern,
		amexPattern,
		discoverPattern,
	}

	for _, pattern := range patterns {
		patternMatches := pattern.FindAllStringIndex(content, -1)
		for _, match := range patternMatches {
			matchText := content[match[0]:match[1]]

			// Validate using Luhn algorithm
			if ValidateLuhn(matchText) {
				matches = append(matches, Match{
					Start: match[0],
					End:   match[1],
					Text:  matchText,
				})
			}
		}
	}

	// Remove duplicates (same position might match multiple patterns)
	matches = removeDuplicateMatches(matches)

	// Convert to offset and text arrays
	var offsets []string
	var texts []string

	for _, match := range matches {
		offsets = append(offsets, fmt.Sprintf("%d-%d", match.Start, match.End))
		texts = append(texts, match.Text)
	}

	return offsets, texts
}

// removeDuplicateMatches removes duplicate matches based on position
func removeDuplicateMatches(matches []Match) []Match {
	if len(matches) == 0 {
		return matches
	}

	seen := make(map[string]bool)
	var unique []Match

	for _, match := range matches {
		key := fmt.Sprintf("%d-%d", match.Start, match.End)
		if !seen[key] {
			seen[key] = true
			unique = append(unique, match)
		}
	}

	return unique
}

// NormalizeCreditCard removes spaces and dashes from a credit card number
func NormalizeCreditCard(card string) string {
	card = strings.ReplaceAll(card, " ", "")
	card = strings.ReplaceAll(card, "-", "")
	return card
}
