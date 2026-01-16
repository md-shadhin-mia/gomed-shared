# gomed-shared

Common utilities and functions for microservices in Go. This module provides a comprehensive set of tools for building robust, scalable microservices.

## Features

- **Configuration Management**: Flexible configuration loading from files and environment variables
- **Logging**: Structured logging with multiple output formats and rotation
- **Error Handling**: Comprehensive error types and utilities for consistent error management
- **HTTP Helpers**: Client and server utilities with middleware for common operations
- **Database Utilities**: Connection management, migrations, and query helpers
- **Authentication/Authorization**: JWT-based auth with role-based access control
- **Monitoring & Metrics**: Prometheus integration with health checks
- **Messaging Interface**: Common interface for RabbitMQ and Kafka producers/consumers


## Installation

```bash
go get github.com/md-shadhin-mia/gomed-shared
```

## Usage

### Configuration Management

```go
package main

import (
    "fmt"
    "github.com/md-shadhin-mia/gomed-shared/config"
)

func main() {
    // Load configuration from file and environment variables
    cfg, err := config.LoadConfig("./config")
    if err != nil {
        panic(err)
    }

    fmt.Printf("Server Port: %d\n", cfg.Server.Port)
    fmt.Printf("Database Host: %s\n", cfg.Database.Host)
}
```

### Logging

```go
package main

import (
    "github.com/md-shadhin-mia/gomed-shared/logger"
)

func main() {
    // Initialize logger
    log, err := logger.NewLogger("info", "json", "stdout")
    if err != nil {
        panic(err)
    }

    // Log with fields
    log.Info("Application started", 
        logger.Field{Key: "version", Value: "1.0.0"},
        logger.Field{Key: "port", Value: 8080},
    )

    // Use global logger
    logger.Info("Using global logger", logger.Field{Key: "service", Value: "user-service"})
}
```

### Error Handling

```go
package main

import (
    "errors"
    "github.com/md-shadhin-mia/gomed-shared/errors"
)

func main() {
    // Create a new error
    err := errors.New(errors.ErrNotFound, "User not found")
    
    // Wrap an existing error
    wrappedErr := errors.Wrap(err, errors.ErrInternal, "Failed to process user")
    
    // Check error type
    if errors.IsNotFound(err) {
        // Handle not found error
    }
    
    // Send error response in HTTP handler
    // errors.SendErrorResponse(c, err)
}
```

### HTTP Client/Server Helpers

```go
package main

import (
    "context"
    "time"
    "github.com/gin-gonic/gin"
    "github.com/md-shadhin-mia/gomed-shared/httpx"
)

func main() {
    // Create HTTP client
    client := httpx.NewHTTPClient("https://api.example.com", 30*time.Second)
    
    // Make a GET request
    resp, err := client.Get(context.Background(), "/users/123", nil)
    if err != nil {
        // handle error
    }
    defer resp.Body.Close()
    
    // Setup Gin router with common middleware
    r := httpx.SetupRouter(gin.ReleaseMode)
    r.Use(httpx.CORSMiddleware([]string{"http://localhost:3000"}))
    r.Use(httpx.RequestLoggingMiddleware(logger.GetLogger()))
    
    // Define routes
    r.GET("/health", func(c *gin.Context) {
        httpx.SendSuccessResponse(c, nil, "Service is healthy")
    })
}
```

### Database Utilities

```go
package main

import (
    "github.com/md-shadhin-mia/gomed-shared/config"
    "github.com/md-shadhin-mia/gomed-shared/database"
    "github.com/md-shadhin-mia/gomed-shared/logger"
)

func main() {
    // Load database configuration
    cfg := &config.DatabaseConfig{
        Type:     "postgres",
        Host:     "localhost",
        Port:     5432,
        Name:     "myapp",
        User:     "user",
        Password: "password",
    }
    
    log, _ := logger.NewLogger("info", "json", "stdout")
    
    // Connect to database
    db, err := database.Connect(cfg, log)
    if err != nil {
        panic(err)
    }
    defer db.Close()
    
    // Execute queries
    rows, err := db.Query("SELECT id, name FROM users WHERE active = $1", true)
    if err != nil {
        // handle error
    }
    defer rows.Close()
    
    // Transaction example
    err = db.WithTransaction(context.Background(), func(tx *sqlx.Tx) error {
        // Perform multiple operations in transaction
        _, err := tx.Exec("UPDATE accounts SET balance = balance - $1 WHERE id = $2", 100, 1)
        if err != nil {
            return err
        }
        
        _, err = tx.Exec("UPDATE accounts SET balance = balance + $1 WHERE id = $2", 100, 2)
        return err
    })
}
```

### Authentication/Authorization

```go
package main

import (
    "github.com/md-shadhin-mia/gomed-shared/auth"
    "github.com/md-shadhin-mia/gomed-shared/config"
)

func main() {
    // Initialize authenticator
    jwtConfig := &config.JWTConfig{
        Secret:                  "your-secret-key",
        ExpirationHours:         24,
        RefreshSecret:           "your-refresh-secret",
        RefreshExpirationHours:  168,
    }
    
    auth := auth.NewAuthenticator(jwtConfig, logger.GetLogger())
    
    // Hash password
    hashedPassword, err := auth.HashPassword("userPassword123!")
    if err != nil {
        // handle error
    }
    
    // Generate tokens
    tokenPair, err := auth.GenerateTokens("user123", "username", "user@example.com", []string{"user", "admin"})
    if err != nil {
        // handle error
    }
    
    // Validate token
    claims, err := auth.ValidateAccessToken(tokenPair.AccessToken)
    if err != nil {
        // handle error
    }
    
    // Initialize authorizer
    authorizer := auth.NewAuthorizer(logger.GetLogger())
    
    // Check roles
    if authorizer.HasRole(claims, "admin") {
        // Admin-specific logic
    }
    
    // Require role in handler
    if err := authorizer.Authorize(claims, authorizer.RequireRole("admin")); err != nil {
        // Access denied
    }
}
```

### Monitoring & Metrics

```go
package main

import (
    "net/http"
    "time"
    "github.com/md-shadhin-mia/gomed-shared/metrics"
)

func main() {
    // Initialize metrics collector
    mc := metrics.NewMetricsCollector(logger.GetLogger())
    
    // Start metrics server
    go func() {
        if err := mc.StartServer(9090); err != nil {
            logger.Error("Failed to start metrics server", logger.Field{Key: "error", Value: err})
        }
    }()
    
    // Record custom metrics
    mc.IncrementCounter("custom_events_total", map[string]string{
        "event_type": "user_registration",
        "source":     "api",
    })
    
    // Record HTTP request metrics
    mc.RecordHTTPRequest("GET", "/api/users", 200, 150*time.Millisecond, 1024)
    
    // Initialize health checker
    hc := metrics.NewHealthChecker(logger.GetLogger())
    
    // Add health checks
    hc.AddCheck("database", func() (interface{}, error) {
        // Check database connectivity
        if err := db.Ping(); err != nil {
            return nil, err
        }
        return map[string]interface{}{"status": "connected"}, nil
    })
    
    // Check health
    results := hc.Check()
    for _, result := range results {
        logger.Info("Health check result", 
            logger.Field{Key: "name", Value: result.Name},
            logger.Field{Key: "status", Value: result.Status},
        )
    }
}
```

### Messaging Interface

The library provides a unified interface for message brokers (RabbitMQ and Kafka).

```go
package main

import (
    "context"
    "fmt"
    "github.com/md-shadhin-mia/gomed-shared/messaging"
    "github.com/md-shadhin-mia/gomed-shared/messaging/rabbitmq"
    // "github.com/md-shadhin-mia/gomed-shared/messaging/kafka"
)

func main() {
    // Initialize RabbitMQ Producer
    // For Kafka: kafka.NewProducer([]string{"localhost:9092"})
    producer, err := rabbitmq.NewProducer("amqp://guest:guest@localhost:5672/")
    if err != nil {
        panic(err)
    }
    defer producer.Close()

    // Publish a message
    err = producer.Publish(context.Background(), messaging.Message{
        Topic: "notifications",
        Value: []byte("Hello World"),
    })
    
    // Initialize Consumer
    consumer, err := rabbitmq.NewConsumer("amqp://guest:guest@localhost:5672/")
    if err != nil {
        panic(err)
    }
    defer consumer.Close()
    
    // Subscribe to a topic/queue
    consumer.Subscribe("notifications", func(ctx context.Context, msg messaging.Message) error {
        fmt.Printf("Received: %s\n", string(msg.Value))
        return nil // Return error to Nack/Retry
    })
    
    // Block main thread to keep consumer running
    select {}
}
```

## Configuration File Format

Create a `config.yaml` file in your project:

```yaml
server:
  port: 8080
  host: "localhost"
  read_timeout: 30
  write_timeout: 30
  cors:
    allowed_origins:
      - "http://localhost:3000"
      - "https://myapp.com"
    allowed_methods:
      - "GET"
      - "POST"
      - "PUT"
      - "DELETE"
    allowed_headers:
      - "Content-Type"
      - "Authorization"
      - "X-Requested-With"

database:
  host: "localhost"
  port: 5432
  name: "myapp_db"
  user: "db_user"
  password: "db_password"
  sslmode: "disable"
  type: "postgres"

logger:
  level: "info"
  format: "json"
  output_path: "stdout"

jwt:
  secret: "my-secret-key"
  expiration_hours: 24
  refresh_secret: "my-refresh-secret-key"
  refresh_expiration_hours: 168

messaging:
  rabbitmq:
    url: "amqp://guest:guest@localhost:5672/"
  kafka:
    brokers:
      - "localhost:9092"
    group_id: "my-group"
```

Environment variables will override configuration file values. For example:
- `SERVER_PORT` overrides `server.port`
- `DB_HOST` overrides `database.host`
- `LOG_LEVEL` overrides `logger.level`

## Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a pull request

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.