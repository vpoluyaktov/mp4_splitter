// Package ffmpeg provides FFmpeg integration services
package ffmpeg

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"time"

	"mp4_splitter/pkg/models"
	"mp4_splitter/pkg/utils"
)

// Service handles all FFmpeg-related operations.
type Service struct {
	retryAttempts int
	retryDelay    time.Duration
}

// NewService creates a new FFmpeg service instance.
func NewService(retryAttempts int, retryDelay time.Duration) *Service {
	return &Service{
		retryAttempts: retryAttempts,
		retryDelay:    retryDelay,
	}
}

// GetMetadata extracts metadata from an audio file.
func (s *Service) GetMetadata(ctx context.Context, filePath string) (*models.Audiobook, error) {
	var audiobook models.Audiobook
	var lastErr error

	for attempt := 0; attempt < s.retryAttempts; attempt++ {
		if attempt > 0 {
			time.Sleep(s.retryDelay)
		}

		cmd := exec.CommandContext(ctx, "ffprobe",
			"-v", "quiet",
			"-print_format", "json",
			"-show_format",
			"-show_chapters",
			filePath,
		)

		output, err := cmd.Output()
		if err != nil {
			lastErr = fmt.Errorf("failed to execute ffprobe: %w", err)
			continue
		}

		if unmarshalErr := json.Unmarshal(output, &audiobook); unmarshalErr != nil {
			lastErr = fmt.Errorf("failed to parse ffprobe output: %w", err)
			continue
		}

		// Check if we have valid metadata
		if audiobook.Format.Duration != "" {
			return &audiobook, nil
		}

		lastErr = utils.ErrNoMetadata
	}

	return nil, lastErr
}

// ExtractChapter extracts a single chapter from an audiobook.
func (s *Service) ExtractChapter(ctx context.Context, inputFile, outputFile string, startTime, duration float64) error {
	var lastErr error

	for attempt := 0; attempt < s.retryAttempts; attempt++ {
		if attempt > 0 {
			time.Sleep(s.retryDelay)
		}

		cmd := exec.CommandContext(ctx, "ffmpeg",
			"-i", inputFile,
			"-ss", fmt.Sprintf("%f", startTime),
			"-t", fmt.Sprintf("%f", duration),
			"-c", "copy",
			"-y",
			outputFile,
		)

		if err := cmd.Run(); err != nil {
			lastErr = fmt.Errorf("failed to extract chapter: %w", err)
			continue
		}

		return nil
	}

	return lastErr
}

// CheckVersion verifies FFmpeg compatibility.
func (s *Service) CheckVersion(ctx context.Context) error {
	cmd := exec.CommandContext(ctx, "ffmpeg", "-version")
	output, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("failed to check FFmpeg version: %w", err)
	}

	if len(output) == 0 {
		return utils.ErrNoFFmpegOutput
	}

	return nil
}
