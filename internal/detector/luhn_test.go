package detector

import "testing"

func TestValidateLuhn(t *testing.T) {
	tests := []struct {
		name     string
		number   string
		expected bool
	}{
		// Valid credit card numbers
		{
			name:     "Valid Visa",
			number:   "4532015112830366",
			expected: true,
		},
		{
			name:     "Valid Visa with dashes",
			number:   "4532-0151-1283-0366",
			expected: true,
		},
		{
			name:     "Valid Visa with spaces",
			number:   "4532 0151 1283 0366",
			expected: true,
		},
		{
			name:     "Valid MasterCard",
			number:   "5425233430109903",
			expected: true,
		},
		{
			name:     "Valid AmEx",
			number:   "374245455400126",
			expected: true,
		},
		{
			name:     "Valid Discover",
			number:   "6011000991300009",
			expected: true,
		},
		// Invalid numbers
		{
			name:     "Invalid number - fails Luhn",
			number:   "4532015112830367",
			expected: false,
		},
		{
			name:     "Invalid number - all same digits",
			number:   "1111111111111111",
			expected: false,
		},
		{
			name:     "Invalid number - sequential",
			number:   "1234567812345678",
			expected: false,
		},
		{
			name:     "Empty string",
			number:   "",
			expected: false,
		},
		{
			name:     "Contains letters",
			number:   "4532ABC123456789",
			expected: false,
		},
		{
			name:     "Too short",
			number:   "123",
			expected: false,
		},
		{
			name:     "Only spaces",
			number:   "    ",
			expected: false,
		},
		{
			name:     "Only dashes",
			number:   "----",
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ValidateLuhn(tt.number)
			if result != tt.expected {
				t.Errorf("ValidateLuhn(%q) = %v, expected %v", tt.number, result, tt.expected)
			}
		})
	}
}

func TestValidateLuhn_EdgeCases(t *testing.T) {
	// Test case: number that becomes empty after removing spaces/dashes
	result := ValidateLuhn("- - - -")
	if result != false {
		t.Errorf("ValidateLuhn with only separators should return false, got %v", result)
	}

	// Test case: mixed valid Luhn but with extra characters
	result = ValidateLuhn("4532#0151#1283#0366")
	if result != false {
		t.Errorf("ValidateLuhn with invalid characters should return false, got %v", result)
	}
}

func BenchmarkValidateLuhn(b *testing.B) {
	number := "4532015112830366"
	for i := 0; i < b.N; i++ {
		ValidateLuhn(number)
	}
}
