# Wallet Microservice with HashiCorp Vault Integration

A Go microservice for wallet management with integrated HashiCorp Vault for secure secret management, structured logging with Zap, and comprehensive configuration management.

## Features

- 🔐 **HashiCorp Vault Integration**: Secure secret management with automatic credential loading
- 📊 **Structured Logging**: High-performance logging with Zap and context-aware field extraction
- ⚙️ **Configuration Management**: Environment-based configuration with Viper
- 🚀 **HTTP Server**: Ready-to-use HTTP server with health checks
- 🛡️ **Security**: Automatic secret rotation and secure credential handling

## Quick Start

### 1. Prerequisites

- Go 1.23.4 or later
- HashiCorp Vault (for production) or Docker (for development)

### 2. Clone and Build

```bash
git clone <your-repo>
cd wallet
go mod tidy
go build -o wallet-server ./cmd/
```

### 3. Configuration

Create a `.env` file in the project root:

```env
# Application Configuration
HOST=localhost
PORT=8080

# Vault Configuration (Optional - if not provided, uses environment variables only)
VAULT_ADDRESS=http://localhost:8200
VAULT_TOKEN=your-vault-token
VAULT_PATH=secret/data/wallet

# Database Configuration
POSTGRES_HOST=localhost
POSTGRES_DATABASE_NAME=wallet_db
POSTGRES_USERNAME=wallet_user
POSTGRES_PASSWORD=your-secure-password
POSTGRES_PORT=5432

# Kafka Configuration
KAFKA_BROKERS=localhost:9092
KAFKA_TOPIC=wallet-events
KAFKA_SECURITY_PROTOCOL=PLAINTEXT
```

### 4. Run the Application

```bash
./wallet-server
```

The server will start on `http://localhost:8080` with:
- `/` - Main endpoint
- `/health` - Health check endpoint

## Vault Integration

### Development Setup

1. **Start Vault in development mode**:
```bash
vault server -dev
```

2. **Set environment variables**:
```bash
export VAULT_ADDR='http://127.0.0.1:8200'
export VAULT_TOKEN='your-dev-token'
```

3. **Enable KV secrets engine**:
```bash
vault secrets enable -path=secret kv-v2
```

4. **Store secrets**:
```bash
vault kv put secret/wallet/database \
  host="localhost" \
  database="wallet_db" \
  username="wallet_user" \
  password="secure_password" \
  port="5432"

vault kv put secret/wallet/api \
  api_key="your-api-key" \
  api_secret="your-api-secret"
```

### Production Setup

1. **Deploy Vault cluster** with proper authentication
2. **Configure policies** for your application
3. **Use Vault Agent** for automatic token management
4. **Enable audit logging** for compliance

## Usage Examples

### Basic Configuration Loading

```go
package main

import (
    "context"
    "log"
    
    "gitlab.com/microservices3192527/wallet/config"
    "gitlab.com/microservices3192527/wallet/platform/logger"
)

func main() {
    // Create logger
    log := logger.NewDefaultLogger()
    
    // Load configuration with Vault integration
    cfg, err := config.LoadVault(log)
    if err != nil {
        log.Fatal(context.Background(), "Failed to load config", zap.Error(err))
    }
    
    // Check if Vault is enabled
    if cfg.IsVaultEnabled() {
        log.Info(context.Background(), "Vault is enabled and configured")
    }
    
    // Get database connection string
    dsn := cfg.PostgresDSN()
    log.Info(context.Background(), "Database DSN ready", zap.String("dsn", dsn))
}
```

### Secret Management

```go
// Get a secret from Vault
secret, err := cfg.GetSecret(ctx, "secret/data/wallet/api")
if err != nil {
    log.Error(ctx, "Failed to get secret", zap.Error(err))
    return
}

// Get a specific value
apiKey, err := cfg.GetSecretValue(ctx, "secret/data/wallet/api", "api_key")
if err != nil {
    log.Error(ctx, "Failed to get API key", zap.Error(err))
    return
}

// Write a new secret
secretData := map[string]interface{}{
    "jwt_secret": "your-jwt-secret",
    "webhook_url": "https://api.example.com/webhook",
}

err = cfg.WriteSecret(ctx, "secret/data/wallet/security", secretData)
if err != nil {
    log.Error(ctx, "Failed to write secret", zap.Error(err))
    return
}
```

### Database Credentials from Vault

```go
// Load database credentials from Vault
err = cfg.GetDatabaseCredentialsFromVault(ctx)
if err != nil {
    log.Warn(ctx, "Failed to load DB credentials from Vault, using config", zap.Error(err))
}

// Use the updated configuration
dsn := cfg.PostgresDSN()
```

## API Reference

### VaultConfig Methods

#### Configuration Management
- `LoadVault(logger.Logger) (*VaultConfig, error)` - Load configuration from environment and Vault
- `NewVaultConfig(logger.Logger) *VaultConfig` - Create new config instance
- `SetVaultCredentials(address, token, path string)` - Set Vault connection details
- `IsVaultEnabled() bool` - Check if Vault is properly configured

#### Secret Operations
- `GetSecret(ctx, path string) (map[string]interface{}, error)` - Get complete secret
- `GetSecretValue(ctx, path, key string) (string, error)` - Get specific value
- `WriteSecret(ctx, path string, data map[string]interface{}) error` - Write secret
- `DeleteSecret(ctx, path string) error` - Delete secret
- `ListSecrets(ctx, path string) ([]string, error)` - List secrets

#### Database Integration
- `GetDatabaseCredentialsFromVault(ctx context.Context) error` - Load DB credentials
- `LoadSecretsFromVault(ctx context.Context) error` - Refresh all secrets
- `PostgresDSN() string` - Get database connection string

### Logger Integration

The logger automatically includes:
- **Timestamp** in RFC3339 format
- **Request ID** (if available in context)
- **User ID** (if available in context)
- **HTTP request/response information** (if available in context)
- **Request duration** (if available in context)

## Project Structure

```
wallet/
├── cmd/
│   └── main.go              # Application entry point
├── config/
│   ├── env.go               # Vault configuration and client
│   ├── example.go           # Usage examples
│   ├── example.env          # Environment template
│   └── README.md            # Configuration documentation
├── platform/
│   └── logger/
│       └── logger.go        # Structured logging with Zap
├── go.mod                   # Go modules
├── go.sum                   # Go modules checksums
└── README.md                # This file
```

## Security Best Practices

1. **Never commit secrets** to version control
2. **Use environment variables** for Vault tokens
3. **Implement proper authentication** methods in production
4. **Enable audit logging** in Vault
5. **Use TLS** for all Vault communications in production
6. **Implement token rotation** for long-running services
7. **Use least privilege** access policies

## Development

### Running Tests

```bash
go test ./...
```

### Building for Production

```bash
CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o wallet-server ./cmd/
```

### Docker Support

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

## Development Services

When running the development environment with Docker Compose, the following services are available:

### Core Services
- **Wallet Application**: http://localhost:8080
- **PostgreSQL Database**: localhost:5432
- **Redis Cache**: localhost:6379
- **HashiCorp Vault**: http://localhost:8200

### Monitoring & Management UIs
- **Swagger API Documentation**: http://localhost:8080/swagger
- **Kafka UI**: http://localhost:8081
- **Vault UI**: http://localhost:8200 (Token: `dev-token-123`)

### Quick Access Commands
```bash
# Start development environment
make dev

# Open Swagger UI
make swagger-serve

# Open Kafka UI
make kafka-ui

# Open Vault UI
make vault-ui

# Check all service health
make health
```

## Monitoring and Observability

The application includes comprehensive logging for:
- Configuration loading and validation
- Vault connection status and health
- Secret operations (read, write, delete)
- HTTP request/response logging
- Error conditions with full context

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests
5. Submit a pull request

## License

[Your License Here]
