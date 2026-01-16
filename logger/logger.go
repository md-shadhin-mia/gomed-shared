package logger

import (
	"io"
	"os"
	"time"

	"github.com/sirupsen/logrus"
	"gopkg.in/natefinch/lumberjack.v2"
)

// Logger wraps logrus logger with custom configuration
type Logger struct {
	*logrus.Logger
}

// Field represents a key-value pair for structured logging
type Field struct {
	Key   string
	Value interface{}
}

// NewLogger creates a new logger instance with the provided configuration
func NewLogger(level string, format string, outputPath string) (*Logger, error) {
	logger := logrus.New()

	// Set log level
	logLevel, err := logrus.ParseLevel(level)
	if err != nil {
		logLevel = logrus.InfoLevel
	}
	logger.SetLevel(logLevel)

	// Set formatter
	switch format {
	case "json":
		logger.SetFormatter(&logrus.JSONFormatter{
			TimestampFormat: time.RFC3339,
		})
	default:
		logger.SetFormatter(&logrus.TextFormatter{
			TimestampFormat: time.RFC3339,
			FullTimestamp:   true,
		})
	}

	// Set output
	var writer io.Writer
	if outputPath == "stdout" || outputPath == "" {
		writer = os.Stdout
	} else if outputPath == "stderr" {
		writer = os.Stderr
	} else {
		// Use lumberjack for file rotation
		writer = &lumberjack.Logger{
			Filename:   outputPath,
			MaxSize:    100, // megabytes
			MaxBackups: 3,
			MaxAge:     28, // days
			Compress:   true,
		}
	}
	logger.SetOutput(writer)

	return &Logger{logger}, nil
}

// WithFields adds fields to the logger
func (l *Logger) WithFields(fields ...Field) *logrus.Entry {
	fieldMap := make(map[string]interface{})
	for _, f := range fields {
		fieldMap[f.Key] = f.Value
	}
	return l.Logger.WithFields(fieldMap)
}

// WithField adds a single field to the logger
func (l *Logger) WithField(key string, value interface{}) *logrus.Entry {
	return l.Logger.WithField(key, value)
}

// WithError adds an error field to the logger
func (l *Logger) WithError(err error) *logrus.Entry {
	return l.Logger.WithError(err)
}

// Info logs an info message
func (l *Logger) Info(msg string, fields ...Field) {
	if len(fields) > 0 {
		l.WithFields(fields...).Info(msg)
	} else {
		l.Logger.Info(msg)
	}
}

// Warn logs a warning message
func (l *Logger) Warn(msg string, fields ...Field) {
	if len(fields) > 0 {
		l.WithFields(fields...).Warn(msg)
	} else {
		l.Logger.Warn(msg)
	}
}

// Error logs an error message
func (l *Logger) Error(msg string, fields ...Field) {
	if len(fields) > 0 {
		l.WithFields(fields...).Error(msg)
	} else {
		l.Logger.Error(msg)
	}
}

// Debug logs a debug message
func (l *Logger) Debug(msg string, fields ...Field) {
	if len(fields) > 0 {
		l.WithFields(fields...).Debug(msg)
	} else {
		l.Logger.Debug(msg)
	}
}

// Fatal logs a fatal message and exits
func (l *Logger) Fatal(msg string, fields ...Field) {
	if len(fields) > 0 {
		l.WithFields(fields...).Fatal(msg)
	} else {
		l.Logger.Fatal(msg)
	}
}

// Panic logs a panic message and panics
func (l *Logger) Panic(msg string, fields ...Field) {
	if len(fields) > 0 {
		l.WithFields(fields...).Panic(msg)
	} else {
		l.Logger.Panic(msg)
	}
}

// LogRequest logs incoming HTTP requests
func (l *Logger) LogRequest(method, url, userAgent string, statusCode int, duration time.Duration, userID string) {
	l.WithFields(
		Field{Key: "method", Value: method},
		Field{Key: "url", Value: url},
		Field{Key: "user_agent", Value: userAgent},
		Field{Key: "status_code", Value: statusCode},
		Field{Key: "duration_ms", Value: duration.Milliseconds()},
		Field{Key: "user_id", Value: userID},
	).Info("HTTP Request")
}

// LogEvent logs a custom event with fields
func (l *Logger) LogEvent(event string, fields ...Field) {
	fields = append(fields, Field{Key: "event", Value: event})
	l.WithFields(fields...).Info("Event logged")
}

// LogErrorWithFields logs an error with additional context fields
func (l *Logger) LogErrorWithFields(err error, msg string, fields ...Field) {
	logEntry := l.WithError(err)
	if len(fields) > 0 {
		fieldMap := make(map[string]interface{})
		for _, f := range fields {
			fieldMap[f.Key] = f.Value
		}
		logEntry = logEntry.WithFields(fieldMap)
	}
	logEntry.Error(msg)
}

// Global logger instance
var globalLogger *Logger

// InitGlobalLogger initializes the global logger
func InitGlobalLogger(level string, format string, outputPath string) error {
	logger, err := NewLogger(level, format, outputPath)
	if err != nil {
		return err
	}
	globalLogger = logger
	return nil
}

// GetLogger returns the global logger instance
func GetLogger() *Logger {
	if globalLogger == nil {
		// Initialize with default values if not already initialized
		InitGlobalLogger("info", "json", "stdout")
	}
	return globalLogger
}

// Convenience functions that use the global logger
func Info(msg string, fields ...Field) {
	GetLogger().Info(msg, fields...)
}

func Warn(msg string, fields ...Field) {
	GetLogger().Warn(msg, fields...)
}

func Error(msg string, fields ...Field) {
	GetLogger().Error(msg, fields...)
}

func Debug(msg string, fields ...Field) {
	GetLogger().Debug(msg, fields...)
}

func Fatal(msg string, fields ...Field) {
	GetLogger().Fatal(msg, fields...)
}

func Panic(msg string, fields ...Field) {
	GetLogger().Panic(msg, fields...)
}

func LogRequest(method, url, userAgent string, statusCode int, duration time.Duration, userID string) {
	GetLogger().LogRequest(method, url, userAgent, statusCode, duration, userID)
}

func LogEvent(event string, fields ...Field) {
	GetLogger().LogEvent(event, fields...)
}

func LogErrorWithFields(err error, msg string, fields ...Field) {
	GetLogger().LogErrorWithFields(err, msg, fields...)
}