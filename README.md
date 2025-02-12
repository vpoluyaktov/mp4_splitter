# MP4 Splitter

A command-line tool to split M4B audiobooks into individual chapter files while preserving metadata and audio quality. Perfect for organizing your audiobook collection or creating smaller, more manageable audio files.

## Features

- Split M4B audiobooks by chapters
- Process multiple files in parallel with configurable worker threads (parallel processing at file level)
- Optional size-based processing: skip splitting for small audiobooks
- Preserve original audio quality (no re-encoding)
- Maintain chapter titles and metadata
- Organize output files in a clean directory structure
- Fast processing using FFmpeg's stream copy
- Flexible logging with support for text and JSON formats
- Configurable retry mechanism for FFmpeg operations
- Progress tracking and detailed operation logging

## Prerequisites

Before using MP4 Splitter, ensure you have the following installed:

- FFmpeg (for audio processing)
- FFprobe (usually comes with FFmpeg)

### Installing Prerequisites

#### Ubuntu/Debian
```bash
sudo apt-get update
sudo apt-get install ffmpeg
```

#### macOS (using Homebrew)
```bash
brew install ffmpeg
```

#### Windows
Download the FFmpeg build from [FFmpeg's official website](https://ffmpeg.org/download.html) and add it to your system PATH.

## Installation

### Option 1: Download Binary (Recommended)

1. Go to the [Releases](https://github.com/vpoluyaktov/mp4_splitter/releases) page
2. Download the latest release for your platform:
   - `mp4_splitter_linux_amd64` for Linux
   - `mp4_splitter_darwin_amd64` for macOS
   - `mp4_splitter_windows_amd64.exe` for Windows
3. Make the file executable (Linux/macOS):
   ```bash
   chmod +x mp4_splitter_*
   ```

### Option 2: Build from Source

1. Clone the repository:
   ```bash
   git clone https://github.com/vpoluyaktov/mp4_splitter.git
   cd mp4_splitter
   ```

2. Build the binary:
   ```bash
   go build
   ```

## Usage

### Command Line Arguments

The tool accepts one or more M4B files as input arguments:
```bash
mp4_splitter [files...] [flags]
```

### Available Options

```bash
# Required flags:
-o, --output-dir string      Output directory for split files

# Processing options:
-w, --workers int            Number of worker threads for parallel processing (default 1)
                             Note: worker threads are only effective when processing multiple files.
                             Single files are always processed sequentially.
-s, --size int              Size threshold in MB (default 0)
                             If set, files smaller than this size will not be split into chapters.
                             Instead, they will be copied to the output directory as-is.
                             Set to 0 to always split files regardless of size.
-r, --retry-attempts int     Number of retry attempts for FFmpeg operations (default 3)
-d, --retry-delay duration   Delay between retry attempts (default 1s)

# Logging options:
-l, --log-level string       Log level (debug, info, warn, error) (default "info")
-f, --log-format string      Log format (json, text) (default "text")

# Help:
-h, --help                   Show help message
```

### Available Flags

| Flag | Short | Default | Description |
|------|--------|---------|-------------|
| `--output-dir` | `-o` | | Output directory for split files (required) |
| `--log-level` | `-l` | `info` | Log level (debug, info, warn, error) |
| `--log-format` | `-f` | `text` | Log format (json, text) |
| `--workers` | `-w` | `1` | Number of worker threads for parallel processing |
| `--retry-attempts` | `-r` | `3` | Number of retry attempts for FFmpeg operations |
| `--retry-delay` | `-d` | `1s` | Delay between retry attempts |
| `--size` | `-s` | `0` | Size threshold (e.g., 500MB, 1.5GB). Files smaller than this won't be split |

### Log Levels

- `debug`: Detailed information for debugging
- `info`: General operational information
- `warn`: Warning messages for potential issues
- `error`: Error messages for operation failures

### Log Formats

- `text`: Human-readable format (default)
  ```
  [2025-02-12T10:01:18-08:00] INFO: Processing file book1.m4b
  ```

- `json`: Machine-parseable format
  ```json
  {"time":"2025-02-12T10:01:18-08:00","level":"INFO","message":"Processing file book1.m4b"}
  ```

### Operation Flow

When processing files, the tool will:
1. Verify FFmpeg compatibility
2. Extract chapter information from each audiobook
3. Create output directory structure
4. Split audiobooks into chapters in parallel (based on worker count)
5. Preserve metadata and naming conventions

### Examples

1. Basic usage with default options:
   ```bash
   # Split a single audiobook using text logging (default)
   mp4_splitter "Sherlock Holmes.m4b" -o output/
   ```

2. Process multiple files with parallel workers:
   ```bash
   # Split multiple audiobooks using 4 worker threads (each worker processes one file)
   mp4_splitter "book1.m4b" "book2.m4b" "book3.m4b" "book4.m4b" -o output/ -w 4
   ```
   Note: The worker threads option (-w) only affects processing when multiple files are specified.
   Each worker processes one complete file at a time. If you specify only one file, it will be
   processed sequentially regardless of the number of workers specified.

3. Process based on file size:
   ```bash
   # Don't split files smaller than 100MB (case-insensitive units)
   mp4_splitter "small_book.m4b" "large_book.m4b" -o output/ --size 100MB
   mp4_splitter "small_book.m4b" "large_book.m4b" -o output/ --size 100mb
   mp4_splitter "small_book.m4b" "large_book.m4b" -o output/ --size 1.5gb
   ```
   Supported size units (case-insensitive):
   - B or b (bytes)
   - KB or kb (kilobytes)
   - MB or mb (megabytes)
   - GB or gb (gigabytes)
   - TB or tb (terabytes)
   In this example:
   - If a book is smaller than 100MB, it will be copied to the output directory as-is
   - If a book is 100MB or larger, it will be split into chapters

4. Debug mode with JSON logging:
   ```bash
   # Use JSON format with debug level and 3 retry attempts
   mp4_splitter "audiobook.m4b" -o output/ \
     --log-format json \
     --log-level debug \
     --retry-attempts 3 \
     --retry-delay 2s
   ```

### Output Structure

The tool creates an organized directory structure:
```
Arthur Conan Doyle/
└── Sherlock Holmes/
    ├── 0001: A Study in Scarlet.m4b
    ├── 0002: The Sign of the Four.m4b
    └── 0003: The Hound of the Baskervilles.m4b
```

## Contributing

Contributions are welcome! Here's how you can help:

1. Fork the repository
2. Create a feature branch:
   ```bash
   git checkout -b feature/my-new-feature
   ```
3. Make your changes and commit:
   ```bash
   git commit -am 'Add some feature'
   ```
4. Push to the branch:
   ```bash
   git push origin feature/my-new-feature
   ```
5. Create a Pull Request

### Development Setup

1. Install Go 1.18 or later
2. Clone your fork:
   ```bash
   git clone https://github.com/YOUR_USERNAME/mp4_splitter.git
   ```
3. Install dependencies:
   ```bash
   go mod download
   ```
4. Run tests:
   ```bash
   # Run all tests
   go test ./...

   # Run tests with verbose output
   go test ./... -v

   # Run tests for a specific package
   go test ./pkg/logger
   go test ./pkg/utils

   # Run tests with coverage report
   go test ./... -cover

   # Generate HTML coverage report
   go test ./... -coverprofile=coverage.out
   go tool cover -html=coverage.out
   ```

### Code Style

- Follow standard Go code style and conventions
- Add tests for new features
- Update documentation as needed
- Use meaningful commit messages

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## Acknowledgments

- FFmpeg for audio processing capabilities
- The Go community for excellent libraries and tools