// Package splitter provides functionality for splitting audiobooks into chapters.
package splitter

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path"
	"strconv"
	"time"

	"mp4_splitter/pkg/ffmpeg"
	"mp4_splitter/pkg/logger"
	"mp4_splitter/pkg/models"
	"mp4_splitter/pkg/utils"
)

var (
	// ErrInputFileNotExist is returned when the input file does not exist.
	ErrInputFileNotExist = errors.New("input file does not exist")

	// ErrMetadataNotLoaded is returned when attempting to operate on an audiobook without loaded metadata.
	ErrMetadataNotLoaded = errors.New("audiobook metadata not loaded")

	// ErrInsufficientChapters is returned when the audiobook has less than 2 chapters.
	ErrInsufficientChapters = errors.New("audiobook has less than 2 chapters, nothing to split")
)

// AudiobookSplitter handles the splitting of audiobook files into chapters.
type AudiobookSplitter struct {
	audiobook        *models.Audiobook
	logger           logger.Logger
	inputFile        string
	outputDir        string
	customOutputRoot string // Root directory for output if specified
	startTime        time.Time
	sizeThreshold    int64  // Size threshold in MB. Files smaller than this will not be split
}

// New creates a new AudiobookSplitter instance.
func New(inputFile string, log logger.Logger, outputRoot string, sizeThreshold int64) (*AudiobookSplitter, error) {
	if _, err := os.Stat(inputFile); os.IsNotExist(err) {
		return nil, fmt.Errorf("%w: %s", ErrInputFileNotExist, inputFile)
	}

	return &AudiobookSplitter{
		inputFile:        inputFile,
		logger:           log,
		customOutputRoot: outputRoot,
		startTime:        time.Now(),
		sizeThreshold:    sizeThreshold,
	}, nil
}

// SetAudiobook sets the audiobook metadata.
func (s *AudiobookSplitter) SetAudiobook(audiobook *models.Audiobook) {
	s.audiobook = audiobook
}

// InputFile returns the input file path.
func (s *AudiobookSplitter) InputFile() string {
	return s.inputFile
}

// PrepareOutputDirectory creates the output directory structure.
func (s *AudiobookSplitter) PrepareOutputDirectory() error {
	if s.audiobook == nil {
		return ErrMetadataNotLoaded
	}

	// Use custom output root if specified, otherwise use input file directory
	baseDir := path.Dir(s.inputFile)
	if s.customOutputRoot != "" {
		baseDir = s.customOutputRoot
	}

	s.outputDir = path.Join(
		baseDir,
		utils.SanitizeAndTruncate(s.audiobook.Format.Tags.Artist, 20),
		utils.SanitizeAndTruncate(s.audiobook.Format.Tags.Title, 50),
	)

	if err := os.MkdirAll(s.outputDir, 0o755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	return nil
}

// Split splits the audiobook into chapters or copies it whole based on size threshold.
func (s *AudiobookSplitter) Split(ctx context.Context, ffmpegSvc *ffmpeg.Service) error {
	if s.audiobook == nil {
		return ErrMetadataNotLoaded
	}

	// Check file size if threshold is set
	if s.sizeThreshold > 0 {
		size, err := utils.GetFileSizeMB(s.inputFile)
		if err != nil {
			return fmt.Errorf("failed to get file size: %w", err)
		}

		if size < s.sizeThreshold {
			s.logger.Printf("File size (%d MB) is below threshold (%d MB), copying whole file", size, s.sizeThreshold)
			dstFile := path.Join(s.outputDir, path.Base(s.inputFile))
			return utils.CopyFile(s.inputFile, dstFile)
		}
	}

	// Proceed with splitting if file is large enough or no threshold is set
	if len(s.audiobook.Chapters) < 2 {
		return ErrInsufficientChapters
	}

	for i, chapter := range s.audiobook.Chapters {
		s.logger.Printf("Processing chapter %d/%d: %s",
			i+1,
			len(s.audiobook.Chapters),
			chapter.Tags.Title,
		)

		if err := s.extractChapter(ctx, ffmpegSvc, i+1, chapter); err != nil {
			s.logger.Printf("Failed to extract chapter %s: %s",
				chapter.Tags.Title,
				err.Error(),
			)
			return fmt.Errorf("failed to extract chapter %d: %w", i+1, err)
		}
	}

	s.logger.Printf("Finished processing audiobook in %s (%d chapters)",
		time.Since(s.startTime).String(),
		len(s.audiobook.Chapters),
	)

	return nil
}

// extractChapter extracts a single chapter from the audiobook.
func (s *AudiobookSplitter) extractChapter(ctx context.Context, ffmpegSvc *ffmpeg.Service, chapterNo int, chapter models.Chapter) error {
	chapterTitle := utils.SanitizeAndTruncate(chapter.Tags.Title, 100)
	outputFile := path.Join(s.outputDir, fmt.Sprintf("%04d-%s.m4b", chapterNo, chapterTitle))

	startTime, err := strconv.ParseFloat(chapter.StartTime, 64)
	if err != nil {
		return fmt.Errorf("invalid start time: %w", err)
	}

	endTime, err := strconv.ParseFloat(chapter.EndTime, 64)
	if err != nil {
		return fmt.Errorf("invalid end time: %w", err)
	}

	// Calculate duration
	duration := fmt.Sprintf("%.3f", endTime-startTime)

	// Extract the chapter using ffmpeg service
	if err := ffmpegSvc.ExtractChapter(ctx, s.inputFile, outputFile, chapter.StartTime, duration); err != nil {
		return fmt.Errorf("failed to extract chapter: %w", err)
	}

	return nil
}
