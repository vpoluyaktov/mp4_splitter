// Package main provides the entry point for the mp4_splitter application.
package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/vpoluyaktov/mp4_splitter/pkg/logger"
	"github.com/vpoluyaktov/mp4_splitter/pkg/splitter"
)

func main() {
	// Parse command line arguments
	fileName := flag.String("file", "", "Name of the audiobook file to split")
	// Add an alias for --file
	flag.StringVar(fileName, "f", "", "Name of the audiobook file to split (shorthand)")
	flag.Parse()

	if *fileName == "" {
		fmt.Println("Usage: mp4_splitter --file <file_name> (or -f <file_name>)")
		os.Exit(1)
	}

	// Create a logger
	stdLogger := log.New(os.Stdout, "", log.LstdFlags)
	appLogger := logger.NewDefaultLogger(stdLogger)

	// Create a new splitter instance
	splitterInst, err := splitter.New(*fileName, appLogger)
	if err != nil {
		stdLogger.Fatalf("Failed to create splitter: %v\n", err)
	}

	// Load audiobook metadata
	if err := splitterInst.LoadMetadata(); err != nil {
		stdLogger.Fatalf("Failed to load metadata: %v\n", err)
	}

	// Prepare output directory
	if err := splitterInst.PrepareOutputDirectory(); err != nil {
		stdLogger.Fatalf("Failed to prepare output directory: %v\n", err)
	}

	// Split the audiobook
	if err := splitterInst.Split(); err != nil {
		stdLogger.Fatalf("Failed to split audiobook: %v\n", err)
	}

	stdLogger.Println("Successfully split audiobook into chapters")
}
