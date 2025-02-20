package splitter

import "strings"

// formatChapterTitle formats the chapter title, handling numeric-only titles.
func formatChapterTitle(title string) string {
	// Remove any trailing dots and whitespace
	title = strings.TrimRight(title, ". ")
	// Replace any remaining dots with underscores
	title = strings.ReplaceAll(title, ".", "_")
	// Replace any slashes with dashes
	title = strings.ReplaceAll(title, "/", "-")
	// Replace any colons with dashes
	title = strings.ReplaceAll(title, ":", "-")
	return title
}
