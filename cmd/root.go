// Package cmd provides the command line interface
package cmd

import (
	"context"
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/spf13/cobra"
	"mp4_splitter/pkg/ffmpeg"
	"mp4_splitter/pkg/logger"
	"mp4_splitter/pkg/splitter"
	"mp4_splitter/pkg/utils"
)

var (
	// Global flags
	outputDir      string
	logLevel       string
	logFormat      string
	workers        int
	retryAttempts  int
	retryDelay     time.Duration
	sizeThreshold  string // human readable format like "500MB", "1.5GB"
	parsedSize    int64  // parsed size in bytes
)

// rootCmd represents the base command
var rootCmd = &cobra.Command{
	Use:   "mp4_splitter [files...]",
	Short: "Split M4B audiobooks into chapters",
	Long: `A command line tool to split M4B audiobooks into individual chapter files
while preserving metadata and audio quality.

Example:
  mp4_splitter audiobook.m4b -o ./output -w 4
  mp4_splitter book1.m4b book2.m4b -o ./output`,
	RunE:  handleSplit,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		// Setup FFmpeg service and verify compatibility
		ffmpegSvc := ffmpeg.NewService(retryAttempts, retryDelay)
		if err := ffmpegSvc.CheckVersion(cmd.Context()); err != nil {
			return fmt.Errorf("FFmpeg compatibility check failed: %w", err)
		}
		return nil
	},
}

// Execute adds all child commands to the root command and sets flags appropriately
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func init() {
	// Global flags
	rootCmd.PersistentFlags().StringVarP(&outputDir, "output-dir", "o", "", "Output directory for split files")
	rootCmd.PersistentFlags().StringVarP(&logLevel, "log-level", "l", "info", "Log level (debug, info, warn, error)")
	rootCmd.PersistentFlags().StringVarP(&logFormat, "log-format", "f", "text", "Log format (json, text)")
	rootCmd.PersistentFlags().IntVarP(&workers, "workers", "w", 1, "Number of worker threads for parallel processing (only effective when processing multiple files)")
	rootCmd.PersistentFlags().IntVarP(&retryAttempts, "retry-attempts", "r", 3, "Number of retry attempts for FFmpeg operations")
	rootCmd.PersistentFlags().DurationVarP(&retryDelay, "retry-delay", "d", time.Second, "Delay between retry attempts")
	rootCmd.PersistentFlags().StringVarP(&sizeThreshold, "size", "s", "0", "Size threshold (e.g., 500MB, 1.5GB). Files smaller than this will not be split into chapters (0means always split)")
}

func parseLogLevel(level string) logger.Level {
	switch level {
	case "debug":
		return logger.Debug
	case "info":
		return logger.Info
	case "warn":
		return logger.Warn
	case "error":
		return logger.Error
	default:
		return logger.Info
	}
}

func handleSplit(cmd *cobra.Command, args []string) error {
	// Parse size threshold
	var err error
	if sizeThreshold != "0" {
		parsedSize, err = utils.ParseFileSize(sizeThreshold)
		if err != nil {
			return fmt.Errorf("invalid size threshold: %w", err)
		}
	}
	if len(args) == 0 {
		return cmd.Help()
	}

	if outputDir == "" {
		return fmt.Errorf("output directory is required")
	}

	// Create output directory if it doesn't exist
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	// Initialize logger
	loggerLevel := parseLogLevel(logLevel)
	loggerFormat := logger.Format(logFormat)
	log := logger.NewLogger(os.Stdout, loggerLevel, loggerFormat)

	// Initialize ffmpeg service
	ffmpegSvc := ffmpeg.NewService(3, time.Second)

	// Process files in parallel
	jobs := make(chan string, len(args))
	results := make(chan error, len(args))
	var wg sync.WaitGroup

	processFile := func(ctx context.Context, s *splitter.AudiobookSplitter) error {
		// Extract metadata
		audiobook, err := ffmpegSvc.GetMetadata(ctx, s.InputFile())
		if err != nil {
			return fmt.Errorf("failed to extract metadata: %w", err)
		}

		// Set audiobook metadata
		s.SetAudiobook(audiobook)

		// Prepare output directory
		if err := s.PrepareOutputDirectory(); err != nil {
			return fmt.Errorf("failed to prepare output directory: %w", err)
		}

		// Split the file
		if err := s.Split(ctx, ffmpegSvc); err != nil {
			return fmt.Errorf("failed to split file: %w", err)
		}

		return nil
	}

	// Start worker pool
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for inputFile := range jobs {
				ctx := context.Background() // TODO: Add proper context handling

				spltr, err := splitter.New(inputFile, log, outputDir, parsedSize)
				if err != nil {
					results <- fmt.Errorf("failed to create splitter for %s: %w", inputFile, err)
					continue
				}

				if err := processFile(ctx, spltr); err != nil {
					results <- fmt.Errorf("failed to process %s: %w", inputFile, err)
					continue
				}

				results <- nil
			}
		}()
	}

	// Send jobs to workers
	for _, inputFile := range args {
		jobs <- inputFile
	}
	close(jobs)

	// Wait for all workers to finish
	wg.Wait()
	close(results)

	// Check for errors
	var hasError bool
	for err := range results {
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			hasError = true
		}
	}

	if hasError {
		return fmt.Errorf("one or more files failed to process")
	}

	return nil
}
