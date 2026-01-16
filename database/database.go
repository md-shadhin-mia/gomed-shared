package database

import (
	"context"
	"fmt"
	"time"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq" // PostgreSQL driver
	_ "github.com/go-sql-driver/mysql" // MySQL driver
	"github.com/md-shadhin-mia/gomed-shared/config"
	"github.com/md-shadhin-mia/gomed-shared/errors"
	"github.com/md-shadhin-mia/gomed-shared/logger"
)

// DB represents a database connection wrapper
type DB struct {
	*sqlx.DB
	config *config.DatabaseConfig
	logger *logger.Logger
}

// ConnectionPoolConfig holds connection pool configuration
type ConnectionPoolConfig struct {
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
	ConnMaxIdleTime time.Duration
}

// DefaultConnectionPoolConfig returns default connection pool settings
func DefaultConnectionPoolConfig() *ConnectionPoolConfig {
	return &ConnectionPoolConfig{
		MaxOpenConns:    25,
		MaxIdleConns:    5,
		ConnMaxLifetime: 30 * time.Minute,
		ConnMaxIdleTime: 10 * time.Minute,
	}
}

// Connect creates a new database connection based on the provided configuration
func Connect(dbConfig *config.DatabaseConfig, log *logger.Logger) (*DB, error) {
	if log == nil {
		// Create a default logger if none provided
		var err error
		log, err = logger.NewLogger("info", "json", "stdout")
		if err != nil {
			return nil, err
		}
	}

	// Build connection string based on database type
	connString, err := buildConnectionString(dbConfig)
	if err != nil {
		return nil, errors.Wrap(err, errors.ErrDatabaseConnection, "failed to build connection string")
	}

	// Open database connection
	db, err := sqlx.Connect(dbConfig.Type, connString)
	if err != nil {
		return nil, errors.Wrap(err, errors.ErrDatabaseConnection, "failed to connect to database")
	}

	// Set connection pool configuration
	poolConfig := DefaultConnectionPoolConfig()
	db.SetMaxOpenConns(poolConfig.MaxOpenConns)
	db.SetMaxIdleConns(poolConfig.MaxIdleConns)
	db.SetConnMaxLifetime(poolConfig.ConnMaxLifetime)
	db.SetConnMaxIdleTime(poolConfig.ConnMaxIdleTime)

	// Test the connection
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, errors.Wrap(err, errors.ErrDatabaseConnection, "failed to ping database")
	}

	database := &DB{
		DB:     db,
		config: dbConfig,
		logger: log,
	}

	log.Info("Database connected successfully", 
		logger.Field{Key: "host", Value: dbConfig.Host},
		logger.Field{Key: "port", Value: dbConfig.Port},
		logger.Field{Key: "database", Value: dbConfig.Name},
		logger.Field{Key: "type", Value: dbConfig.Type},
	)

	return database, nil
}

// buildConnectionString builds a connection string based on the database type
func buildConnectionString(cfg *config.DatabaseConfig) (string, error) {
	if cfg.URL != "" {
		return cfg.URL, nil
	}

	switch cfg.Type {
	case "postgres", "postgresql":
		return fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
			cfg.Host, cfg.Port, cfg.User, cfg.Password, cfg.Name, cfg.SSLMode), nil
	case "mysql":
		return fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
			cfg.User, cfg.Password, cfg.Host, cfg.Port, cfg.Name), nil
	case "sqlite", "sqlite3":
		return cfg.Name, nil
	default:
		return "", fmt.Errorf("unsupported database type: %s", cfg.Type)
	}
}

// Close closes the database connection
func (db *DB) Close() error {
	if db.DB != nil {
		db.logger.Info("Closing database connection")
		return db.DB.Close()
	}
	return nil
}

// Ping tests the database connection
func (db *DB) Ping() error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	return db.DB.PingContext(ctx)
}

// WithTransaction executes a function within a transaction
func (db *DB) WithTransaction(ctx context.Context, fn func(tx *sqlx.Tx) error) error {
	tx, err := db.BeginTxx(ctx, nil)
	if err != nil {
		return errors.Wrap(err, errors.ErrDatabaseQuery, "failed to begin transaction")
	}

	defer func() {
		if p := recover(); p != nil {
			if rbErr := tx.Rollback(); rbErr != nil {
				db.logger.Error("Failed to rollback transaction after panic", 
					logger.Field{Key: "rollback_error", Value: rbErr})
			}
			panic(p) // Re-throw panic after rollback
		} else if err != nil {
			if rbErr := tx.Rollback(); rbErr != nil {
				db.logger.Error("Failed to rollback transaction", 
					logger.Field{Key: "rollback_error", Value: rbErr})
			}
		} else {
			if commitErr := tx.Commit(); commitErr != nil {
				db.logger.Error("Failed to commit transaction", 
					logger.Field{Key: "commit_error", Value: commitErr})
				err = commitErr
			}
		}
	}()

	err = fn(tx)
	return err
}

// Exec executes a query without returning any rows
func (db *DB) Exec(query string, args ...interface{}) (int64, error) {
	result, err := db.DB.Exec(query, args...)
	if err != nil {
		db.logger.Error("Database exec failed", 
			logger.Field{Key: "query", Value: query},
			logger.Field{Key: "args", Value: args},
			logger.Field{Key: "error", Value: err},
		)
		return 0, errors.Wrap(err, errors.ErrDatabaseQuery, "database exec failed")
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return 0, errors.Wrap(err, errors.ErrDatabaseQuery, "failed to get rows affected")
	}

	return rowsAffected, nil
}

// NamedExec executes a named query without returning any rows
func (db *DB) NamedExec(query string, arg interface{}) (int64, error) {
	result, err := db.DB.NamedExec(query, arg)
	if err != nil {
		db.logger.Error("Database named exec failed", 
			logger.Field{Key: "query", Value: query},
			logger.Field{Key: "error", Value: err},
		)
		return 0, errors.Wrap(err, errors.ErrDatabaseQuery, "database named exec failed")
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return 0, errors.Wrap(err, errors.ErrDatabaseQuery, "failed to get rows affected")
	}

	return rowsAffected, nil
}

// Get binds a single row to a struct
func (db *DB) Get(dest interface{}, query string, args ...interface{}) error {
	err := db.DB.Get(dest, query, args...)
	if err != nil {
		db.logger.Error("Database get failed", 
			logger.Field{Key: "query", Value: query},
			logger.Field{Key: "args", Value: args},
			logger.Field{Key: "error", Value: err},
		)
		return errors.Wrap(err, errors.ErrDatabaseQuery, "database get failed")
	}
	return nil
}

// Select binds multiple rows to a slice of structs
func (db *DB) Select(dest interface{}, query string, args ...interface{}) error {
	err := db.DB.Select(dest, query, args...)
	if err != nil {
		db.logger.Error("Database select failed", 
			logger.Field{Key: "query", Value: query},
			logger.Field{Key: "args", Value: args},
			logger.Field{Key: "error", Value: err},
		)
		return errors.Wrap(err, errors.ErrDatabaseQuery, "database select failed")
	}
	return nil
}

// NamedGet binds a single row to a struct using named query
func (db *DB) NamedGet(dest interface{}, query string, arg interface{}) error {
	namedQuery, args, err := db.BindNamed(query, arg)
	if err != nil {
		return errors.Wrap(err, errors.ErrDatabaseQuery, "failed to bind named parameters")
	}
	
	err = db.DB.Get(dest, db.Rebind(namedQuery), args...)
	if err != nil {
		db.logger.Error("Database named get failed", 
			logger.Field{Key: "query", Value: query},
			logger.Field{Key: "error", Value: err},
		)
		return errors.Wrap(err, errors.ErrDatabaseQuery, "database named get failed")
	}
	return nil
}

// NamedSelect binds multiple rows to a slice of structs using named query
func (db *DB) NamedSelect(dest interface{}, query string, arg interface{}) error {
	namedQuery, args, err := db.BindNamed(query, arg)
	if err != nil {
		return errors.Wrap(err, errors.ErrDatabaseQuery, "failed to bind named parameters")
	}

	err = db.DB.Select(dest, db.Rebind(namedQuery), args...)
	if err != nil {
		db.logger.Error("Database named select failed", 
			logger.Field{Key: "query", Value: query},
			logger.Field{Key: "error", Value: err},
		)
		return errors.Wrap(err, errors.ErrDatabaseQuery, "database named select failed")
	}
	return nil
}

// HealthCheck performs a health check on the database
func (db *DB) HealthCheck() map[string]interface{} {
	status := make(map[string]interface{})
	
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	
	start := time.Now()
	err := db.DB.PingContext(ctx)
	if err != nil {
		status["status"] = "unhealthy"
		status["error"] = err.Error()
	} else {
		status["status"] = "healthy"
		status["ping_time"] = time.Since(start).String()
	}
	
	// Add connection pool stats
	stats := db.DB.Stats()
	status["open_connections"] = stats.OpenConnections
	status["in_use"] = stats.InUse
	status["idle"] = stats.Idle
	status["wait_count"] = stats.WaitCount
	status["wait_duration"] = stats.WaitDuration.String()
	
	return status
}

// Migrate applies database migrations
func (db *DB) Migrate(migrations []string) error {
	for i, migration := range migrations {
		db.logger.Info("Running migration", 
			logger.Field{Key: "migration_number", Value: i + 1},
			logger.Field{Key: "migration", Value: migration[:min(len(migration), 50)] + "..."},
		)
		
		_, err := db.Exec(migration)
		if err != nil {
			db.logger.Error("Migration failed", 
				logger.Field{Key: "migration_number", Value: i + 1},
				logger.Field{Key: "error", Value: err},
			)
			return errors.Wrap(err, errors.ErrDatabaseQuery, fmt.Sprintf("migration %d failed", i+1))
		}
	}
	
	db.logger.Info("All migrations completed successfully", 
		logger.Field{Key: "total_migrations", Value: len(migrations)},
	)
	
	return nil
}

// PrepareStatement prepares a SQL statement
func (db *DB) PrepareStatement(query string) (*sqlx.Stmt, error) {
	stmt, err := db.Preparex(query)
	if err != nil {
		db.logger.Error("Failed to prepare statement", 
			logger.Field{Key: "query", Value: query},
			logger.Field{Key: "error", Value: err},
		)
		return nil, errors.Wrap(err, errors.ErrDatabaseQuery, "failed to prepare statement")
	}
	
	return stmt, nil
}

// IsTableExists checks if a table exists in the database
func (db *DB) IsTableExists(tableName string) (bool, error) {
	var exists bool
	var query string
	
	switch db.config.Type {
	case "postgres", "postgresql":
		query = `SELECT EXISTS (
			SELECT FROM information_schema.tables 
			WHERE table_schema = 'public' 
			AND table_name = $1
		)`
	case "mysql":
		query = `SELECT EXISTS (
			SELECT 1 FROM information_schema.tables 
			WHERE table_schema = DATABASE()
			AND table_name = ?
		)`
	case "sqlite", "sqlite3":
		query = `SELECT EXISTS (
			SELECT 1 FROM sqlite_master 
			WHERE type = 'table' 
			AND name = ?
		)`
	default:
		return false, errors.New(errors.ErrInternal, "unsupported database type for table existence check")
	}
	
	err := db.Get(&exists, query, tableName)
	if err != nil {
		return false, err
	}
	
	return exists, nil
}

// IsColumnExists checks if a column exists in a table
func (db *DB) IsColumnExists(tableName, columnName string) (bool, error) {
	var exists bool
	var query string
	
	switch db.config.Type {
	case "postgres", "postgresql":
		query = `SELECT EXISTS (
			SELECT FROM information_schema.columns 
			WHERE table_name = $1 
			AND column_name = $2
		)`
	case "mysql":
		query = `SELECT EXISTS (
			SELECT 1 FROM information_schema.columns 
			WHERE table_schema = DATABASE()
			AND table_name = ?
			AND column_name = ?
		)`
	case "sqlite", "sqlite3":
		// SQLite doesn't have a simple EXISTS for columns, so we check table_info
		var count int
		err := db.Get(&count, fmt.Sprintf("SELECT count(*) FROM pragma_table_info('%s') WHERE name = ?", tableName), columnName)
		if err != nil {
			return false, err
		}
		return count > 0, nil
	default:
		return false, errors.New(errors.ErrInternal, "unsupported database type for column existence check")
	}
	
	err := db.Get(&exists, query, tableName, columnName)
	if err != nil {
		return false, err
	}
	
	return exists, nil
}

// GetTables returns a list of all tables in the database
func (db *DB) GetTables() ([]string, error) {
	var tables []string
	var query string
	
	switch db.config.Type {
	case "postgres", "postgresql":
		query = `SELECT table_name FROM information_schema.tables 
				WHERE table_schema = 'public' AND table_type = 'BASE TABLE'`
	case "mysql":
		query = `SELECT table_name FROM information_schema.tables 
				WHERE table_schema = DATABASE() AND table_type = 'BASE TABLE'`
	case "sqlite", "sqlite3":
		query = `SELECT name FROM sqlite_master WHERE type = 'table' AND name NOT LIKE 'sqlite_%'`
	default:
		return nil, errors.New(errors.ErrInternal, "unsupported database type for getting tables")
	}
	
	err := db.Select(&tables, query)
	if err != nil {
		return nil, err
	}
	
	return tables, nil
}

// min is a helper function to find minimum of two integers
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}