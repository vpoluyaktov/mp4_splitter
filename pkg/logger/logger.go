// Package logger provides logging functionality with different implementations.
package logger

// Logger is an interface for logging messages.
type Logger interface {
	Printf(format string, v ...interface{})
}

// DefaultLogger implements the Logger interface using standard log package.
type DefaultLogger struct {
	logger PrintfLogger
}

// PrintfLogger defines an interface for types that support Printf-style logging.
type PrintfLogger interface {
	Printf(format string, v ...interface{})
}

// NewDefaultLogger creates a new DefaultLogger instance.
func NewDefaultLogger(logger PrintfLogger) *DefaultLogger {
	return &DefaultLogger{
		logger: logger,
	}
}

// Printf implements the Logger interface.
func (l *DefaultLogger) Printf(format string, v ...interface{}) {
	l.logger.Printf(format, v...)
}
