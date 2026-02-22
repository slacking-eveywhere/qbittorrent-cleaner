package logger

import (
	"log"
	"os"
)

// Logger provides structured logging with different severity levels.
// It supports Debug, Info, Warn, and Error levels with timestamped output.
type Logger struct {
	debugLogger *log.Logger
	infoLogger  *log.Logger
	warnLogger  *log.Logger
	errorLogger *log.Logger
	debugMode   bool
}

// New creates and returns a new Logger instance.
// If debugMode is true, Debug level logs will be printed to stdout.
// Info and Warn logs are written to stdout, Error logs to stderr.
func New(debugMode bool) *Logger {
	return &Logger{
		debugLogger: log.New(os.Stdout, "[DEBUG] ", log.Ldate|log.Ltime),
		infoLogger:  log.New(os.Stdout, "[INFO] ", log.Ldate|log.Ltime),
		warnLogger:  log.New(os.Stdout, "[WARN] ", log.Ldate|log.Ltime),
		errorLogger: log.New(os.Stderr, "[ERROR] ", log.Ldate|log.Ltime),
		debugMode:   debugMode,
	}
}

// Debug logs a debug message with printf-style formatting.
// Debug messages are only printed when the logger is in debug mode.
func (l *Logger) Debug(format string, v ...any) {
	if l.debugMode {
		l.debugLogger.Printf(format, v...)
	}
}

// Info logs an informational message with printf-style formatting.
// Info messages are always printed to stdout.
func (l *Logger) Info(format string, v ...any) {
	l.infoLogger.Printf(format, v...)
}

// Warn logs a warning message with printf-style formatting.
// Warning messages are printed to stdout.
func (l *Logger) Warn(format string, v ...any) {
	l.warnLogger.Printf(format, v...)
}

// Error logs an error message with printf-style formatting.
// Error messages are printed to stderr.
func (l *Logger) Error(format string, v ...any) {
	l.errorLogger.Printf(format, v...)
}
