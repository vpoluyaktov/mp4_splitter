package splitter

import (
	"context"
	"os"
	"path"
	"testing"
	"time"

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
		_, err := New("/non/existent/file.m4b", "", "", mockLogger, 0)
		if err == nil {
			t.Error("expected error for non-existent file, got nil")
		}
	})

	t.Run("with existing file", func(t *testing.T) {
		tmpFile := createTempFile(t)
		tmpDir, err := os.MkdirTemp("", "output-*")
		if err != nil {
			t.Fatalf("failed to create temp dir: %v", err)
		}
		t.Cleanup(func() {
			os.RemoveAll(tmpDir)
		})

		splitter, err := New(tmpFile, tmpDir, "", mockLogger, 0)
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

	tests := []struct {
		name     string
		tags     models.Tags
		expected []string // path components after the base directory
	}{
		{
			name: "without series",
			tags: models.Tags{
				Artist: "Test Artist",
				Title:  "Test Title",
			},
			expected: []string{
				"Test Artist",
				"Test Title",
			},
		},
		{
			name: "with series",
			tags: models.Tags{
				Artist:      "Test Author",
				Title:       "Test Book",
				Series:      "Test Series",
				SeriesIndex: "1",
			},
			expected: []string{
				"Test Author",
				"Test Author - Test Series",
				"01. Test Book",
			},
		},
		{
			name: "with series decimal index",
			tags: models.Tags{
				Artist:      "Test Author",
				Title:       "Test Book",
				Series:      "Test Series",
				SeriesIndex: "1.5",
			},
			expected: []string{
				"Test Author",
				"Test Author - Test Series",
				"02. Test Book",
			},
		},
		{
			name: "with series no index",
			tags: models.Tags{
				Artist:      "Test Author",
				Title:       "Test Book",
				Series:      "Test Series",
				SeriesIndex: "",
			},
			expected: []string{
				"Test Author",
				"Test Author - Test Series",
				"00. Test Book",
			},
		},
		{
			name: "with alternative series tags",
			tags: models.Tags{
				Artist: "Test Author",
				Title:  "Test Book",
				SRNM:   "Super Powereds",
				SRSQ:   "1",
			},
			expected: []string{
				"Test Author",
				"Test Author - Super Powereds",
				"01. Test Book",
			},
		},
		{
			name: "with mixed series tags",
			tags: models.Tags{
				Artist:      "Test Author",
				Title:       "Test Book",
				Series:      "",           // Empty primary series name
				SeriesIndex: "2",          // Primary index present
				SRNM:        "Alt Series", // Alternative series name
				SRSQ:        "3",          // Alternative index (should be ignored)
			},
			expected: []string{
				"Test Author",
				"Test Author - Alt Series",
				"02. Test Book",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create a temporary directory for output
			tmpDir, err := os.MkdirTemp("", "output-*")
			if err != nil {
				t.Fatalf("failed to create temp dir: %v", err)
			}
			t.Cleanup(func() {
				os.RemoveAll(tmpDir)
			})

			// Create splitter with temp directory
			splitter, err := New(tmpFile, tmpDir, "", mockLogger, 0)
			if err != nil {
				t.Fatalf("failed to create splitter: %v", err)
			}

			// Set audiobook metadata
			splitter.audiobook = &models.Audiobook{
				Format: models.Format{
					Tags: tt.tags,
				},
			}

			// Prepare output directory
			if err := splitter.PrepareOutputDirectory(); err != nil {
				t.Errorf("unexpected error: %v", err)
			}

			// Use the temp directory as custom output root
			splitter.customOutputRoot = tmpDir

			// Create the output directory
			if err := os.MkdirAll(tmpDir, 0o755); err != nil {
				t.Fatalf("failed to create output directory: %v", err)
			}

			// Call PrepareOutputDirectory to create the directory structure
			if err := splitter.PrepareOutputDirectory(); err != nil {
				t.Errorf("failed to prepare output directory: %v", err)
			}

			// Build expected path and check if it exists
			expectedComponents := append([]string{tmpDir}, tt.expected...)
			expectedDir := path.Join(expectedComponents...)

			if _, err := os.Stat(expectedDir); err != nil {
				t.Errorf("error checking output directory: %v\nexpected directory: %s", err, expectedDir)
			}

			// Cleanup
			os.RemoveAll(tmpDir)
		})
	}

	t.Run("creates output directory with custom root", func(t *testing.T) {
		// Create a temporary directory for custom root
		tmpDir, err := os.MkdirTemp("", "custom-root-*")
		if err != nil {
			t.Fatalf("failed to create temp dir: %v", err)
		}
		defer os.RemoveAll(tmpDir)

		splitter, _ := New(tmpFile, tmpDir, "", mockLogger, 0)
		splitter.audiobook = &models.Audiobook{
			Format: models.Format{
				Tags: models.Tags{
					Artist: "Custom Artist",
					Title:  "Custom Title",
				},
			},
		}

		err = splitter.PrepareOutputDirectory()
		if err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		expectedDir := path.Join(
			tmpDir,
			utils.SanitizeAndTruncate("Custom Artist", 20),
			utils.SanitizeAndTruncate("Custom Title", 50),
		)

		if _, err := os.Stat(expectedDir); os.IsNotExist(err) {
			t.Errorf("output directory was not created: %v", err)
		}
	})
}

func TestSplit(t *testing.T) {
	mockLogger := logger.NewMockLogger()
	tmpFile := createTempFile(t)

	// Create temporary output directory
	tmpDir, err := os.MkdirTemp("", "output-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	t.Cleanup(func() {
		os.RemoveAll(tmpDir)
	})

	// Create splitter with temp directory
	splitter, err := New(tmpFile, tmpDir, "", mockLogger, 0)
	if err != nil {
		t.Fatalf("failed to create splitter: %v", err)
	}

	// Create ffmpeg service with retry settings
	ffmpegSvc := ffmpeg.NewService(3, time.Second)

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
