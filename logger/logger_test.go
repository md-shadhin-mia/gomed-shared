package logger

import (
	"errors"
	"testing"
	"time"

	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"
)

func TestNewLogger(t *testing.T) {
	logger, err := NewLogger("debug", "json", "stdout")
	assert.NoError(t, err)
	assert.NotNil(t, logger)
	_, ok := logger.Formatter.(*logrus.JSONFormatter)
	assert.True(t, ok)
}

func TestLoggerWithFields(t *testing.T) {
	logger, err := NewLogger("info", "text", "stdout")
	assert.NoError(t, err)

	entry := logger.WithFields(Field{Key: "test_key", Value: "test_value"})
	assert.NotNil(t, entry)
}

func TestLoggerWithField(t *testing.T) {
	logger, err := NewLogger("info", "text", "stdout")
	assert.NoError(t, err)

	entry := logger.WithField("test_key", "test_value")
	assert.NotNil(t, entry)
}

func TestLoggerWithError(t *testing.T) {
	logger, err := NewLogger("info", "text", "stdout")
	assert.NoError(t, err)

	testErr := errors.New("test error")
	entry := logger.WithError(testErr)
	assert.NotNil(t, entry)
}

func TestLogLevels(t *testing.T) {
	logger, err := NewLogger("debug", "text", "stdout")
	assert.NoError(t, err)

	logger.Debug("Debug message")
	logger.Info("Info message")
	logger.Warn("Warn message")
	logger.Error("Error message")
	
	// Note: We can't easily test the output, but we can ensure the methods don't panic
}

func TestLogRequest(t *testing.T) {
	logger, err := NewLogger("info", "text", "stdout")
	assert.NoError(t, err)

	logger.LogRequest("GET", "/test", "test-agent", 200, 100*time.Millisecond, "user123")
	// Just verifying the method doesn't panic
}

func TestLogEvent(t *testing.T) {
	logger, err := NewLogger("info", "text", "stdout")
	assert.NoError(t, err)

	logger.LogEvent("test_event", Field{Key: "param", Value: "value"})
	// Just verifying the method doesn't panic
}

func TestLogErrorWithFields(t *testing.T) {
	logger, err := NewLogger("info", "text", "stdout")
	assert.NoError(t, err)

	testErr := errors.New("test error")
	logger.LogErrorWithFields(testErr, "Test error occurred", Field{Key: "context", Value: "test"})
	// Just verifying the method doesn't panic
}

func TestGlobalLogger(t *testing.T) {
	err := InitGlobalLogger("info", "json", "stdout")
	assert.NoError(t, err)

	logger := GetLogger()
	assert.NotNil(t, logger)

	// Test convenience functions
	Info("Test info message", Field{Key: "test", Value: "value"})
	Warn("Test warn message")
	Error("Test error message", Field{Key: "error_code", Value: 500})
	Debug("Test debug message")
}