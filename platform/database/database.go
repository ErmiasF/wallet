package database

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
	"gitlab.com/microservices3192527/wallet/config"
	"gitlab.com/microservices3192527/wallet/platform/logger"
)

// DatabaseManager manages PostgreSQL connections with connection pooling
type DatabaseManager struct {
	pool   *pgxpool.Pool
	config *config.VaultConfig
	logger logger.Logger
}

// DatabaseConfig holds database connection configuration
type DatabaseConfig struct {
	MaxConns        int32
	MinConns        int32
	MaxConnLifetime time.Duration
	MaxConnIdleTime time.Duration
	HealthCheckPeriod time.Duration
}

// DefaultDatabaseConfig returns default database configuration
func DefaultDatabaseConfig() *DatabaseConfig {
	return &DatabaseConfig{
		MaxConns:        30,
		MinConns:        5,
		MaxConnLifetime: time.Hour,
		MaxConnIdleTime: time.Minute * 30,
		HealthCheckPeriod: time.Minute,
	}
}

// NewDatabaseManager creates a new database manager with connection pooling
func NewDatabaseManager(cfg *config.VaultConfig, log logger.Logger) (*DatabaseManager, error) {
	return NewDatabaseManagerWithConfig(cfg, log, DefaultDatabaseConfig())
}

// NewDatabaseManagerWithConfig creates a new database manager with custom configuration
func NewDatabaseManagerWithConfig(cfg *config.VaultConfig, log logger.Logger, dbConfig *DatabaseConfig) (*DatabaseManager, error) {
	ctx := context.Background()

	// Get database connection string
	dsn := cfg.PostgresDSN()
	
	log.Info(ctx, "initializing database connection pool",
		zap.String("host", cfg.PostgresURI),
		zap.String("database", cfg.PostgresDB),
		zap.String("user", cfg.PostgresUser),
		zap.Int32("max_connections", dbConfig.MaxConns),
		zap.Int32("min_connections", dbConfig.MinConns),
	)

	// Configure connection pool
	poolConfig, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		log.Error(ctx, "failed to parse database configuration", zap.Error(err))
		return nil, fmt.Errorf("failed to parse database configuration: %w", err)
	}

	// Set pool configuration
	poolConfig.MaxConns = dbConfig.MaxConns
	poolConfig.MinConns = dbConfig.MinConns
	poolConfig.MaxConnLifetime = dbConfig.MaxConnLifetime
	poolConfig.MaxConnIdleTime = dbConfig.MaxConnIdleTime
	poolConfig.HealthCheckPeriod = dbConfig.HealthCheckPeriod

	// Create connection pool
	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		log.Error(ctx, "failed to create database connection pool", zap.Error(err))
		return nil, fmt.Errorf("failed to create database connection pool: %w", err)
	}

	// Test the connection
	err = pool.Ping(ctx)
	if err != nil {
		log.Error(ctx, "failed to ping database", zap.Error(err))
		pool.Close()
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	log.Info(ctx, "database connection pool initialized successfully",
		zap.Int32("max_connections", poolConfig.MaxConns),
		zap.Int32("min_connections", poolConfig.MinConns),
		zap.Duration("max_conn_lifetime", poolConfig.MaxConnLifetime),
		zap.Duration("max_conn_idle_time", poolConfig.MaxConnIdleTime),
	)

	return &DatabaseManager{
		pool:   pool,
		config: cfg,
		logger: log,
	}, nil
}

// GetPool returns the underlying connection pool
func (dm *DatabaseManager) GetPool() *pgxpool.Pool {
	return dm.pool
}

// GetConnection gets a connection from the pool
func (dm *DatabaseManager) GetConnection(ctx context.Context) (*pgxpool.Conn, error) {
	conn, err := dm.pool.Acquire(ctx)
	if err != nil {
		dm.logger.Error(ctx, "failed to acquire database connection", zap.Error(err))
		return nil, fmt.Errorf("failed to acquire database connection: %w", err)
	}
	return conn, nil
}

// ReleaseConnection releases a connection back to the pool
func (dm *DatabaseManager) ReleaseConnection(conn *pgxpool.Conn) {
	conn.Release()
}

// HealthCheck performs a health check on the database
func (dm *DatabaseManager) HealthCheck(ctx context.Context) error {
	err := dm.pool.Ping(ctx)
	if err != nil {
		dm.logger.Error(ctx, "database health check failed", zap.Error(err))
		return fmt.Errorf("database health check failed: %w", err)
	}

	// Get pool statistics
	stats := dm.pool.Stat()
	dm.logger.Debug(ctx, "database pool statistics",
		zap.Int32("total_connections", stats.TotalConns()),
		zap.Int32("acquired_connections", stats.AcquiredConns()),
		zap.Int32("constructing_connections", stats.ConstructingConns()),
		zap.Int32("idle_connections", stats.IdleConns()),
		zap.Int64("max_lifetime_destroy_count", stats.MaxLifetimeDestroyCount()),
		zap.Int64("max_idle_destroy_count", stats.MaxIdleDestroyCount()),
	)

	return nil
}

// GetPoolStats returns current pool statistics
func (dm *DatabaseManager) GetPoolStats(ctx context.Context) map[string]interface{} {
	stats := dm.pool.Stat()
	
	return map[string]interface{}{
		"total_connections":        stats.TotalConns(),
		"acquired_connections":     stats.AcquiredConns(),
		"constructing_connections": stats.ConstructingConns(),
		"idle_connections":         stats.IdleConns(),
		"max_lifetime_destroy_count": stats.MaxLifetimeDestroyCount(),
		"max_idle_destroy_count":   stats.MaxIdleDestroyCount(),
	}
}

// Close closes the database connection pool
func (dm *DatabaseManager) Close() {
	dm.logger.Info(context.Background(), "closing database connection pool")
	dm.pool.Close()
}

// RefreshCredentials refreshes database credentials from Vault
func (dm *DatabaseManager) RefreshCredentials(ctx context.Context) error {
	dm.logger.Info(ctx, "refreshing database credentials from Vault")
	
	// Get updated credentials from Vault
	err := dm.config.GetDatabaseCredentialsFromVault(ctx)
	if err != nil {
		dm.logger.Error(ctx, "failed to refresh database credentials from Vault", zap.Error(err))
		return fmt.Errorf("failed to refresh database credentials from Vault: %w", err)
	}

	// Note: In a production environment, you might want to create a new pool
	// with the updated credentials. For now, we'll just log the refresh.
	dm.logger.Info(ctx, "database credentials refreshed successfully",
		zap.String("host", dm.config.PostgresURI),
		zap.String("database", dm.config.PostgresDB),
		zap.String("user", dm.config.PostgresUser),
	)

	return nil
}

// ExecuteQuery executes a query and returns the result
func (dm *DatabaseManager) ExecuteQuery(ctx context.Context, query string, args ...interface{}) (interface{}, error) {
	conn, err := dm.GetConnection(ctx)
	if err != nil {
		return nil, err
	}
	defer dm.ReleaseConnection(conn)

	// This is a placeholder - you would implement specific query logic here
	dm.logger.Debug(ctx, "executing database query", zap.String("query", query))
	
	// Example: Execute a simple query
	rows, err := conn.Query(ctx, query, args...)
	if err != nil {
		dm.logger.Error(ctx, "failed to execute query", 
			zap.String("query", query), 
			zap.Error(err))
		return nil, fmt.Errorf("failed to execute query: %w", err)
	}
	defer rows.Close()

	// Process results (this is just an example)
	var results []map[string]interface{}
	for rows.Next() {
		values, err := rows.Values()
		if err != nil {
			dm.logger.Error(ctx, "failed to get row values", zap.Error(err))
			continue
		}
		
		// Convert to map (simplified)
		result := make(map[string]interface{})
		for i, value := range values {
			result[fmt.Sprintf("column_%d", i)] = value
		}
		results = append(results, result)
	}

	if err = rows.Err(); err != nil {
		dm.logger.Error(ctx, "error iterating rows", zap.Error(err))
		return nil, fmt.Errorf("error iterating rows: %w", err)
	}

	dm.logger.Debug(ctx, "query executed successfully", 
		zap.String("query", query),
		zap.Int("result_count", len(results)))

	return results, nil
}
