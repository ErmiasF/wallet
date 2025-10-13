package database

import (
	"context"
	"fmt"
	"time"

	"go.uber.org/zap"
	"gitlab.com/microservices3192527/wallet/config"
	"gitlab.com/microservices3192527/wallet/platform/logger"
)

// ExampleDatabaseUsage demonstrates how to use the database manager
func ExampleDatabaseUsage() {
	// Create logger
	log := logger.NewDefaultLogger()
	ctx := context.Background()

	// Load configuration with Vault integration
	cfg, err := config.LoadVault(log)
	if err != nil {
		log.Fatal(ctx, "failed to load config", zap.Error(err))
		return
	}

	// Create database manager with default configuration
	dbManager, err := NewDatabaseManager(cfg, log)
	if err != nil {
		log.Fatal(ctx, "failed to create database manager", zap.Error(err))
		return
	}
	defer dbManager.Close()

	// Perform health check
	err = dbManager.HealthCheck(ctx)
	if err != nil {
		log.Error(ctx, "database health check failed", zap.Error(err))
		return
	}

	log.Info(ctx, "database connection established successfully")

	// Get pool statistics
	stats := dbManager.GetPoolStats(ctx)
	log.Info(ctx, "database pool statistics", zap.Any("stats", stats))

	// Example: Execute a simple query
	query := "SELECT version()"
	result, err := dbManager.ExecuteQuery(ctx, query)
	if err != nil {
		log.Error(ctx, "failed to execute query", zap.Error(err))
		return
	}

	log.Info(ctx, "query result", zap.Any("result", result))

	// Example: Refresh credentials from Vault (if Vault is enabled)
	if cfg.IsVaultEnabled() {
		err = dbManager.RefreshCredentials(ctx)
		if err != nil {
			log.Warn(ctx, "failed to refresh credentials", zap.Error(err))
		} else {
			log.Info(ctx, "credentials refreshed successfully")
		}
	}
}

// ExampleDatabaseWithCustomConfig demonstrates using custom database configuration
func ExampleDatabaseWithCustomConfig() {
	log := logger.NewDefaultLogger()
	ctx := context.Background()

	// Load configuration
	cfg, err := config.LoadVault(log)
	if err != nil {
		log.Fatal(ctx, "failed to load config", zap.Error(err))
		return
	}

	// Create custom database configuration
	dbConfig := &DatabaseConfig{
		MaxConns:        50,                    // Maximum 50 connections
		MinConns:        10,                    // Minimum 10 connections
		MaxConnLifetime: time.Hour * 2,         // Connections live for 2 hours
		MaxConnIdleTime: time.Minute * 15,      // Idle connections closed after 15 minutes
		HealthCheckPeriod: time.Second * 30,    // Health check every 30 seconds
	}

	// Create database manager with custom configuration
	dbManager, err := NewDatabaseManagerWithConfig(cfg, log, dbConfig)
	if err != nil {
		log.Fatal(ctx, "failed to create database manager", zap.Error(err))
		return
	}
	defer dbManager.Close()

	log.Info(ctx, "database manager created with custom configuration",
		zap.Int32("max_connections", dbConfig.MaxConns),
		zap.Int32("min_connections", dbConfig.MinConns),
		zap.Duration("max_conn_lifetime", dbConfig.MaxConnLifetime),
		zap.Duration("max_conn_idle_time", dbConfig.MaxConnIdleTime),
	)

	// Perform health check
	err = dbManager.HealthCheck(ctx)
	if err != nil {
		log.Error(ctx, "database health check failed", zap.Error(err))
		return
	}

	log.Info(ctx, "custom database configuration working correctly")
}

// ExampleConnectionPooling demonstrates connection pooling features
func ExampleConnectionPooling() {
	log := logger.NewDefaultLogger()
	ctx := context.Background()

	// Load configuration
	cfg, err := config.LoadVault(log)
	if err != nil {
		log.Fatal(ctx, "failed to load config", zap.Error(err))
		return
	}

	// Create database manager
	dbManager, err := NewDatabaseManager(cfg, log)
	if err != nil {
		log.Fatal(ctx, "failed to create database manager", zap.Error(err))
		return
	}
	defer dbManager.Close()

	// Simulate concurrent database operations
	for i := 0; i < 10; i++ {
		go func(id int) {
			conn, err := dbManager.GetConnection(ctx)
			if err != nil {
				log.Error(ctx, "failed to get connection", 
					zap.Int("goroutine_id", id),
					zap.Error(err))
				return
			}
			defer dbManager.ReleaseConnection(conn)

			// Simulate some work
			time.Sleep(time.Millisecond * 100)

			log.Debug(ctx, "connection used", 
				zap.Int("goroutine_id", id),
				zap.String("connection_id", fmt.Sprintf("%p", conn)))
		}(i)
	}

	// Wait a bit for goroutines to complete
	time.Sleep(time.Second * 2)

	// Check final pool statistics
	stats := dbManager.GetPoolStats(ctx)
	log.Info(ctx, "final pool statistics", zap.Any("stats", stats))
}

// ExampleTransactionHandling demonstrates transaction handling
func ExampleTransactionHandling() {
	log := logger.NewDefaultLogger()
	ctx := context.Background()

	// Load configuration
	cfg, err := config.LoadVault(log)
	if err != nil {
		log.Fatal(ctx, "failed to load config", zap.Error(err))
		return
	}

	// Create database manager
	dbManager, err := NewDatabaseManager(cfg, log)
	if err != nil {
		log.Fatal(ctx, "failed to create database manager", zap.Error(err))
		return
	}
	defer dbManager.Close()

	// Get a connection for transaction
	conn, err := dbManager.GetConnection(ctx)
	if err != nil {
		log.Error(ctx, "failed to get connection for transaction", zap.Error(err))
		return
	}
	defer dbManager.ReleaseConnection(conn)

	// Begin transaction
	tx, err := conn.Begin(ctx)
	if err != nil {
		log.Error(ctx, "failed to begin transaction", zap.Error(err))
		return
	}

	// Example transaction operations
	_, err = tx.Exec(ctx, "SELECT 1") // Placeholder query
	if err != nil {
		log.Error(ctx, "failed to execute query in transaction", zap.Error(err))
		tx.Rollback(ctx)
		return
	}

	// Commit transaction
	err = tx.Commit(ctx)
	if err != nil {
		log.Error(ctx, "failed to commit transaction", zap.Error(err))
		return
	}

	log.Info(ctx, "transaction completed successfully")
}
