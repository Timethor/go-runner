package uuid

import (
	"testing"
)

func TestFallbackUUID(t *testing.T) {
	t.Parallel()

	// Test the fallback UUID generation
	uuid := fallbackTimeBasedUUID()
	if len(uuid) == 0 {
		t.Error("fallbackTimeBasedUUID returned an empty string")
	}

	// Check if the UUID is a valid format (length and characters)
	if len(uuid) != 36 {
		t.Errorf("fallbackTimeBasedUUID returned an invalid UUID length: %d", len(uuid))
	}

	// Check if it contains only valid UUID characters
	for _, char := range uuid {
		if !isValidUUIDChar(char) {
			t.Errorf("fallbackTimeBasedUUID returned an invalid character: %c", char)
		}
	}
}

func isValidUUIDChar(char rune) bool {
	validChars := "0123456789abcdefABCDEF-"
	for _, validChar := range validChars {
		if char == validChar {
			return true
		}
	}
	return false
}
