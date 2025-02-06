package logger

import (
	"testing"
)

type mockStdLogger struct {
	lastFormat string
	lastArgs   []interface{}
}

func (m *mockStdLogger) Printf(format string, v ...interface{}) {
	m.lastFormat = format
	m.lastArgs = v
}

func TestDefaultLogger(t *testing.T) {
	mockStd := &mockStdLogger{}
	logger := NewDefaultLogger(mockStd)

	testCases := []struct {
		name     string
		format   string
		expected string
		args     []interface{}
	}{
		{
			name:     "simple message",
			format:   "test message",
			args:     []interface{}{},
			expected: "test message",
		},
		{
			name:     "formatted message",
			format:   "test %s %d",
			args:     []interface{}{"message", 42},
			expected: "test %s %d",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			logger.Printf(tc.format, tc.args...)
			if mockStd.lastFormat != tc.expected {
				t.Errorf("expected format %q, got %q", tc.expected, mockStd.lastFormat)
			}
			if len(mockStd.lastArgs) != len(tc.args) {
				t.Errorf("expected %d args, got %d", len(tc.args), len(mockStd.lastArgs))
			}
		})
	}
}

func TestMockLogger(t *testing.T) {
	logger := NewMockLogger()

	testCases := []struct {
		name     string
		format   string
		expected string
		args     []interface{}
	}{
		{
			name:     "simple message",
			format:   "test message",
			args:     []interface{}{},
			expected: "test message",
		},
		{
			name:     "formatted message",
			format:   "test %s %d",
			args:     []interface{}{"message", 42},
			expected: "test message 42",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			logger.Printf(tc.format, tc.args...)
			lastMsg := logger.Messages[len(logger.Messages)-1]
			if lastMsg != tc.expected {
				t.Errorf("expected message %q, got %q", tc.expected, lastMsg)
			}
		})
	}
}
