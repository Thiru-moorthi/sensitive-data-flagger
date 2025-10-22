package detector

import (
	"strconv"
	"strings"
)

// ValidateLuhn validates a number string using the Luhn algorithm
// The Luhn algorithm is used to validate credit card numbers
// Returns true if the number passes Luhn validation, false otherwise
func ValidateLuhn(number string) bool {
	// Remove any spaces or dashes
	number = strings.ReplaceAll(number, " ", "")
	number = strings.ReplaceAll(number, "-", "")

	// Must be all digits
	if len(number) == 0 {
		return false
	}

	// Convert to slice of integers
	var digits []int
	for _, char := range number {
		digit, err := strconv.Atoi(string(char))
		if err != nil {
			return false
		}
		digits = append(digits, digit)
	}

	// Apply Luhn algorithm
	sum := 0
	isSecond := false

	// Iterate from right to left
	for i := len(digits) - 1; i >= 0; i-- {
		digit := digits[i]

		if isSecond {
			digit *= 2
			// If doubling results in a two-digit number, add the digits
			if digit > 9 {
				digit = digit - 9
			}
		}

		sum += digit
		isSecond = !isSecond
	}

	// Valid if sum is divisible by 10
	return sum%10 == 0
}
