package logger

import (
	"encoding/json"
	"fmt"
	"io"
	"time"
)

// Level represents logging levels.
type Level int

const (
	// Debug level for detailed information.
	Debug Level = iota
	// Info level for general information.
	Info
	// Warn level for warning messages.
	Warn
	// Error level for error messages.
	Error
)

// StructuredLogger implements structured logging with levels.
type StructuredLogger struct {
	writer io.Writer
	level  Level
}

// LogEntry represents a structured log entry.
type LogEntry struct {
	Fields  interface{} `json:"fields,omitempty"`
	Time    time.Time   `json:"time"`
	Level   string      `json:"level"`
	Message string      `json:"message"`
}

// NewStructuredLogger creates a new StructuredLogger.
func NewStructuredLogger(writer io.Writer, level Level) *StructuredLogger {
	return &StructuredLogger{
		writer: writer,
		level:  level,
	}
}

func (l *StructuredLogger) log(level Level, msg string, fields interface{}) {
	if level < l.level {
		return
	}

	entry := LogEntry{
		Time:    time.Now(),
		Level:   level.String(),
		Message: msg,
		Fields:  fields,
	}

	data, err := json.Marshal(entry)
	if err != nil {
		fmt.Fprintf(l.writer, "error marshaling log entry: %v\n", err)
		return
	}

	fmt.Fprintln(l.writer, string(data))
}

// Debug logs a debug message.
func (l *StructuredLogger) Debug(msg string, fields interface{}) {
	l.log(Debug, msg, fields)
}

// Info logs an info message.
func (l *StructuredLogger) Info(msg string, fields interface{}) {
	l.log(Info, msg, fields)
}

// Warn logs a warning message.
func (l *StructuredLogger) Warn(msg string, fields interface{}) {
	l.log(Warn, msg, fields)
}

// Error logs an error message.
func (l *StructuredLogger) Error(msg string, fields interface{}) {
	l.log(Error, msg, fields)
}

// Printf implements the Logger interface.
func (l *StructuredLogger) Printf(format string, v ...interface{}) {
	l.Info(fmt.Sprintf(format, v...), nil)
}

// String returns the string representation of a log level.
func (l Level) String() string {
	switch l {
	case Debug:
		return "DEBUG"
	case Info:
		return "INFO"
	case Warn:
		return "WARN"
	case Error:
		return "ERROR"
	default:
		return fmt.Sprintf("UNKNOWN(%d)", l)
	}
}
