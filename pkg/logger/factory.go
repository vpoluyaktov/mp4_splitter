package logger

import "io"

// Format represents the logging format.
type Format string

const (
	// FormatJSON outputs logs in JSON format.
	FormatJSON Format = "json"
	// FormatText outputs logs in plain text format.
	FormatText Format = "text"
)

// NewLogger creates a new logger with the specified format and level.
func NewLogger(writer io.Writer, level Level, format Format) Logger {
	switch format {
	case FormatText:
		return NewPlainTextLogger(writer, level)
	case FormatJSON:
		return NewStructuredLogger(writer, level)
	default:
		return NewPlainTextLogger(writer, level) // default to text format
	}
}
