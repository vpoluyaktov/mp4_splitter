// Package splitter provides functionality for splitting audiobooks into chapters.
package splitter

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path"
	"strconv"

	"github.com/vpoluyaktov/mp4_splitter/pkg/logger"
	"github.com/vpoluyaktov/mp4_splitter/pkg/models"
	"github.com/vpoluyaktov/mp4_splitter/pkg/utils"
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
	audiobook *models.Audiobook
	logger    logger.Logger
	inputFile string
	outputDir string
}

// New creates a new AudiobookSplitter instance.
func New(inputFile string, log logger.Logger) (*AudiobookSplitter, error) {
	if _, err := os.Stat(inputFile); os.IsNotExist(err) {
		return nil, fmt.Errorf("%w: %s", ErrInputFileNotExist, inputFile)
	}

	return &AudiobookSplitter{
		inputFile: inputFile,
		logger:    log,
	}, nil
}

// LoadMetadata loads the audiobook metadata using ffprobe.
func (s *AudiobookSplitter) LoadMetadata() error {
	cmd := exec.Command("ffprobe", "-v", "quiet", "-show_format", "-show_chapters", "-print_format", "json", s.inputFile)
	output, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("failed to execute ffprobe: %w", err)
	}

	var audiobook models.Audiobook
	if err := json.Unmarshal(output, &audiobook); err != nil {
		return fmt.Errorf("failed to parse ffprobe output: %w", err)
	}

	audiobook.Format.Filename = s.inputFile
	s.audiobook = &audiobook
	return nil
}

// PrepareOutputDirectory creates the output directory structure.
func (s *AudiobookSplitter) PrepareOutputDirectory() error {
	if s.audiobook == nil {
		return ErrMetadataNotLoaded
	}

	s.outputDir = path.Join(
		path.Dir(s.inputFile),
		utils.SanitizeAndTruncate(s.audiobook.Format.Tags.Artist, 20),
		utils.SanitizeAndTruncate(s.audiobook.Format.Tags.Title, 50),
	)

	if err := os.MkdirAll(s.outputDir, 0o755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	return nil
}

// Split splits the audiobook into chapters.
func (s *AudiobookSplitter) Split() error {
	if s.audiobook == nil {
		return ErrMetadataNotLoaded
	}

	if len(s.audiobook.Chapters) < 2 {
		return ErrInsufficientChapters
	}

	s.logger.Printf("Starting to split audiobook into %d chapters\n", len(s.audiobook.Chapters))

	for i, chapter := range s.audiobook.Chapters {
		s.logger.Printf("Processing chapter %d/%d\n", i+1, len(s.audiobook.Chapters))
		if err := s.extractChapter(i+1, chapter); err != nil {
			s.logger.Printf("Error processing chapter %d: %v\n", i+1, err)
		}
	}

	return nil
}

// extractChapter extracts a single chapter from the audiobook.
func (s *AudiobookSplitter) extractChapter(chapterNo int, chapter models.Chapter) error {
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

	// Add small offsets to avoid frame boundary issues
	startTime += 0.001
	endTime -= 0.001

	cmd := exec.Command("ffmpeg",
		"-y",
		"-i", s.audiobook.Format.Filename,
		"-ss", strconv.FormatFloat(startTime, 'f', 3, 64),
		"-to", strconv.FormatFloat(endTime, 'f', 3, 64),
		"-vn",
		"-acodec", "copy",
		outputFile,
	)

	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("ffmpeg error: %w\nOutput: %s", err, string(output))
	}

	return nil
}
