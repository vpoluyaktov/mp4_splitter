package logger

import (
	"fmt"
	"io"
	"time"
)

// PlainTextLogger implements plain text logging with levels.
type PlainTextLogger struct {
	writer io.Writer
	level  Level
}

// NewPlainTextLogger creates a new PlainTextLogger.
func NewPlainTextLogger(writer io.Writer, level Level) *PlainTextLogger {
	return &PlainTextLogger{
		writer: writer,
		level:  level,
	}
}

func (l *PlainTextLogger) log(level Level, msg string, fields interface{}) {
	if level < l.level {
		return
	}

	fmt.Fprintf(l.writer, "[%s] %s: %s",
		time.Now().Format(time.RFC3339),
		level.String(),
		msg,
	)

	if fields != nil {
		fmt.Fprintf(l.writer, " %+v", fields)
	}
	fmt.Fprintln(l.writer)
}

// Debug logs a debug message.
func (l *PlainTextLogger) Debug(msg string, fields interface{}) {
	l.log(Debug, msg, fields)
}

// Info logs an info message.
func (l *PlainTextLogger) Info(msg string, fields interface{}) {
	l.log(Info, msg, fields)
}

// Warn logs a warning message.
func (l *PlainTextLogger) Warn(msg string, fields interface{}) {
	l.log(Warn, msg, fields)
}

// Error logs an error message.
func (l *PlainTextLogger) Error(msg string, fields interface{}) {
	l.log(Error, msg, fields)
}

// Printf implements the Logger interface.
func (l *PlainTextLogger) Printf(format string, v ...interface{}) {
	l.Info(fmt.Sprintf(format, v...), nil)
}
