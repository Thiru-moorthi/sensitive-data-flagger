package detector

import (
	"reflect"
	"testing"
)

func TestDetectEmail(t *testing.T) {
	tests := []struct {
		name            string
		content         string
		expectedOffsets []string
		expectedTexts   []string
	}{
		{
			name:            "Single email",
			content:         "Contact me at user@example.com for details.",
			expectedOffsets: []string{"14-30"},
			expectedTexts:   []string{"user@example.com"},
		},
		{
			name:            "Multiple emails",
			content:         "Send to alice@test.com and bob@demo.org please.",
			expectedOffsets: []string{"8-22", "27-39"},
			expectedTexts:   []string{"alice@test.com", "bob@demo.org"},
		},
		{
			name:            "Email with plus sign",
			content:         "Email: user+tag@example.com",
			expectedOffsets: []string{"7-27"},
			expectedTexts:   []string{"user+tag@example.com"},
		},
		{
			name:            "Email with dots in username",
			content:         "Email: first.last@company.com",
			expectedOffsets: []string{"7-29"},
			expectedTexts:   []string{"first.last@company.com"},
		},
		{
			name:            "Email with numbers",
			content:         "Email: user123@test456.com",
			expectedOffsets: []string{"7-26"},
			expectedTexts:   []string{"user123@test456.com"},
		},
		{
			name:            "Email with hyphen in domain",
			content:         "Email: admin@my-company.com",
			expectedOffsets: []string{"7-27"},
			expectedTexts:   []string{"admin@my-company.com"},
		},
		{
			name:            "Email with subdomain",
			content:         "Email: user@mail.example.com",
			expectedOffsets: []string{"7-28"},
			expectedTexts:   []string{"user@mail.example.com"},
		},
		{
			name:            "Email with long TLD",
			content:         "Email: user@example.technology",
			expectedOffsets: []string{"7-30"},
			expectedTexts:   []string{"user@example.technology"},
		},
		{
			name:            "Email at start of content",
			content:         "user@example.com is my email",
			expectedOffsets: []string{"0-16"},
			expectedTexts:   []string{"user@example.com"},
		},
		{
			name:            "Email at end of content",
			content:         "My email is user@example.com",
			expectedOffsets: []string{"12-28"},
			expectedTexts:   []string{"user@example.com"},
		},
		{
			name:            "No email found",
			content:         "This text has no email addresses.",
			expectedOffsets: []string{},
			expectedTexts:   []string{},
		},
		{
			name:            "Empty content",
			content:         "",
			expectedOffsets: []string{},
			expectedTexts:   []string{},
		},
		{
			name:            "Invalid - missing @ symbol",
			content:         "Email: userexample.com",
			expectedOffsets: []string{},
			expectedTexts:   []string{},
		},
		{
			name:            "Invalid - missing domain",
			content:         "Email: user@",
			expectedOffsets: []string{},
			expectedTexts:   []string{},
		},
		{
			name:            "Invalid - missing username",
			content:         "Email: @example.com",
			expectedOffsets: []string{},
			expectedTexts:   []string{},
		},
		{
			name:            "Invalid - missing TLD",
			content:         "Email: user@example",
			expectedOffsets: []string{},
			expectedTexts:   []string{},
		},
		{
			name:            "Email with underscore",
			content:         "Email: first_last@example.com",
			expectedOffsets: []string{"7-29"},
			expectedTexts:   []string{"first_last@example.com"},
		},
		{
			name:            "Email with percent sign",
			content:         "Email: user%test@example.com",
			expectedOffsets: []string{"7-28"},
			expectedTexts:   []string{"user%test@example.com"},
		},
		{
			name:            "Email in parentheses",
			content:         "Contact (user@example.com) for info",
			expectedOffsets: []string{"9-25"},
			expectedTexts:   []string{"user@example.com"},
		},
		{
			name:            "Email in brackets",
			content:         "Email: <user@example.com>",
			expectedOffsets: []string{"8-24"},
			expectedTexts:   []string{"user@example.com"},
		},
		{
			name:            "Multiple emails on same line",
			content:         "Emails: a@b.com, c@d.org, e@f.net",
			expectedOffsets: []string{"8-15", "17-24", "26-33"},
			expectedTexts:   []string{"a@b.com", "c@d.org", "e@f.net"},
		},
		{
			name:            "Email in multiline content",
			content:         "Line 1\nEmail: user@example.com\nLine 3",
			expectedOffsets: []string{"14-30"},
			expectedTexts:   []string{"user@example.com"},
		},
		{
			name:            "Email with two-letter TLD",
			content:         "Email: user@example.co",
			expectedOffsets: []string{"7-22"},
			expectedTexts:   []string{"user@example.co"},
		},
		{
			name:            "Complex email addresses",
			content:         "Send to test.email+filter@sub.domain.example.com end",
			expectedOffsets: []string{"8-48"},
			expectedTexts:   []string{"test.email+filter@sub.domain.example.com"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			offsets, texts := DetectEmail(tt.content)

			// Handle empty case
			if len(tt.expectedOffsets) == 0 && len(offsets) == 0 {
				return
			}

			if !reflect.DeepEqual(offsets, tt.expectedOffsets) {
				t.Errorf("DetectEmail() offsets = %v, expected %v", offsets, tt.expectedOffsets)
			}

			if !reflect.DeepEqual(texts, tt.expectedTexts) {
				t.Errorf("DetectEmail() texts = %v, expected %v", texts, tt.expectedTexts)
			}
		})
	}
}

func TestDetectEmail_OffsetAccuracy(t *testing.T) {
	content := "Start user@example.com middle admin@test.org end"
	offsets, texts := DetectEmail(content)

	if len(offsets) != 2 || len(texts) != 2 {
		t.Fatalf("Expected 2 matches, got offsets=%d, texts=%d", len(offsets), len(texts))
	}

	// Verify first email
	if texts[0] != "user@example.com" {
		t.Errorf("First email text = %q, expected %q", texts[0], "user@example.com")
	}
	if offsets[0] != "6-22" {
		t.Errorf("First email offset = %q, expected %q", offsets[0], "6-22")
	}

	// Verify second email
	if texts[1] != "admin@test.org" {
		t.Errorf("Second email text = %q, expected %q", texts[1], "admin@test.org")
	}
	if offsets[1] != "30-44" {
		t.Errorf("Second email offset = %q, expected %q", offsets[1], "30-44")
	}
}

func TestDetectEmail_EdgeCases(t *testing.T) {
	tests := []struct {
		name        string
		content     string
		shouldMatch bool
	}{
		{
			name:        "Email with single-letter username",
			content:     "a@example.com",
			shouldMatch: true,
		},
		{
			name:        "Email with single-letter domain",
			content:     "user@a.com",
			shouldMatch: true,
		},
		{
			name:        "Email with all allowed special chars",
			content:     "user.name+tag@sub-domain.example.com",
			shouldMatch: true,
		},
		{
			name:        "Just @ symbol",
			content:     "@",
			shouldMatch: false,
		},
		{
			name:        "Multiple @ symbols",
			content:     "user@@example.com",
			shouldMatch: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			offsets, _ := DetectEmail(tt.content)
			matched := len(offsets) > 0

			if matched != tt.shouldMatch {
				t.Errorf("DetectEmail(%q) matched=%v, expected=%v", tt.content, matched, tt.shouldMatch)
			}
		})
	}
}

func BenchmarkDetectEmail(b *testing.B) {
	content := "Contact alice@example.com and bob@test.org for more information."
	for i := 0; i < b.N; i++ {
		DetectEmail(content)
	}
}
