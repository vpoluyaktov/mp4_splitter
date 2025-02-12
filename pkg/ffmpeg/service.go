// Package ffmpeg provides FFmpeg integration services
package ffmpeg

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"time"

	"mp4_splitter/pkg/models"
)

// Service handles all FFmpeg-related operations
type Service struct {
	retryAttempts int
	retryDelay    time.Duration
}

// NewService creates a new FFmpeg service instance
func NewService(retryAttempts int, retryDelay time.Duration) *Service {
	return &Service{
		retryAttempts: retryAttempts,
		retryDelay:    retryDelay,
	}
}

// GetMetadata extracts metadata from an audio file
func (s *Service) GetMetadata(ctx context.Context, filePath string) (*models.Audiobook, error) {
	var audiobook models.Audiobook
	var lastErr error

	// First get basic metadata and chapters from ffprobe
	for attempt := 0; attempt < s.retryAttempts; attempt++ {
		if attempt > 0 {
			time.Sleep(s.retryDelay)
		}

		cmd := exec.CommandContext(ctx, "ffprobe",
			"-v", "quiet",
			"-show_format",
			"-show_chapters",
			"-print_format", "json",
			filePath,
		)

		output, err := cmd.Output()
		if err != nil {
			lastErr = fmt.Errorf("ffprobe failed (attempt %d/%d): %w", attempt+1, s.retryAttempts, err)
			continue
		}

		if err := json.Unmarshal(output, &audiobook); err != nil {
			lastErr = fmt.Errorf("failed to parse ffprobe output: %w", err)
			continue
		}

		// Get additional metadata from mediainfo
		cmd = exec.CommandContext(ctx, "mediainfo",
			"--Output=JSON",
			filePath,
		)

		output, err = cmd.Output()
		if err != nil {
			lastErr = fmt.Errorf("mediainfo failed (attempt %d/%d): %w", attempt+1, s.retryAttempts, err)
			continue
		}

		var mediainfoData struct {
			Media struct {
				Track []struct {
					Type string `json:"@type"`
					Extra struct {
						SRNM string `json:"SRNM"`
						SRSQ string `json:"SRSQ"`
					} `json:"extra"`
				} `json:"track"`
			} `json:"media"`
		}

		if err := json.Unmarshal(output, &mediainfoData); err != nil {
			lastErr = fmt.Errorf("failed to parse mediainfo output: %w", err)
			continue
		}

		// Look for General track type which contains the tags
		for _, track := range mediainfoData.Media.Track {
			if track.Type == "General" {
				audiobook.Format.Tags.SRNM = track.Extra.SRNM
				audiobook.Format.Tags.SRSQ = track.Extra.SRSQ
				break
			}
		}

		audiobook.Format.Filename = filePath
		return &audiobook, nil
	}

	return nil, lastErr
}

// ExtractChapter extracts a single chapter from an audiobook
func (s *Service) ExtractChapter(ctx context.Context, inputFile, outputFile string, startTime, duration string) error {
	var lastErr error

	for attempt := 0; attempt < s.retryAttempts; attempt++ {
		if attempt > 0 {
			time.Sleep(s.retryDelay)
		}

		cmd := exec.CommandContext(ctx, "ffmpeg",
			"-i", inputFile,
			"-ss", startTime,
			"-t", duration,
			"-c", "copy",
			"-y",
			outputFile,
		)

		if err := cmd.Run(); err != nil {
			lastErr = fmt.Errorf("ffmpeg failed (attempt %d/%d): %w", attempt+1, s.retryAttempts, err)
			continue
		}

		return nil
	}

	return lastErr
}

// CheckVersion verifies FFmpeg compatibility
func (s *Service) CheckVersion(ctx context.Context) error {
	cmd := exec.CommandContext(ctx, "ffmpeg", "-version")
	output, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("failed to get FFmpeg version: %w", err)
	}

	// TODO: Add version parsing and compatibility check
	_ = output
	return nil
}
