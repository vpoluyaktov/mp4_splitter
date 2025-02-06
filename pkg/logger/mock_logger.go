package logger

import "fmt"

// MockLogger is a mock implementation of the Logger interface for testing.
type MockLogger struct {
	Messages []string
}

// NewMockLogger creates a new MockLogger instance.
func NewMockLogger() *MockLogger {
	return &MockLogger{
		Messages: make([]string, 0),
	}
}

// Printf implements the Logger interface.
func (l *MockLogger) Printf(format string, v ...interface{}) {
	l.Messages = append(l.Messages, fmt.Sprintf(format, v...))
}
