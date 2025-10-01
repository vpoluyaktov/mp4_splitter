// Package splitter provides functionality for splitting audiobooks into chapters
package splitter

import (
	"time"
	"errors"

	"mp4_splitter/pkg/logger"
	"mp4_splitter/pkg/models"
)

var (
	// ErrMissingMetadata is returned when required metadata is missing.
	ErrMissingMetadata = errors.New("missing required metadata")
	// ErrNoChapters is returned when no chapters are found in the audiobook.
	ErrNoChapters = errors.New("no chapters found in audiobook")
	// ErrDirectoryExists is returned when the target output directory already exists.
	ErrDirectoryExists = errors.New("output directory already exists")
)

// PartInfo stores information about a split part
type PartInfo struct {
	StartChapter int
	EndChapter   int
	Size         float64
}

// AudiobookSplitter handles the splitting of audiobook files into chapters.
type AudiobookSplitter struct {
	startTime        time.Time
	sizeThreshold    float64
	inputFile        string
	outputDir        string
	customOutputRoot string // Root directory for output if specified
	logger           logger.Logger
	audiobook        *models.Audiobook
	parts            []PartInfo // Track information about each part
}
