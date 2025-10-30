package splitter

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"mp4_splitter/pkg/ffmpeg"
	"mp4_splitter/pkg/utils"
)

// SplitBySize splits an audiobook into parts based on size threshold.
func (s *AudiobookSplitter) SplitBySize(ctx context.Context, ffmpegSvc *ffmpeg.Service) error {
	s.logger.Printf("Starting audiobook split by size - input: %s, output: %s", s.inputFile, s.outputDir)

	// Extract metadata if not already loaded
	if s.audiobook == nil {
		audiobook, err := ffmpegSvc.GetMetadata(ctx, s.inputFile)
		if err != nil {
			return fmt.Errorf("failed to extract metadata: %w", err)
		}
		s.audiobook = audiobook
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

	// Calculate parts based on chapter sizes
	s.parts = make([]PartInfo, 0)
	currentPart := PartInfo{StartChapter: 0}
	currentSize := 0.0

	for i := 0; i < len(s.audiobook.Chapters); i++ {
		// Calculate chapter size based on duration
		startTime, _ := strconv.ParseFloat(s.audiobook.Chapters[i].StartTime, 64)
		endTime, _ := strconv.ParseFloat(s.audiobook.Chapters[i].EndTime, 64)
		duration := endTime - startTime
		// Convert duration string to float64
		totalDuration, _ := strconv.ParseFloat(s.audiobook.Format.Duration, 64)
		chapterSize := (fileSize / totalDuration) * duration

		// If adding this chapter would exceed threshold, finalize current part
		if currentSize+chapterSize > s.sizeThreshold && i > currentPart.StartChapter {
			currentPart.EndChapter = i - 1
			currentPart.Size = currentSize
			s.parts = append(s.parts, currentPart)
			currentPart = PartInfo{StartChapter: i}
			currentSize = chapterSize
		} else {
			currentSize += chapterSize
		}
	}

	// Add final part
	if currentPart.StartChapter < len(s.audiobook.Chapters) {
		currentPart.EndChapter = len(s.audiobook.Chapters) - 1
		currentPart.Size = currentSize
		s.parts = append(s.parts, currentPart)
	}

	// Extract each part
	for i, part := range s.parts {
		s.logger.Printf("Extracting part %d of %d (chapters %d-%d, estimated size: %.2f MB)", i+1, len(s.parts), part.StartChapter+1, part.EndChapter+1, part.Size)
		if err := s.extractPart(ctx, ffmpegSvc, i+1, part.StartChapter, part.EndChapter); err != nil {
			return fmt.Errorf("failed to extract part %d: %w", i+1, err)
		}
	}

	s.logger.Printf("Finished splitting audiobook by size - parts: %d", len(s.parts))
	return nil
}

// extractPart extracts a range of chapters into a single part file.
func (s *AudiobookSplitter) extractPart(ctx context.Context, ffmpegSvc *ffmpeg.Service, partNum, startChapter, endChapter int) error {
	// Get start time from first chapter and convert to float64
	startTime, err := strconv.ParseFloat(s.audiobook.Chapters[startChapter].StartTime, 64)
	if err != nil {
		return fmt.Errorf("failed to parse start time: %w", err)
	}

	// Calculate duration from last chapter's end time minus first chapter's start time
	endTime, err := strconv.ParseFloat(s.audiobook.Chapters[endChapter].EndTime, 64)
	if err != nil {
		return fmt.Errorf("failed to parse end time: %w", err)
	}

	startTime = startTime + 0.001
	endTime = endTime - 0.001
	duration := endTime - startTime

	// Format the output filename with leading zeros for part number
	baseName := strings.TrimSuffix(filepath.Base(s.inputFile), filepath.Ext(s.inputFile))
	outputFile := filepath.Join(s.outputDir, fmt.Sprintf("%s, Part %02d%s", baseName, partNum, filepath.Ext(s.inputFile)))

	// Extract the part
	return ffmpegSvc.ExtractChapter(ctx, s.inputFile, outputFile, startTime, duration)
}
