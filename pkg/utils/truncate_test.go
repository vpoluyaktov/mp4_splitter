package utils

import (
	"testing"
)

func TestSmartTruncate(t *testing.T) {
	tests := []struct {
		expected string
		name     string
		input    string
		maxLen   int
	}{
		{
			name:     "short string",
			input:    "short",
			maxLen:   10,
			expected: "short",
		},
		{
			name:     "truncate at space",
			input:    "The quick brown fox",
			maxLen:   13,
			expected: "The quick...",
		},
		{
			name:     "truncate at word boundary",
			input:    "ThisIsALongWord",
			maxLen:   9,
			expected: "ThisIs...",
		},
		{
			name:     "very short truncate",
			input:    "NoSpacesOrBoundaries",
			maxLen:   3,
			expected: "NoS",
		},
		{
			name:     "exact length",
			input:    "Exact",
			maxLen:   5,
			expected: "Exact",
		},
		{
			name:     "unicode characters",
			input:    "Hello 世界",
			maxLen:   8,
			expected: "Hello...",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := SmartTruncate(tt.input, tt.maxLen)
			if got != tt.expected {
				t.Errorf("SmartTruncate() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestSanitizeAndTruncate(t *testing.T) {
	tests := []struct {
		expected string
		name     string
		input    string
		maxLen   int
	}{
		{
			name:     "short string",
			input:    "short",
			maxLen:   10,
			expected: "short",
		},
		{
			name:     "truncate at space",
			input:    "this is too long",
			maxLen:   11,
			expected: "this is...",
		},
		{
			name:     "string with invalid chars",
			input:    "file:with*invalid?chars",
			maxLen:   13,
			expected: "filewithin...",
		},
		{
			name:     "empty string",
			input:    "",
			maxLen:   5,
			expected: "unnamed",
		},
		{
			name:     "very short max length",
			input:    "some text",
			maxLen:   2,
			expected: "so",
		},
		{
			name:     "string with dots",
			input:    "...",
			maxLen:   10,
			expected: "unnamed",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := SanitizeAndTruncate(tt.input, tt.maxLen)
			if got != tt.expected {
				t.Errorf("SanitizeAndTruncate() = %v, want %v", got, tt.expected)
			}
		})
	}
}
