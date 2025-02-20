package utils

import (
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
)

// ParseFileSize converts a human-readable size string (e.g., "1.5GB", "500MB") to bytes.
func ParseFileSize(size string) (int64, error) {
	// Remove any whitespace and convert to uppercase for consistency
	size = strings.TrimSpace(strings.ToUpper(size))

	// Regular expression to match number and unit (case insensitive)
	re := regexp.MustCompile(`(?i)^([\d.]+)\s*([KMGT])?B?$`)
	matches := re.FindStringSubmatch(size)

	if matches == nil {
		return 0, ErrInvalidSizeFormat
	}

	// Parse the number
	num, err := strconv.ParseFloat(matches[1], 64)
	if err != nil {
		return 0, ErrInvalidNumber
	}

	// Convert to bytes based on unit
	unit := strings.ToUpper(matches[2])
	var multiplier int64
	// If no unit specified, treat as bytes
	if unit == "" {
		unit = "B"
	}
	switch unit {
	case "B":
		multiplier = 1
	case "K":
		multiplier = 1024
	case "M":
		multiplier = 1024 * 1024
	case "G":
		multiplier = 1024 * 1024 * 1024
	case "T":
		multiplier = 1024 * 1024 * 1024 * 1024
	default:
		return 0, ErrInvalidUnit
	}

	return int64(num * float64(multiplier)), nil
}

// GetFileSizeMB returns the size of a file in megabytes.
func GetFileSizeMB(path string) (float64, error) {
	info, err := os.Stat(path)
	if err != nil {
		return 0, fmt.Errorf("failed to get file size: %w", err)
	}
	return float64(info.Size()) / float64(1024*1024), nil // Convert bytes to MB using float division
}

// CopyFile copies a file from src to dst.
func CopyFile(src, dst string) error {
	input, err := os.ReadFile(src)
	if err != nil {
		return fmt.Errorf("failed to read source file: %w", err)
	}

	err = os.WriteFile(dst, input, 0o644)
	if err != nil {
		return fmt.Errorf("failed to write destination file: %w", err)
	}

	return nil
}
