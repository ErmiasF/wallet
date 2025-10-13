# HTTP Router with Chi v5

This package provides a comprehensive HTTP router implementation using Chi v5, integrated with your existing logger, database manager, and Vault configuration.

## Features

- 🚀 **Chi Router v5**: Lightweight, idiomatic HTTP router for Go
- 📊 **Structured Logging**: Integrated with your Zap logger and context-aware logging
- 🔐 **Vault Integration**: Secure secret management endpoints
- 🗄️ **Database Integration**: Health checks and database monitoring
- 🛡️ **Middleware**: CORS, compression, recovery, timeout, and request ID
- 📝 **RESTful API**: Complete wallet and transaction management endpoints
- ⚡ **Performance**: Optimized routing and middleware stack

## Installation

The required dependencies are already installed:

```bash
go get github.com/go-chi/chi/v5
go get github.com/go-chi/chi/v5/middleware
go get github.com/go-chi/cors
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
    httpplatform "gitlab.com/microservices3192527/wallet/platform/http"
    "gitlab.com/microservices3192527/wallet/platform/logger"
)

func main() {
    // Create logger
    log := logger.NewDefaultLogger()
    ctx := context.Background()

    // Load configuration
    cfg, err := config.LoadVault(log)
    if err != nil {
        log.Fatal(ctx, "Failed to load config", zap.Error(err))
    }

    // Initialize database
    dbManager, err := database.NewDatabaseManager(cfg, log)
    if err != nil {
        log.Fatal(ctx, "Failed to create database manager", zap.Error(err))
    }
    defer dbManager.Close()

    // Create HTTP router
    router := httpplatform.NewRouter(cfg, dbManager, log)

    // Start server
    server := &http.Server{
        Addr:    ":8080",
        Handler: router,
    }

    log.Info(ctx, "Starting HTTP server with Chi router")
    if err := server.ListenAndServe(); err != nil {
        log.Fatal(ctx, "Failed to start server", zap.Error(err))
    }
}
```

### 2. Custom Configuration

```go
// Create custom router configuration
routerConfig := &httpplatform.RouterConfig{
    EnableCORS:      true,
    EnableLogging:   true,
    EnableRecovery:  true,
    EnableCompress:  true,
    EnableTimeout:   true,
    TimeoutDuration: 30 * time.Second,
}

// Create router with custom configuration
router := httpplatform.NewRouterWithConfig(cfg, dbManager, log, routerConfig)
```

## API Endpoints

### Health & Monitoring

- `GET /` - Root endpoint with API information
- `GET /health` - Application health check
- `GET /db/health` - Database health check with pool statistics

### Wallet Management

- `GET /api/v1/wallets` - List wallets (with pagination)
- `POST /api/v1/wallets` - Create a new wallet
- `GET /api/v1/wallets/{walletID}` - Get specific wallet
- `PUT /api/v1/wallets/{walletID}` - Update wallet
- `DELETE /api/v1/wallets/{walletID}` - Delete wallet

### Transaction Management

- `GET /api/v1/transactions` - List transactions (with pagination)
- `POST /api/v1/transactions` - Create a new transaction
- `GET /api/v1/transactions/{transactionID}` - Get specific transaction

### Vault Integration (if enabled)

- `GET /api/v1/vault/secrets` - List Vault secrets
- `GET /api/v1/vault/secrets/{path}` - Get specific secret from Vault

## API Reference

### Router

#### Constructor Functions
- `NewRouter(cfg *config.VaultConfig, dbManager *database.DatabaseManager, log logger.Logger) *Router`
  - Creates a router with default configuration
- `NewRouterWithConfig(cfg *config.VaultConfig, dbManager *database.DatabaseManager, log logger.Logger, routerConfig *RouterConfig) *Router`
  - Creates a router with custom configuration

#### Response Helpers
- `JSONResponse(w http.ResponseWriter, statusCode int, data interface{})` - Send JSON response
- `ErrorResponse(w http.ResponseWriter, statusCode int, message string, err error)` - Send error response
- `SuccessResponse(w http.ResponseWriter, data interface{})` - Send success response

### RouterConfig

```go
type RouterConfig struct {
    EnableCORS      bool          // Enable CORS middleware
    EnableLogging   bool          // Enable request logging
    EnableRecovery  bool          // Enable panic recovery
    EnableCompress  bool          // Enable response compression
    EnableTimeout   bool          // Enable request timeout
    TimeoutDuration time.Duration // Request timeout duration
}
```

## Usage Examples

### 1. Creating a Wallet

```bash
curl -X POST http://localhost:8080/api/v1/wallets \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": "user-123",
    "name": "My Wallet",
    "currency": "USD",
    "balance": 1000.00
  }'
```

Response:
```json
{
  "success": true,
  "data": {
    "id": "wallet-1234567890",
    "user_id": "user-123",
    "name": "My Wallet",
    "balance": 1000.00,
    "currency": "USD",
    "created_at": "2024-01-01T12:00:00Z",
    "updated_at": "2024-01-01T12:00:00Z"
  }
}
```

### 2. Listing Wallets

```bash
curl "http://localhost:8080/api/v1/wallets?user_id=user-123&limit=10&offset=0"
```

Response:
```json
{
  "success": true,
  "data": {
    "wallets": [
      {
        "id": "wallet-1",
        "user_id": "user-123",
        "name": "Main Wallet",
        "balance": 1000.50,
        "currency": "USD",
        "created_at": "2024-01-01T12:00:00Z",
        "updated_at": "2024-01-01T12:00:00Z"
      }
    ],
    "pagination": {
      "limit": 10,
      "offset": 0,
      "total": 1
    }
  }
}
```

### 3. Creating a Transaction

```bash
curl -X POST http://localhost:8080/api/v1/transactions \
  -H "Content-Type: application/json" \
  -d '{
    "wallet_id": "wallet-1",
    "type": "credit",
    "amount": 100.00,
    "description": "Initial deposit"
  }'
```

### 4. Health Check

```bash
curl http://localhost:8080/health
```

Response:
```json
{
  "status": "healthy",
  "timestamp": "2024-01-01T12:00:00Z",
  "version": "1.0.0",
  "uptime": "0s",
  "services": {
    "database": {
      "status": "healthy"
    },
    "vault": {
      "status": "enabled",
      "address": "http://localhost:8200"
    }
  }
}
```

### 5. Database Health Check

```bash
curl http://localhost:8080/db/health
```

Response:
```json
{
  "status": "healthy",
  "timestamp": "2024-01-01T12:00:00Z",
  "pool_stats": {
    "total_connections": 25,
    "acquired_connections": 5,
    "constructing_connections": 0,
    "idle_connections": 20,
    "max_lifetime_destroy_count": 3,
    "max_idle_destroy_count": 1
  },
  "connection": "postgres://wallet_user:***@localhost:5432/wallet_db"
}
```

## Middleware

### Built-in Middleware

1. **Recovery**: Panic recovery with logging
2. **Logging**: Request/response logging with structured logging
3. **Timeout**: Request timeout handling
4. **Compression**: Response compression (gzip)
5. **CORS**: Cross-origin resource sharing
6. **Request ID**: Unique request ID generation
7. **Real IP**: Real IP extraction from headers

### Custom Middleware

The router includes custom middleware for:

- **Context Enrichment**: Adds request information to context
- **HTTP Logging**: Integrates with your structured logger
- **Request Timing**: Tracks request duration

## Logging Integration

All HTTP requests are automatically logged with:

- Request method and URL
- Response status code
- Request duration
- User agent and remote address
- Response size
- Request ID (if available)
- Context information (user ID, etc.)

Example log entry:
```json
{
  "level": "info",
  "timestamp": "2024-01-01T12:00:00Z",
  "message": "HTTP request completed",
  "method": "POST",
  "url": "/api/v1/wallets",
  "status": 201,
  "duration": "15.2ms",
  "user_agent": "curl/7.68.0",
  "remote_addr": "127.0.0.1:54321",
  "bytes_written": 245,
  "request_id": "req-1234567890"
}
```

## Error Handling

The router provides comprehensive error handling:

### Error Response Format

```json
{
  "error": true,
  "message": "Error description",
  "code": 400,
  "details": "Additional error details"
}
```

### Common Error Codes

- `400` - Bad Request (invalid input)
- `404` - Not Found (resource not found)
- `500` - Internal Server Error
- `503` - Service Unavailable (database/Vault issues)

## Security Features

1. **CORS Configuration**: Configurable cross-origin policies
2. **Request Timeout**: Prevents hanging requests
3. **Input Validation**: Basic request validation
4. **Error Sanitization**: Safe error responses
5. **Vault Integration**: Secure secret management

## Performance Considerations

1. **Connection Pooling**: Database connections are pooled
2. **Response Compression**: Automatic gzip compression
3. **Efficient Routing**: Chi's optimized routing algorithm
4. **Middleware Stack**: Minimal overhead middleware
5. **Context Management**: Efficient context passing

## Testing

### Manual Testing

```bash
# Start the server
./wallet-server

# Test health endpoint
curl http://localhost:8080/health

# Test wallet creation
curl -X POST http://localhost:8080/api/v1/wallets \
  -H "Content-Type: application/json" \
  -d '{"user_id": "test", "name": "Test Wallet", "currency": "USD"}'

# Test wallet listing
curl http://localhost:8080/api/v1/wallets?user_id=test
```

### Load Testing

```bash
# Install hey (HTTP load testing tool)
go install github.com/rakyll/hey@latest

# Run load test
hey -n 1000 -c 10 http://localhost:8080/health
```

## Configuration

### Environment Variables

The router uses the same configuration as your main application:

```env
# Application Configuration
HOST=localhost
PORT=8080

# Database Configuration
POSTGRES_HOST=localhost
POSTGRES_DATABASE_NAME=wallet_db
POSTGRES_USERNAME=wallet_user
POSTGRES_PASSWORD=your-password
POSTGRES_PORT=5432

# Vault Configuration (optional)
VAULT_ADDRESS=http://localhost:8200
VAULT_TOKEN=your-vault-token
VAULT_PATH=secret/data/wallet
```

## Deployment

### Docker

```dockerfile
FROM golang:1.23-alpine AS builder
WORKDIR /app
COPY . .
RUN go mod download
RUN go build -o wallet-server ./cmd/

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/wallet-server .
CMD ["./wallet-server"]
```

### Production Considerations

1. **Reverse Proxy**: Use nginx or similar for SSL termination
2. **Load Balancing**: Multiple instances behind a load balancer
3. **Health Checks**: Monitor `/health` endpoint
4. **Logging**: Centralized logging with structured logs
5. **Metrics**: Add Prometheus metrics if needed

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests
5. Submit a pull request

## License

[Your License Here]
