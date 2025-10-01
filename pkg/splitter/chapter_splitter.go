// Package splitter provides functionality for splitting audiobooks into chapters
package splitter

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"mp4_splitter/pkg/ffmpeg"
	"mp4_splitter/pkg/logger"
	"mp4_splitter/pkg/utils"
)

// New creates a new AudiobookSplitter instance.
func New(inputFile, outputDir, customOutputRoot string, log logger.Logger, sizeThreshold float64) (*AudiobookSplitter, error) {
	// Check if input file exists
	if _, err := os.Stat(inputFile); err != nil {
		return nil, fmt.Errorf("input file does not exist: %w", err)
	}

	// If outputDir ends with .m4b, use its parent directory
	if filepath.Ext(outputDir) == ".m4b" {
		outputDir = filepath.Dir(outputDir)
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

// Split splits an audiobook into chapters.
func (s *AudiobookSplitter) Split(ctx context.Context, ffmpegSvc *ffmpeg.Service) error {
	s.logger.Printf("Starting audiobook split - input: %s, output: %s", s.inputFile, s.outputDir)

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
		return fmt.Errorf("no chapters found in audiobook")
	}

	// Check if output directory already exists
	if err := s.PrepareOutputDirectory(); err != nil {
		if errors.Is(err, ErrDirectoryExists) {
			s.logger.Printf("Skipping file - output directory already exists")
			return nil
		}
		return fmt.Errorf("failed to prepare output directory: %w", err)
	}

	// Get file size
	fileSize, err := utils.GetFileSizeMB(s.inputFile)
	if err != nil {
		return fmt.Errorf("failed to get file size: %w", err)
	}

	// For small files, just copy them to the output directory
	if fileSize < s.sizeThreshold {
		s.logger.Printf("File size below threshold, copying without splitting - size: %.2f MB, threshold: %.2f MB", fileSize, s.sizeThreshold)
		// Get the output path based on metadata
		outputPath := filepath.Join(s.outputDir, s.audiobook.Format.Tags.Title+".m4b")
		
		// Create output directory
		if err := os.MkdirAll(filepath.Dir(outputPath), 0o755); err != nil {
			return fmt.Errorf("failed to create output directory: %w", err)
		}
		
		// Copy the file
		if err := utils.CopyFile(s.inputFile, outputPath); err != nil {
			return fmt.Errorf("failed to copy file: %w", err)
		}
		return nil
	}

	// Process chapters
	for i, chapter := range s.audiobook.Chapters {
		chapterTitle := formatChapterTitle(chapter.Tags.Title)
		outputFile := filepath.Join(s.outputDir, fmt.Sprintf("%03d_%s.m4b", i+1, chapterTitle))

		// Convert string time values to float64 for calculation
		startTime, _ := strconv.ParseFloat(chapter.StartTime, 64)
		endTime, _ := strconv.ParseFloat(chapter.EndTime, 64)
		startTime = startTime + 0.001
		endTime = endTime - 0.001
		duration := endTime - startTime

		// Calculate estimated chapter size based on duration ratio
		totalDuration, _ := strconv.ParseFloat(s.audiobook.Format.Duration, 64)
		estimatedSize := (fileSize / totalDuration) * duration

		s.logger.Printf("Extracting chapter %d of %d - title: %s (estimated size: %.2f MB)", i+1, len(s.audiobook.Chapters), chapterTitle, estimatedSize)
		if err := ffmpegSvc.ExtractChapter(ctx, s.inputFile, outputFile, startTime, duration); err != nil {
			return fmt.Errorf("failed to extract chapter: %w", err)
		}
	}

	s.logger.Printf("Finished splitting audiobook - duration: %v, chapters: %d", time.Since(s.startTime), len(s.audiobook.Chapters))

	return nil
}
