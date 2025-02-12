package splitter

import (
	"context"
	"os"
	"path"
	"testing"

	"mp4_splitter/pkg/ffmpeg"
	"mp4_splitter/pkg/logger"
	"mp4_splitter/pkg/models"
	"mp4_splitter/pkg/utils"
)

func createTempFile(t *testing.T) string {
	t.Helper()
	tmpFile, err := os.CreateTemp("", "test-audiobook-*.m4b")
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}
	t.Cleanup(func() {
		os.Remove(tmpFile.Name())
	})
	return tmpFile.Name()
}

func TestNew(t *testing.T) {
	mockLogger := logger.NewMockLogger()

	t.Run("with non-existent file", func(t *testing.T) {
		_, err := New("/non/existent/file.m4b", mockLogger, "", 0)
		if err == nil {
			t.Error("expected error for non-existent file, got nil")
		}
	})

	t.Run("with existing file", func(t *testing.T) {
		tmpFile := createTempFile(t)
		splitter, err := New(tmpFile, mockLogger, "", 0)
		if err != nil {
			t.Errorf("unexpected error: %v", err)
		}
		if splitter.inputFile != tmpFile {
			t.Errorf("expected input file %q, got %q", tmpFile, splitter.inputFile)
		}
	})
}

func TestPrepareOutputDirectory(t *testing.T) {
	mockLogger := logger.NewMockLogger()
	tmpFile := createTempFile(t)
	splitter, _ := New(tmpFile, mockLogger, "", 0)

	// Set up test audiobook data
	splitter.audiobook = &models.Audiobook{
		Format: models.Format{
			Tags: models.Tags{
				Artist: "Test Artist",
				Title:  "Test Title",
			},
		},
	}

	t.Run("creates output directory", func(t *testing.T) {
		err := splitter.PrepareOutputDirectory()
		if err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		expectedDir := path.Join(
			path.Dir(tmpFile),
			utils.SanitizeAndTruncate(splitter.audiobook.Format.Tags.Artist, 20),
			utils.SanitizeAndTruncate(splitter.audiobook.Format.Tags.Title, 50),
		)

		if _, err := os.Stat(expectedDir); os.IsNotExist(err) {
			t.Errorf("output directory was not created: %v", err)
		}

		// Cleanup
		os.RemoveAll(expectedDir)
	})
}

func TestSplit(t *testing.T) {
	mockLogger := logger.NewMockLogger()
	tmpFile := createTempFile(t)
	splitter, _ := New(tmpFile, mockLogger, "", 0)
	ffmpegSvc := &ffmpeg.Service{}

	t.Run("with no metadata loaded", func(t *testing.T) {
		err := splitter.Split(context.Background(), ffmpegSvc)
		if err == nil {
			t.Error("expected error for no metadata, got nil")
		}
	})

	t.Run("with no chapters", func(t *testing.T) {
		splitter.audiobook = &models.Audiobook{
			Chapters: []models.Chapter{},
		}
		err := splitter.Split(context.Background(), ffmpegSvc)
		if err == nil {
			t.Error("expected error for no chapters, got nil")
		}
	})

	t.Run("with single chapter", func(t *testing.T) {
		splitter.audiobook = &models.Audiobook{
			Chapters: []models.Chapter{
				{
					ID: 1,
					Tags: models.ChapterTags{
						Title: "Chapter 1",
					},
				},
			},
		}
		err := splitter.Split(context.Background(), ffmpegSvc)
		if err == nil {
			t.Error("expected error for single chapter, got nil")
		}
	})
}
