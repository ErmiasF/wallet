# Database Integration with pgxpool v5

This package provides a comprehensive database integration using pgxpool v5 for PostgreSQL connection pooling, integrated with HashiCorp Vault for secure credential management.

## Features

- 🔗 **Connection Pooling**: High-performance connection pooling with pgxpool v5
- 🔐 **Vault Integration**: Automatic credential loading from HashiCorp Vault
- 📊 **Health Monitoring**: Built-in health checks and pool statistics
- ⚡ **Performance**: Optimized connection management and query execution
- 🛡️ **Security**: Secure credential handling and connection management
- 📝 **Logging**: Comprehensive logging with structured logging integration

## Installation

The required dependencies are already installed:

```bash
go get github.com/jackc/pgx/v5
go get github.com/jackc/pgx/v5/pgxpool
```

## Quick Start

### 1. Basic Usage

```go
package main

import (
    "context"
    "log"
    
    "gitlab.com/microservices3192527/wallet/config"
    "gitlab.com/microservices3192527/wallet/platform/database"
    "gitlab.com/microservices3192527/wallet/platform/logger"
)

func main() {
    // Create logger
    log := logger.NewDefaultLogger()
    ctx := context.Background()

    // Load configuration with Vault integration
    cfg, err := config.LoadVault(log)
    if err != nil {
        log.Fatal(ctx, "Failed to load config", zap.Error(err))
    }

    // Create database manager
    dbManager, err := database.NewDatabaseManager(cfg, log)
    if err != nil {
        log.Fatal(ctx, "Failed to create database manager", zap.Error(err))
    }
    defer dbManager.Close()

    // Perform health check
    err = dbManager.HealthCheck(ctx)
    if err != nil {
        log.Fatal(ctx, "Database health check failed", zap.Error(err))
    }

    log.Info(ctx, "Database connection established successfully")
}
```

### 2. Custom Configuration

```go
// Create custom database configuration
dbConfig := &database.DatabaseConfig{
    MaxConns:        50,                    // Maximum 50 connections
    MinConns:        10,                    // Minimum 10 connections
    MaxConnLifetime: time.Hour * 2,         // Connections live for 2 hours
    MaxConnIdleTime: time.Minute * 15,      // Idle connections closed after 15 minutes
    HealthCheckPeriod: time.Second * 30,    // Health check every 30 seconds
}

// Create database manager with custom configuration
dbManager, err := database.NewDatabaseManagerWithConfig(cfg, log, dbConfig)
if err != nil {
    log.Fatal(ctx, "Failed to create database manager", zap.Error(err))
}
defer dbManager.Close()
```

## API Reference

### DatabaseManager

#### Constructor Functions
- `NewDatabaseManager(cfg *config.VaultConfig, log logger.Logger) (*DatabaseManager, error)`
  - Creates a database manager with default configuration
- `NewDatabaseManagerWithConfig(cfg *config.VaultConfig, log logger.Logger, dbConfig *DatabaseConfig) (*DatabaseManager, error)`
  - Creates a database manager with custom configuration

#### Connection Management
- `GetPool() *pgxpool.Pool` - Returns the underlying connection pool
- `GetConnection(ctx context.Context) (*pgxpool.Conn, error)` - Gets a connection from the pool
- `ReleaseConnection(conn *pgxpool.Conn)` - Releases a connection back to the pool

#### Health and Monitoring
- `HealthCheck(ctx context.Context) error` - Performs a health check on the database
- `GetPoolStats(ctx context.Context) map[string]interface{}` - Returns current pool statistics
- `Close()` - Closes the database connection pool

#### Credential Management
- `RefreshCredentials(ctx context.Context) error` - Refreshes database credentials from Vault

#### Query Execution
- `ExecuteQuery(ctx context.Context, query string, args ...interface{}) (interface{}, error)` - Executes a query and returns results

### DatabaseConfig

```go
type DatabaseConfig struct {
    MaxConns        int32         // Maximum number of connections
    MinConns        int32         // Minimum number of connections
    MaxConnLifetime time.Duration // Maximum lifetime of a connection
    MaxConnIdleTime time.Duration // Maximum idle time of a connection
    HealthCheckPeriod time.Duration // Health check interval
}
```

## Usage Examples

### 1. Basic Query Execution

```go
// Execute a simple query
result, err := dbManager.ExecuteQuery(ctx, "SELECT version()")
if err != nil {
    log.Error(ctx, "Failed to execute query", zap.Error(err))
    return
}

log.Info(ctx, "Query result", zap.Any("result", result))
```

### 2. Connection Pooling

```go
// Get a connection from the pool
conn, err := dbManager.GetConnection(ctx)
if err != nil {
    log.Error(ctx, "Failed to get connection", zap.Error(err))
    return
}
defer dbManager.ReleaseConnection(conn)

// Use the connection for your operations
// ... your database operations here
```

### 3. Transaction Handling

```go
// Get a connection for transaction
conn, err := dbManager.GetConnection(ctx)
if err != nil {
    log.Error(ctx, "Failed to get connection", zap.Error(err))
    return
}
defer dbManager.ReleaseConnection(conn)

// Begin transaction
tx, err := conn.Begin(ctx)
if err != nil {
    log.Error(ctx, "Failed to begin transaction", zap.Error(err))
    return
}

// Perform operations
_, err = tx.Exec(ctx, "INSERT INTO users (name) VALUES ($1)", "John Doe")
if err != nil {
    log.Error(ctx, "Failed to execute query", zap.Error(err))
    tx.Rollback(ctx)
    return
}

// Commit transaction
err = tx.Commit(ctx)
if err != nil {
    log.Error(ctx, "Failed to commit transaction", zap.Error(err))
    return
}

log.Info(ctx, "Transaction completed successfully")
```

### 4. Health Monitoring

```go
// Perform health check
err = dbManager.HealthCheck(ctx)
if err != nil {
    log.Error(ctx, "Database health check failed", zap.Error(err))
    return
}

// Get pool statistics
stats := dbManager.GetPoolStats(ctx)
log.Info(ctx, "Database pool statistics", zap.Any("stats", stats))
```

### 5. Credential Refresh

```go
// Refresh credentials from Vault
err = dbManager.RefreshCredentials(ctx)
if err != nil {
    log.Warn(ctx, "Failed to refresh credentials", zap.Error(err))
} else {
    log.Info(ctx, "Credentials refreshed successfully")
}
```

## Configuration

### Environment Variables

The database configuration is loaded from your `.env` file:

```env
# Database Configuration
POSTGRES_HOST=localhost
POSTGRES_DATABASE_NAME=wallet_db
POSTGRES_USERNAME=wallet_user
POSTGRES_PASSWORD=your-secure-password
POSTGRES_PORT=5432

# Vault Configuration (for credential management)
VAULT_ADDRESS=http://localhost:8200
VAULT_TOKEN=your-vault-token
VAULT_PATH=secret/data/wallet
```

### Vault Integration

The database manager automatically loads credentials from Vault if configured:

```bash
# Store database credentials in Vault
vault kv put secret/wallet/database \
  host="localhost" \
  database="wallet_db" \
  username="wallet_user" \
  password="secure_password" \
  port="5432"
```

## Performance Tuning

### Connection Pool Configuration

```go
// High-performance configuration for production
dbConfig := &database.DatabaseConfig{
    MaxConns:        100,                   // High concurrency
    MinConns:        20,                    // Always keep connections ready
    MaxConnLifetime: time.Hour,             // Refresh connections hourly
    MaxConnIdleTime: time.Minute * 10,      // Close idle connections quickly
    HealthCheckPeriod: time.Second * 15,    // Frequent health checks
}

// Low-resource configuration for development
dbConfig := &database.DatabaseConfig{
    MaxConns:        10,                    // Low concurrency
    MinConns:        2,                     // Minimal connections
    MaxConnLifetime: time.Hour * 24,        // Long-lived connections
    MaxConnIdleTime: time.Minute * 30,      // Keep idle connections longer
    HealthCheckPeriod: time.Minute,         // Less frequent health checks
}
```

### Best Practices

1. **Connection Pool Sizing**:
   - Set `MaxConns` based on your application's concurrency needs
   - Set `MinConns` to ensure quick response times
   - Monitor pool statistics to optimize settings

2. **Connection Lifetime**:
   - Use `MaxConnLifetime` to refresh connections periodically
   - Use `MaxConnIdleTime` to free up unused connections

3. **Health Monitoring**:
   - Implement regular health checks
   - Monitor pool statistics for performance insights
   - Set up alerts for connection pool exhaustion

## Error Handling

The database manager provides comprehensive error handling:

```go
// Check for specific error types
if err != nil {
    switch {
    case errors.Is(err, context.DeadlineExceeded):
        log.Error(ctx, "Database operation timed out", zap.Error(err))
    case errors.Is(err, context.Canceled):
        log.Error(ctx, "Database operation was canceled", zap.Error(err))
    default:
        log.Error(ctx, "Database operation failed", zap.Error(err))
    }
}
```

## Monitoring and Observability

### Pool Statistics

The database manager provides detailed pool statistics:

```go
stats := dbManager.GetPoolStats(ctx)
// Returns:
// {
//   "total_connections": 25,
//   "acquired_connections": 5,
//   "constructing_connections": 0,
//   "idle_connections": 20,
//   "max_lifetime_destroy_count": 3,
//   "max_idle_destroy_count": 1
// }
```

### Logging

All database operations are logged with structured logging:

- Connection pool initialization
- Health check results
- Query execution (with query text and parameters)
- Error conditions with full context
- Pool statistics and performance metrics

## Security Considerations

1. **Credential Management**:
   - Use Vault for secure credential storage
   - Implement credential rotation
   - Never log sensitive information

2. **Connection Security**:
   - Use TLS for database connections in production
   - Implement proper authentication
   - Use connection pooling to prevent connection exhaustion

3. **Query Security**:
   - Use parameterized queries to prevent SQL injection
   - Validate input parameters
   - Implement query timeouts

## Troubleshooting

### Common Issues

1. **Connection Pool Exhaustion**:
   - Increase `MaxConns` if you're hitting the limit
   - Check for connection leaks (connections not being released)
   - Monitor pool statistics

2. **Slow Queries**:
   - Check database performance
   - Optimize query execution
   - Consider connection pool tuning

3. **Vault Integration Issues**:
   - Verify Vault connectivity
   - Check credential permissions
   - Ensure proper Vault token configuration

### Debug Mode

Enable debug logging to see detailed database operations:

```go
// Create development logger for detailed logging
log := logger.NewDevelopmentLogger()
```

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests
5. Submit a pull request

## License

[Your License Here]
