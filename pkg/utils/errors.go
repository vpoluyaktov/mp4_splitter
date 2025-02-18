package utils

import "errors"

// Common errors.
var (
	ErrOutputDirRequired = errors.New("output directory is required")
	ErrProcessingFailed  = errors.New("one or more files failed to process")
	ErrInvalidSizeFormat = errors.New("invalid size format: expected format like 100M, 100MB, 1.5G, or 1.5GB")
	ErrInvalidNumber     = errors.New("invalid number in size format")
	ErrInvalidUnit       = errors.New("invalid unit in size format")
	ErrNoMetadata        = errors.New("no valid metadata found")
	ErrNoFFmpegOutput    = errors.New("no output from FFmpeg")
)
