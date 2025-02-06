// Package utils provides utility functions for file name sanitization and string manipulation.
package utils

import (
	"regexp"
	"strings"
)

var (
	// invalidCharsRegex matches characters that are typically problematic in filenames
	// across different operating systems.
	invalidCharsRegex = regexp.MustCompile(`[<>:"/\\|?*\x00-\x1F]`)

	// multipleSpacesRegex matches multiple spaces or other whitespace characters.
	multipleSpacesRegex = regexp.MustCompile(`\s+`)
)

// SanitizeFileName removes or replaces characters that could cause problems in filenames
// across different operating systems. It:
// 1. Removes invalid characters
// 2. Replaces multiple spaces with a single space
// 3. Trims spaces from start and end
// 4. Ensures the filename isn't empty or just dots
// 5. Replaces remaining problematic characters with underscores.
func SanitizeFileName(name string) string {
	// Remove invalid characters
	name = invalidCharsRegex.ReplaceAllString(name, "")

	// Replace multiple spaces with a single space
	name = multipleSpacesRegex.ReplaceAllString(name, " ")

	// Trim spaces from start and end
	name = strings.TrimSpace(name)

	// If the name is empty or just dots after sanitization, return a default name
	if name == "" || strings.TrimLeft(name, ".") == "" {
		return "unnamed"
	}

	return name
}

// SmartTruncate truncates a string to the specified maximum length while trying to
// preserve word boundaries. It will:
// 1. Try to truncate at the last space before maxLen
