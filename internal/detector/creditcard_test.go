package detector

import (
	"reflect"
	"testing"
)

func TestDetectCreditCard(t *testing.T) {
	tests := []struct {
		name            string
		content         string
		expectedOffsets []string
		expectedTexts   []string
	}{
		{
			name:            "Valid Visa - no separators",
			content:         "Card: 4532015112830366 end",
			expectedOffsets: []string{"6-22"},
			expectedTexts:   []string{"4532015112830366"},
		},
		{
			name:            "Valid Visa - with dashes",
			content:         "Card: 4532-0151-1283-0366 end",
			expectedOffsets: []string{"6-25"},
			expectedTexts:   []string{"4532-0151-1283-0366"},
		},
		{
			name:            "Valid Visa - with spaces",
			content:         "Card: 4532 0151 1283 0366 end",
			expectedOffsets: []string{"6-25"},
			expectedTexts:   []string{"4532 0151 1283 0366"},
		},
		{
			name:            "Valid MasterCard - starts with 51",
			content:         "Card: 5425233430109903 end",
			expectedOffsets: []string{"6-22"},
			expectedTexts:   []string{"5425233430109903"},
		},
		{
			name:            "Valid MasterCard - starts with 2221",
			content:         "Card: 2221000010000015 end",
			expectedOffsets: []string{"6-22"},
			expectedTexts:   []string{"2221000010000015"},
		},
		{
			name:            "Valid American Express",
			content:         "Card: 374245455400126 end",
			expectedOffsets: []string{"6-21"},
			expectedTexts:   []string{"374245455400126"},
		},
		{
			name:            "Valid AmEx - with dashes",
			content:         "Card: 3742-454554-00126 end",
			expectedOffsets: []string{"6-23"},
			expectedTexts:   []string{"3742-454554-00126"},
		},
		{
			name:            "Valid Discover - starts with 6011",
			content:         "Card: 6011000991300009 end",
			expectedOffsets: []string{"6-22"},
			expectedTexts:   []string{"6011000991300009"},
		},
		{
			name:            "Valid Discover - starts with 65",
			content:         "Card: 6500000000000002 end",
			expectedOffsets: []string{"6-22"},
			expectedTexts:   []string{"6500000000000002"},
		},
		{
			name:            "Multiple valid cards",
			content:         "Visa: 4532015112830366 MC: 5425233430109903",
			expectedOffsets: []string{"6-22", "27-43"},
			expectedTexts:   []string{"4532015112830366", "5425233430109903"},
		},
		{
			name:            "Invalid - fails Luhn validation",
			content:         "Card: 4532015112830367 end",
			expectedOffsets: []string{},
			expectedTexts:   []string{},
		},
		{
			name:            "Invalid - wrong number of digits",
			content:         "Card: 453201511283036 end",
			expectedOffsets: []string{},
			expectedTexts:   []string{},
		},
		{
			name:            "Invalid - wrong starting digits",
			content:         "Card: 9532015112830366 end",
			expectedOffsets: []string{},
			expectedTexts:   []string{},
		},
		{
			name:            "No credit card found",
			content:         "This is just regular text with no credit cards.",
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
			name:            "Credit card at start",
			content:         "4532015112830366 is my card",
			expectedOffsets: []string{"0-16"},
			expectedTexts:   []string{"4532015112830366"},
		},
		{
			name:            "Credit card at end",
			content:         "My card is 4532015112830366",
			expectedOffsets: []string{"11-27"},
			expectedTexts:   []string{"4532015112830366"},
		},
		{
			name:            "Mixed separators - some valid some invalid",
			content:         "Valid: 4532-0151-1283-0366 Invalid: 4532.0151.1283.0367",
			expectedOffsets: []string{"7-26"},
			expectedTexts:   []string{"4532-0151-1283-0366"},
		},
		{
			name:            "Card in multiline content",
			content:         "Line 1\nCard: 4532015112830366\nLine 3",
			expectedOffsets: []string{"13-29"},
			expectedTexts:   []string{"4532015112830366"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			offsets, texts := DetectCreditCard(tt.content)

			// Handle empty case
			if len(tt.expectedOffsets) == 0 && len(offsets) == 0 {
				return
			}

			if !reflect.DeepEqual(offsets, tt.expectedOffsets) {
				t.Errorf("DetectCreditCard() offsets = %v, expected %v", offsets, tt.expectedOffsets)
			}

			if !reflect.DeepEqual(texts, tt.expectedTexts) {
				t.Errorf("DetectCreditCard() texts = %v, expected %v", texts, tt.expectedTexts)
			}
		})
	}
}

func TestDetectCreditCard_LuhnValidation(t *testing.T) {
	// Test that Luhn validation is actually being applied
	tests := []struct {
		name        string
		content     string
		shouldMatch bool
	}{
		{
			name:        "Valid Visa passes Luhn",
			content:     "4532015112830366",
			shouldMatch: true,
		},
		{
			name:        "Invalid Visa fails Luhn (last digit changed)",
			content:     "4532015112830367",
			shouldMatch: false,
		},
		{
			name:        "Valid MasterCard passes Luhn",
			content:     "5425233430109903",
			shouldMatch: true,
		},
		{
			name:        "Invalid MasterCard fails Luhn",
			content:     "5425233430109904",
			shouldMatch: false,
		},
		{
			name:        "Valid AmEx passes Luhn",
			content:     "374245455400126",
			shouldMatch: true,
		},
		{
			name:        "Invalid AmEx fails Luhn",
			content:     "374245455400127",
			shouldMatch: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			offsets, _ := DetectCreditCard(tt.content)
			matched := len(offsets) > 0

			if matched != tt.shouldMatch {
				t.Errorf("DetectCreditCard(%q) matched=%v, expected=%v", tt.content, matched, tt.shouldMatch)
			}
		})
	}
}

func TestDetectCreditCard_AllCardTypes(t *testing.T) {
	// Verify all major card types are detected
	cardTests := []struct {
		cardType string
		number   string
	}{
		{"Visa", "4532015112830366"},
		{"MasterCard (51-55)", "5425233430109903"},
		{"MasterCard (2221-2720)", "2221000010000015"},
		{"American Express (34)", "340000000000009"},
		{"American Express (37)", "374245455400126"},
		{"Discover (6011)", "6011000991300009"},
		{"Discover (65)", "6500000000000002"},
	}

	for _, tt := range cardTests {
		t.Run(tt.cardType, func(t *testing.T) {
			content := "Card: " + tt.number
			offsets, texts := DetectCreditCard(content)

			if len(offsets) == 0 {
				t.Errorf("Failed to detect %s: %s", tt.cardType, tt.number)
				return
			}

			if texts[0] != tt.number {
				t.Errorf("Detected wrong text for %s: got %q, expected %q", tt.cardType, texts[0], tt.number)
			}
		})
	}
}

func TestDetectCreditCard_NoDuplicates(t *testing.T) {
	// Some numbers might match multiple patterns, ensure no duplicates
	content := "Card: 4532015112830366"
	offsets, texts := DetectCreditCard(content)

	if len(offsets) != 1 || len(texts) != 1 {
		t.Errorf("Expected 1 match, got %d offsets and %d texts", len(offsets), len(texts))
	}
}

func BenchmarkDetectCreditCard(b *testing.B) {
	content := "Here are some cards: 4532015112830366 and 5425233430109903 in text."
	for i := 0; i < b.N; i++ {
		DetectCreditCard(content)
	}
}
