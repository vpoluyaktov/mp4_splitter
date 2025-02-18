// Package splitter provides functionality for splitting audiobooks into chapters
package splitter

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"mp4_splitter/pkg/ffmpeg"
	"mp4_splitter/pkg/logger"
	"mp4_splitter/pkg/models"
	"mp4_splitter/pkg/utils"
)

var (
	// ErrMissingMetadata is returned when required metadata is missing.
	ErrMissingMetadata = errors.New("missing required metadata")
	// ErrNoChapters is returned when no chapters are found in the audiobook.
	ErrNoChapters = errors.New("no chapters found in audiobook")
)

// AudiobookSplitter handles the splitting of audiobook files into chapters.
type AudiobookSplitter struct {
	startTime        time.Time // 24 bytes (largest, should be placed first)
	sizeThreshold    int64     // 8 bytes (aligns naturally after time.Time)
	inputFile        string
	outputDir        string
	customOutputRoot string // Root directory for output if specified
	logger           logger.Logger
	audiobook        *models.Audiobook
}

// New creates a new AudiobookSplitter instance.
func New(inputFile, outputDir, customOutputRoot string, log logger.Logger, sizeThreshold int64) (*AudiobookSplitter, error) {
	// Check if input file exists
	if _, err := os.Stat(inputFile); err != nil {
		return nil, fmt.Errorf("input file does not exist: %w", err)
	}

	// Create the output directory if it doesn't exist
	if err := os.MkdirAll(outputDir, 0o755); err != nil {
		return nil, fmt.Errorf("failed to create output directory: %w", err)
	}

	return &AudiobookSplitter{
		inputFile:        inputFile,
		outputDir:        outputDir,
		customOutputRoot: customOutputRoot,
		logger:           log,
		startTime:        time.Now(),
		sizeThreshold:    sizeThreshold,
	}, nil
}

// PrepareOutputDirectory creates the output directory structure based on audiobook metadata.
func (s *AudiobookSplitter) PrepareOutputDirectory() error {
	if s.audiobook == nil || s.audiobook.Format.Tags.Artist == "" || s.audiobook.Format.Tags.Title == "" {
		return fmt.Errorf("%w", ErrMissingMetadata)
	}

	// Sanitize and truncate artist and title for directory names
	artist := utils.SanitizeAndTruncate(s.audiobook.Format.Tags.Artist, 20)
	title := s.audiobook.Format.Tags.Title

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
		title = fmt.Sprintf("%s. %s", index, utils.SanitizeAndTruncate(title, 50))
		// Add series name to artist directory
		artist = fmt.Sprintf("%s/%s - %s", artist, artist, seriesName)
	}

	// Build the output path
	outputPath := filepath.Join(s.outputDir, artist, title)
	if s.customOutputRoot != "" {
		outputPath = filepath.Join(s.customOutputRoot, artist, title)
	}

	// Create the directory
	if err := os.MkdirAll(outputPath, 0o755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	// Update the output directory
	s.outputDir = outputPath
	return nil
}

// Split splits an audiobook into chapters.
func (s *AudiobookSplitter) Split(ctx context.Context, ffmpegSvc *ffmpeg.Service) error {
	s.logger.Printf("Starting audiobook split - input: %s, output: %s", s.inputFile, s.outputDir)

	// Get file size
	fileSize, err := utils.GetFileSizeMB(s.inputFile)
	if err != nil {
		return fmt.Errorf("failed to get file size: %w", err)
	}

	// Skip small files
	if fileSize < s.sizeThreshold {
		s.logger.Printf("File size below threshold, skipping - size: %d MB, threshold: %d MB", fileSize, s.sizeThreshold)
		return nil
	}

	// Extract metadata if not already loaded
	if s.audiobook == nil {
		audiobook, err := ffmpegSvc.GetMetadata(ctx, s.inputFile)
		if err != nil {
			return fmt.Errorf("failed to extract metadata: %w", err)
		}
		s.audiobook = audiobook
	}

	// Check if we have chapters
	if s.audiobook == nil || len(s.audiobook.Chapters) == 0 {
		return fmt.Errorf("%w", ErrNoChapters)
	}

	// Create output directory if needed
	if err := s.PrepareOutputDirectory(); err != nil {
		return fmt.Errorf("failed to prepare output directory: %w", err)
	}

	// Process chapters
	for i, chapter := range s.audiobook.Chapters {
		chapterTitle := formatChapterTitle(chapter.Tags.Title)
		outputFile := filepath.Join(s.outputDir, fmt.Sprintf("%03d_%s.m4b", i+1, chapterTitle))

		s.logger.Printf("Extracting chapter %d - title: %s, start: %s, end: %s", i+1, chapterTitle, chapter.StartTime, chapter.EndTime)

		// Convert string time values to float64 for calculation
		startTime, _ := strconv.ParseFloat(chapter.StartTime, 64)
		endTime, _ := strconv.ParseFloat(chapter.EndTime, 64)
		duration := fmt.Sprintf("%f", endTime-startTime)
		if err := ffmpegSvc.ExtractChapter(ctx, s.inputFile, outputFile, chapter.StartTime, duration); err != nil {
			return fmt.Errorf("failed to extract chapter: %w", err)
		}
	}

	s.logger.Printf("Finished splitting audiobook - duration: %v, chapters: %d", time.Since(s.startTime), len(s.audiobook.Chapters))

	return nil
}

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
