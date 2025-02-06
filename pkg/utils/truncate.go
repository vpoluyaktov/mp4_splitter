package utils

import (
	"strings"
	"unicode"
)

// SmartTruncate truncates a string to the specified maximum length while trying to
// preserve word boundaries. It will:
// 1. Try to truncate at the last space before maxLen
// 2. If no space is found, truncate at a word boundary if possible
// 3. If no word boundary is found, truncate at maxLen
// 4. Add ellipsis (...) if the string was truncated.
func SmartTruncate(s string, maxLen int) string {
	// If the string is already shorter than maxLen, return it as is
	if len(s) <= maxLen {
		return s
	}

	// Remove any existing ellipsis to prevent double ellipsis
	s = strings.TrimSuffix(s, "...")

	// Reserve space for ellipsis
	ellipsisLen := 3
	if maxLen <= ellipsisLen {
		return s[:maxLen]
	}
	maxLen -= ellipsisLen

	// First try to truncate at the last space before maxLen
	lastSpaceIdx := strings.LastIndex(s[:maxLen+1], " ")
	if lastSpaceIdx > maxLen/2 {
		return s[:lastSpaceIdx] + "..."
	}

	// If no suitable space found, try to find a word boundary
	runes := []rune(s)
	if maxLen > len(runes) {
		maxLen = len(runes)
	}

	for i := maxLen - 1; i >= maxLen/2; i-- {
		if i < len(runes)-1 && isWordBoundary(runes[i], runes[i+1]) {
			return string(runes[:i+1]) + "..."
		}
	}

	// If no word boundary found in the latter half, just truncate at maxLen
	return string(runes[:maxLen]) + "..."
}

// isWordBoundary returns true if the characters form a word boundary.
// A word boundary occurs between a word character and a non-word character.
func isWordBoundary(curr, next rune) bool {
	return unicode.IsLetter(curr) && !unicode.IsLetter(next) ||
		!unicode.IsLetter(curr) && unicode.IsLetter(next)
}

// SanitizeAndTruncate combines sanitization and smart truncation of a string.
// It first sanitizes the input string to be safe for filenames, then truncates it
// if necessary using smart truncation that preserves word boundaries when possible.
func SanitizeAndTruncate(s string, maxLen int) string {
	// Handle empty string case first
	if s == "" {
		return "unnamed"
	}

	// Sanitize the filename first
	sanitized := SanitizeFileName(s)

	// If sanitization resulted in an empty string or just dots, return unnamed
	if sanitized == "" || sanitized == "unnamed" {
		return "unnamed"
	}

	// Now truncate if necessary
	if len(sanitized) <= maxLen {
		return sanitized
	}

	// For very short lengths, just return truncated string without ellipsis
	if maxLen <= 3 {
		return sanitized[:maxLen]
	}

	// Otherwise use smart truncation
	return SmartTruncate(sanitized, maxLen)
}
