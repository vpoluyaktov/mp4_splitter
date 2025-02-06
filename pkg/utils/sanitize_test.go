package utils

import (
	"testing"
)

func TestSanitizeFileName(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "normal string",
			input:    "normal string",
			expected: "normal string",
		},
		{
			name:     "string with invalid chars",
			input:    "file:with*invalid?chars",
			expected: "filewithinvalidchars",
		},
		{
			name:     "string with multiple spaces",
			input:    "multiple   spaces",
			expected: "multiple spaces",
		},
		{
			name:     "string with leading/trailing spaces",
			input:    "  spaces  ",
			expected: "spaces",
		},
		{
			name:     "empty string",
			input:    "",
			expected: "unnamed",
		},
		{
			name:     "string with only dots",
			input:    "...",
			expected: "unnamed",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			result := SanitizeFileName(tc.input)
			if result != tc.expected {
				t.Errorf("expected %q, got %q", tc.expected, result)
			}
		})
	}
}
