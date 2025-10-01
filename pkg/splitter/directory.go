package splitter

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	"mp4_splitter/pkg/utils"
)

// PrepareOutputDirectory creates the output directory structure based on audiobook metadata.
func (s *AudiobookSplitter) PrepareOutputDirectory() error {
	if s.audiobook == nil || s.audiobook.Format.Tags.Artist == "" || s.audiobook.Format.Tags.Title == "" {
		return fmt.Errorf("%w", ErrMissingMetadata)
	}

	// Sanitize and truncate artist and title for directory names
	artist := utils.SanitizeAndTruncate(s.audiobook.Format.Tags.Artist, 30)
	title := utils.SanitizeAndTruncate(s.audiobook.Format.Tags.Title, 100)

	// Handle series information
	seriesName := s.audiobook.Format.Tags.Series
	seriesIndex := s.audiobook.Format.Tags.SeriesIndex
	if seriesName == "" {
		// Try alternative series tags
		seriesName = s.audiobook.Format.Tags.SRNM
		if seriesIndex == "" {
			seriesIndex = s.audiobook.Format.Tags.SRSQ
		}
	}

	// If we have series info, include it in the title
	if seriesName != "" {
		// Sanitize series name
		seriesName = utils.SanitizeAndTruncate(seriesName, 50)

		// Format series index
		index := "00"
		if seriesIndex != "" {
			// Try to parse as float first
			if val, err := strconv.ParseFloat(seriesIndex, 64); err == nil {
				index = fmt.Sprintf("%02.0f", val)
			}
		}

		// Format title with series info
		title = fmt.Sprintf("%s. %s", index, utils.SanitizeAndTruncate(title, 100))
		// Add series name to artist directory
		artist = fmt.Sprintf("%s/%s - %s", artist, utils.SanitizeAndTruncate(artist, 50), utils.SanitizeAndTruncate(seriesName, 150))
	}

	// Build the output path
	outputPath := filepath.Join(s.outputDir, artist, title)
	if s.customOutputRoot != "" {
		outputPath = filepath.Join(s.customOutputRoot, artist, title)
	}

	// Check if directory already exists
	if _, err := os.Stat(outputPath); err == nil {
		return ErrDirectoryExists
	}

	// Create the directory
	if err := os.MkdirAll(outputPath, 0o755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	// Update the output directory
	s.outputDir = outputPath
	return nil
}
