// Package cmd provides the command line interface
package cmd

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/spf13/cobra"

	"mp4_splitter/pkg/ffmpeg"
	"mp4_splitter/pkg/logger"
	"mp4_splitter/pkg/splitter"
	"mp4_splitter/pkg/utils"
)

var (
	// Global flags.
	outputDir     string
	logLevel      string
	logFormat     string
	workers       int
	retryAttempts int
	retryDelay    time.Duration
	sizeThreshold string  // human readable format like "500MB", "1.5GB"
	parsedSize    float64 // parsed size in MB
	splitMode     string  // split mode: "chapter" or "size"
)

// rootCmd represents the base command.
var rootCmd = &cobra.Command{
	Use:   "mp4_splitter [files...]",
	Short: "Split M4B audiobooks into chapters",
	Long: `MP4 Splitter is a tool for splitting M4B audiobooks into chapters.
It uses FFmpeg to extract metadata and split the files.`,
	PreRunE: func(cmd *cobra.Command, args []string) error {
		// Parse size threshold
		if sizeThreshold != "" {
			size, err := utils.ParseFileSize(sizeThreshold)
			if err != nil {
				return fmt.Errorf("invalid size threshold: %w", err)
			}
			parsedSize = float64(size) / float64(1024*1024) // Convert to MB using float division
		}

		return nil
	},
	RunE: runCommand,
}

// Execute adds all child commands to the root command and sets flags appropriately.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().StringVarP(&outputDir, "output", "o", "", "Output directory for split files")
	rootCmd.PersistentFlags().StringVarP(&logLevel, "log-level", "l", "info", "Log level (debug, info, warn, error)")
	rootCmd.PersistentFlags().StringVarP(&logFormat, "log-format", "f", "text", "Log format (text, json)")
	rootCmd.PersistentFlags().IntVarP(&workers, "workers", "w", 1, "Number of worker threads")
	rootCmd.PersistentFlags().IntVar(&retryAttempts, "retry-attempts", 3, "Number of retry attempts for FFmpeg operations")
	rootCmd.PersistentFlags().DurationVar(&retryDelay, "retry-delay", time.Second, "Delay between retry attempts")
	rootCmd.PersistentFlags().StringVar(&sizeThreshold, "size-threshold", "", "Size threshold for splitting (e.g., '500MB', '1.5GB')")
	rootCmd.PersistentFlags().StringVar(&splitMode, "split-mode", "size", "Split mode: 'size' or 'chapter'")
}

func runCommand(cmd *cobra.Command, args []string) error {
	if len(args) == 0 {
		if err := cmd.Help(); err != nil {
			return fmt.Errorf("failed to show help: %w", err)
		}
		return nil
	}

	// Expand glob patterns in args
	var expandedFiles []string
	for _, pattern := range args {
		matches, err := filepath.Glob(pattern)
		if err != nil {
			return fmt.Errorf("invalid glob pattern '%s': %w", pattern, err)
		}
		if len(matches) == 0 {
			return fmt.Errorf("no files found matching pattern '%s'", pattern)
		}
		expandedFiles = append(expandedFiles, matches...)
	}
	// Replace args with expanded files
	args = expandedFiles

	// Validate split mode
	if splitMode != "chapter" && splitMode != "size" {
		return fmt.Errorf("invalid split mode '%s': must be 'chapter' or 'size'", splitMode)
	}

	if outputDir == "" {
		return utils.ErrOutputDirRequired
	}

	// Create output directory if it doesn't exist
	if err := os.MkdirAll(outputDir, 0o755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	// Create logger
	level := logger.Info
	switch logLevel {
	case "debug":
		level = logger.Debug
	case "info":
		level = logger.Info
	case "warn":
		level = logger.Warn
	case "error":
		level = logger.Error
	}

	format := logger.FormatText
	if logFormat == "json" {
		format = logger.FormatJSON
	}

	log := logger.NewLogger(os.Stdout, level, format)

	// Create FFmpeg service
	ffmpegService := ffmpeg.NewService(retryAttempts, retryDelay)

	// Check FFmpeg availability
	if err := ffmpegService.CheckVersion(context.Background()); err != nil {
		return fmt.Errorf("FFmpeg check failed: %w", err)
	}

	// Process files
	var wg sync.WaitGroup
	sem := make(chan struct{}, workers)
	hasError := false

	for _, file := range args {
		wg.Add(1)
		sem <- struct{}{} // Acquire semaphore

		go func(inputFile string) {
			defer wg.Done()
			defer func() { <-sem }() // Release semaphore

			// Create splitter
			s, err := splitter.New(inputFile, outputDir, outputDir, log, parsedSize)
			if err != nil {
				log.Printf("Failed to create splitter for %s: %v", inputFile, err)
				hasError = true
				return
			}

			// Split file based on mode
			var splitErr error
			if splitMode == "size" {
				splitErr = s.SplitBySize(context.Background(), ffmpegService)
			} else {
				splitErr = s.Split(context.Background(), ffmpegService)
			}

			if splitErr != nil {
				log.Printf("Failed to split file %s: %v", inputFile, splitErr)
				hasError = true
				return
			}
		}(file)
	}

	wg.Wait()

	if hasError {
		return utils.ErrProcessingFailed
	}

	return nil
}
