package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/spf13/viper"
)

// Config represents the application configuration
type Config struct {
	Server    ServerConfig    `mapstructure:"server"`
	Database  DatabaseConfig  `mapstructure:"database"`
	Logger    LoggerConfig    `mapstructure:"logger"`
	JWT       JWTConfig       `mapstructure:"jwt"`
	Messaging MessagingConfig `mapstructure:"messaging"`
}

// ServerConfig holds server-related configuration
type ServerConfig struct {
	Port         int    `mapstructure:"port"`
	Host         string `mapstructure:"host"`
	ReadTimeout  int    `mapstructure:"read_timeout"`  // in seconds
	WriteTimeout int    `mapstructure:"write_timeout"` // in seconds
	CORS         CORSConfig
}

// CORSConfig holds CORS configuration
type CORSConfig struct {
	AllowedOrigins []string `mapstructure:"allowed_origins"`
	AllowedMethods []string `mapstructure:"allowed_methods"`
	AllowedHeaders []string `mapstructure:"allowed_headers"`
}

// DatabaseConfig holds database configuration
type DatabaseConfig struct {
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	Name     string `mapstructure:"name"`
	User     string `mapstructure:"user"`
	Password string `mapstructure:"password"`
	SSLMode  string `mapstructure:"sslmode"`
	URL      string `mapstructure:"url"`
	Type     string `mapstructure:"type"` // postgres, mysql, sqlite, etc.
}

// LoggerConfig holds logger configuration
type LoggerConfig struct {
	Level      string `mapstructure:"level"`
	Format     string `mapstructure:"format"` // json or text
	OutputPath string `mapstructure:"output_path"`
}

// JWTConfig holds JWT configuration
type JWTConfig struct {
	Secret           string `mapstructure:"secret"`
	ExpirationHours  int    `mapstructure:"expiration_hours"`
	RefreshSecret          string `mapstructure:"refresh_secret"`
	RefreshExpirationHours int    `mapstructure:"refresh_expiration_hours"`
}

// MessagingConfig holds messaging configuration
type MessagingConfig struct {
	RabbitMQ RabbitMQConfig `mapstructure:"rabbitmq"`
	Kafka    KafkaConfig    `mapstructure:"kafka"`
}

// RabbitMQConfig holds RabbitMQ configuration
type RabbitMQConfig struct {
	URL string `mapstructure:"url"`
}

// KafkaConfig holds Kafka configuration
type KafkaConfig struct {
	Brokers []string `mapstructure:"brokers"`
	GroupID string   `mapstructure:"group_id"`
}

// LoadConfig loads configuration from file and environment variables
func LoadConfig(configPath string) (*Config, error) {
	viper.SetConfigName("config") // name of config file (without extension)
	viper.SetConfigType("yaml")   // or viper.SetConfigType("YAML") or viper.SetConfigType("JSON")
	
	if configPath != "" {
		viper.AddConfigPath(configPath)
	} else {
		viper.AddConfigPath(".")
		viper.AddConfigPath("./config")
		viper.AddConfigPath("/etc/app/")
	}
	
	// Automatically override values from environment variables
	viper.AutomaticEnv()
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	
	// Set default values
	setDefaults()
	
	// Read configuration file
	err := viper.ReadInConfig()
	if err != nil {
		fmt.Printf("Warning: Could not read config file: %v\n", err)
	}
	
	// Unmarshal configuration
	var cfg Config
	err = viper.Unmarshal(&cfg)
	if err != nil {
		return nil, fmt.Errorf("error unmarshaling config: %w", err)
	}
	
	// Override with environment variables if they exist
	overrideWithEnvVars(&cfg)
	
	return &cfg, nil
}

// setDefaults sets default configuration values
func setDefaults() {
	// Server defaults
	viper.SetDefault("server.port", 8080)
	viper.SetDefault("server.host", "localhost")
	viper.SetDefault("server.read_timeout", 30)
	viper.SetDefault("server.write_timeout", 30)
	
	// Database defaults
	viper.SetDefault("database.type", "postgres")
	viper.SetDefault("database.host", "localhost")
	viper.SetDefault("database.port", 5432)
	viper.SetDefault("database.sslmode", "disable")
	
	// Logger defaults
	viper.SetDefault("logger.level", "info")
	viper.SetDefault("logger.format", "json")
	viper.SetDefault("logger.output_path", "stdout")
	
	// JWT defaults
	viper.SetDefault("jwt.expiration_hours", 24)
	viper.SetDefault("jwt.refresh_expiration_hours", 168) // 7 days

	// Messaging defaults
	viper.SetDefault("messaging.rabbitmq.url", "amqp://guest:guest@localhost:5672/")
	viper.SetDefault("messaging.kafka.brokers", []string{"localhost:9092"})
	viper.SetDefault("messaging.kafka.group_id", "default-group")
}

// overrideWithEnvVars overrides config values with environment variables
func overrideWithEnvVars(cfg *Config) {
	// Server
	if port := getEnvAsInt("SERVER_PORT", cfg.Server.Port); port != 0 {
		cfg.Server.Port = port
	}
	if host := os.Getenv("SERVER_HOST"); host != "" {
		cfg.Server.Host = host
	}
	if readTimeout := getEnvAsInt("SERVER_READ_TIMEOUT", cfg.Server.ReadTimeout); readTimeout != 0 {
		cfg.Server.ReadTimeout = readTimeout
	}
	if writeTimeout := getEnvAsInt("SERVER_WRITE_TIMEOUT", cfg.Server.WriteTimeout); writeTimeout != 0 {
		cfg.Server.WriteTimeout = writeTimeout
	}
	
	// Database
	if dbHost := os.Getenv("DB_HOST"); dbHost != "" {
		cfg.Database.Host = dbHost
	}
	if dbPort := getEnvAsInt("DB_PORT", cfg.Database.Port); dbPort != 0 {
		cfg.Database.Port = dbPort
	}
	if dbName := os.Getenv("DB_NAME"); dbName != "" {
		cfg.Database.Name = dbName
	}
	if dbUser := os.Getenv("DB_USER"); dbUser != "" {
		cfg.Database.User = dbUser
	}
	if dbPassword := os.Getenv("DB_PASSWORD"); dbPassword != "" {
		cfg.Database.Password = dbPassword
	}
	if dbURL := os.Getenv("DB_URL"); dbURL != "" {
		cfg.Database.URL = dbURL
	}
	if dbType := os.Getenv("DB_TYPE"); dbType != "" {
		cfg.Database.Type = dbType
	}
	if sslMode := os.Getenv("DB_SSL_MODE"); sslMode != "" {
		cfg.Database.SSLMode = sslMode
	}
	
	// Logger
	if logLevel := os.Getenv("LOG_LEVEL"); logLevel != "" {
		cfg.Logger.Level = logLevel
	}
	if logFormat := os.Getenv("LOG_FORMAT"); logFormat != "" {
		cfg.Logger.Format = logFormat
	}
	if outputPath := os.Getenv("LOG_OUTPUT_PATH"); outputPath != "" {
		cfg.Logger.OutputPath = outputPath
	}
	
	// JWT
	if jwtSecret := os.Getenv("JWT_SECRET"); jwtSecret != "" {
		cfg.JWT.Secret = jwtSecret
	}
	if expHours := getEnvAsInt("JWT_EXPIRATION_HOURS", cfg.JWT.ExpirationHours); expHours != 0 {
		cfg.JWT.ExpirationHours = expHours
	}
	if refreshSecret := os.Getenv("JWT_REFRESH_SECRET"); refreshSecret != "" {
		cfg.JWT.RefreshSecret = refreshSecret
	}
	if refreshExpHours := getEnvAsInt("JWT_REFRESH_EXPIRATION_HOURS", cfg.JWT.RefreshExpirationHours); refreshExpHours != 0 {
		cfg.JWT.RefreshExpirationHours = refreshExpHours
	}

	// Messaging
	if rmqURL := os.Getenv("RABBITMQ_URL"); rmqURL != "" {
		cfg.Messaging.RabbitMQ.URL = rmqURL
	}
	if kafkaBrokers := os.Getenv("KAFKA_BROKERS"); kafkaBrokers != "" {
		cfg.Messaging.Kafka.Brokers = strings.Split(kafkaBrokers, ",")
	}
	if kafkaGroupID := os.Getenv("KAFKA_GROUP_ID"); kafkaGroupID != "" {
		cfg.Messaging.Kafka.GroupID = kafkaGroupID
	}
}

// getEnvAsInt retrieves an environment variable as an integer
func getEnvAsInt(key string, defaultValue int) int {
	valueStr := os.Getenv(key)
	if valueStr == "" {
		return defaultValue
	}
	
	value, err := strconv.Atoi(valueStr)
	if err != nil {
		return defaultValue
	}
	
	return value
}

// GetConfigValue returns a configuration value by key
func GetConfigValue(key string) interface{} {
	return viper.Get(key)
}

// SetConfigValue sets a configuration value by key
func SetConfigValue(key string, value interface{}) {
	viper.Set(key, value)
}