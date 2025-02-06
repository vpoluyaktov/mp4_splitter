# MP4 Splitter

A command-line tool to split M4B audiobooks into individual chapter files while preserving metadata and audio quality. Perfect for organizing your audiobook collection or creating smaller, more manageable audio files.

## Features

- Split M4B audiobooks by chapters
- Preserve original audio quality (no re-encoding)
- Maintain chapter titles and metadata
- Organize output files in a clean directory structure
- Fast processing using FFmpeg's stream copy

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

1. Basic usage:
   ```bash
   mp4_splitter -file "path/to/your/audiobook.m4b"
   ```

2. The tool will:
   - Extract chapter information from the audiobook
   - Create a directory structure based on artist and title
   - Split the audiobook into individual chapter files
   - Name files using chapter numbers and titles

### Example

```bash
mp4_splitter -file "Sherlock Holmes.m4b"
```

This will create a directory structure like:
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
   go test ./...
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