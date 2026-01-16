package config

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLoadConfig(t *testing.T) {
	// Test loading config from file
	cfg, err := LoadConfig("./")
	assert.NoError(t, err)
	assert.NotNil(t, cfg)
	assert.Equal(t, 8080, cfg.Server.Port)
	assert.Equal(t, "localhost", cfg.Server.Host)
	assert.Equal(t, "postgres", cfg.Database.Type)
}

func TestLoadConfigWithEnvOverride(t *testing.T) {
	// Set environment variables to override config
	os.Setenv("SERVER_PORT", "9090")
	os.Setenv("DB_HOST", "test-db-host")
	defer func() {
		os.Unsetenv("SERVER_PORT")
		os.Unsetenv("DB_HOST")
	}()

	cfg, err := LoadConfig("./")
	assert.NoError(t, err)
	assert.Equal(t, 9090, cfg.Server.Port)
	assert.Equal(t, "test-db-host", cfg.Database.Host)
}

func TestGetSetConfigValue(t *testing.T) {
	SetConfigValue("test.key", "test_value")
	value := GetConfigValue("test.key")
	assert.Equal(t, "test_value", value)
}

func TestConfigDefaults(t *testing.T) {
	// Test that defaults are properly set even without config file
	os.Unsetenv("SERVER_PORT") // Make sure this env var is not set
	
	cfg, err := LoadConfig("/nonexistent/path")
	assert.NoError(t, err)
	assert.Equal(t, 8080, cfg.Server.Port) // Default value
	assert.Equal(t, "postgres", cfg.Database.Type) // Default value
	assert.Equal(t, "info", cfg.Logger.Level) // Default value
	assert.Equal(t, "amqp://guest:guest@localhost:5672/", cfg.Messaging.RabbitMQ.URL) // Default value
}