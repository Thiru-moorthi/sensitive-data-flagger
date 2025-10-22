package detector

import (
	"reflect"
	"testing"
)

func TestDetectSSN(t *testing.T) {
	tests := []struct {
		name            string
		content         string
		expectedOffsets []string
		expectedTexts   []string
	}{
		{
			name:            "Single SSN with dashes",
			content:         "My SSN is 123-45-6789 for reference.",
			expectedOffsets: []string{"10-21"},
			expectedTexts:   []string{"123-45-6789"},
		},
		{
			name:            "Single SSN without dashes",
			content:         "My SSN is 123456789 for reference.",
			expectedOffsets: []string{"10-19"},
			expectedTexts:   []string{"123456789"},
		},
		{
			name:            "Multiple SSNs with dashes",
			content:         "SSN1: 123-45-6789 and SSN2: 987-65-4321 here.",
			expectedOffsets: []string{"6-17", "28-39"},
			expectedTexts:   []string{"123-45-6789", "987-65-4321"},
		},
		{
			name:            "Multiple SSNs without dashes",
			content:         "SSN1: 123456789 and SSN2: 987654321 here.",
			expectedOffsets: []string{"6-15", "26-35"},
			expectedTexts:   []string{"123456789", "987654321"},
		},
		{
			name:            "Mixed format SSNs",
			content:         "First: 123-45-6789 Second: 987654321 done.",
			expectedOffsets: []string{"7-18", "27-36"},
			expectedTexts:   []string{"123-45-6789", "987654321"},
		},
		{
			name:            "No SSN found",
			content:         "This is just regular text with no sensitive data.",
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
			name:            "SSN at start of content",
			content:         "123-45-6789 is my SSN.",
			expectedOffsets: []string{"0-11"},
			expectedTexts:   []string{"123-45-6789"},
		},
		{
			name:            "SSN at end of content",
			content:         "My SSN is 123-45-6789",
			expectedOffsets: []string{"10-21"},
			expectedTexts:   []string{"123-45-6789"},
		},
		{
			name:            "Partial SSN should not match - too few digits",
			content:         "This is not an SSN: 12-34-567",
			expectedOffsets: []string{},
			expectedTexts:   []string{},
		},
		{
			name:            "SSN-like but too many digits - should not match",
			content:         "This is not an SSN: 1234567890",
			expectedOffsets: []string{},
			expectedTexts:   []string{},
		},
		{
			name:            "SSN with wrong dash pattern - should not match",
			content:         "This is not an SSN: 1234-56789",
			expectedOffsets: []string{},
			expectedTexts:   []string{},
		},
		{
			name:            "Multiple SSNs on same line",
			content:         "SSNs: 111-11-1111, 222-22-2222, 333-33-3333",
			expectedOffsets: []string{"6-17", "19-30", "32-43"},
			expectedTexts:   []string{"111-11-1111", "222-22-2222", "333-33-3333"},
		},
		{
			name:            "SSN in multiline content",
			content:         "Line 1\nSSN: 123-45-6789\nLine 3",
			expectedOffsets: []string{"12-23"},
			expectedTexts:   []string{"123-45-6789"},
		},
		{
			name:            "SSN with surrounding punctuation",
			content:         "SSN(123-45-6789)and another[987654321]end",
			expectedOffsets: []string{"4-15", "28-37"},
			expectedTexts:   []string{"123-45-6789", "987654321"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			offsets, texts := DetectSSN(tt.content)

			// Handle empty case
			if len(tt.expectedOffsets) == 0 && len(offsets) == 0 {
				return
			}

			if !reflect.DeepEqual(offsets, tt.expectedOffsets) {
				t.Errorf("DetectSSN() offsets = %v, expected %v", offsets, tt.expectedOffsets)
			}

			if !reflect.DeepEqual(texts, tt.expectedTexts) {
				t.Errorf("DetectSSN() texts = %v, expected %v", texts, tt.expectedTexts)
			}
		})
	}
}

func TestDetectSSN_OffsetAccuracy(t *testing.T) {
	content := "Start 123-45-6789 middle 987654321 end"
	offsets, texts := DetectSSN(content)

	if len(offsets) != 2 || len(texts) != 2 {
		t.Fatalf("Expected 2 matches, got offsets=%d, texts=%d", len(offsets), len(texts))
	}

	// Verify first SSN
	if texts[0] != "123-45-6789" {
		t.Errorf("First SSN text = %q, expected %q", texts[0], "123-45-6789")
	}
	if offsets[0] != "6-17" {
		t.Errorf("First SSN offset = %q, expected %q", offsets[0], "6-17")
	}

	// Verify second SSN
	if texts[1] != "987654321" {
		t.Errorf("Second SSN text = %q, expected %q", texts[1], "987654321")
	}
	if offsets[1] != "25-34" {
		t.Errorf("Second SSN offset = %q, expected %q", offsets[1], "25-34")
	}
}

func BenchmarkDetectSSN(b *testing.B) {
	content := "Here are some SSNs: 123-45-6789 and 987654321 in text."
	for i := 0; i < b.N; i++ {
		DetectSSN(content)
	}
}
