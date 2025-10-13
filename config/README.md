# HashiCorp Vault Integration

This package provides integration with HashiCorp Vault for secure secret management in your wallet microservice.

## Features

- ✅ Vault client with connection management
- ✅ Secret retrieval and storage
- ✅ Configuration management with Viper
- ✅ Structured logging integration
- ✅ Error handling and validation

## Installation

The required dependencies are already installed:

```bash
go get github.com/hashicorp/vault/api
go get github.com/spf13/viper
```

## Configuration

### Environment Variables

Create a `.env` file in your project root with the following variables:

```env
# Vault Configuration
VAULT_ADDRESS=http://localhost:8200
VAULT_TOKEN=your-vault-token-here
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

# Application Configuration
HOST=localhost
PORT=8080
```

### Vault Setup

1. **Start Vault Server** (Development mode):
```bash
vault server -dev
```

2. **Set Environment Variables**:
```bash
export VAULT_ADDR='http://127.0.0.1:8200'
export VAULT_TOKEN='your-dev-token'
```

3. **Enable KV Secrets Engine**:
```bash
vault secrets enable -path=secret kv-v2
```

4. **Store Secrets**:
```bash
vault kv put secret/wallet/database \
  username="wallet_user" \
  password="secure_password" \
  host="localhost" \
  port="5432" \
  database="wallet_db"
```

## Usage

### Basic Usage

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
    
    // Load configuration
    cfg, err := config.LoadVault(log)
    if err != nil {
        log.Fatal(context.Background(), "Failed to load config", zap.Error(err))
    }
    
    // Create Vault client
    vaultClient, err := config.NewVaultClient(
        "http://localhost:8200",
        "your-vault-token",
        log,
    )
    if err != nil {
        log.Fatal(context.Background(), "Failed to create vault client", zap.Error(err))
    }
    
    // Get database credentials from Vault
    ctx := context.Background()
    dbPassword, err := vaultClient.GetSecretValue(
        ctx, 
        "secret/data/wallet/database", 
        "password",
    )
    if err != nil {
        log.Error(ctx, "Failed to get database password", zap.Error(err))
        return
    }
    
    log.Info(ctx, "Database password retrieved successfully")
}
```

### Advanced Usage

```go
// Get entire secret
secret, err := vaultClient.GetSecret(ctx, "secret/data/wallet/api")
if err != nil {
    log.Error(ctx, "Failed to get secret", zap.Error(err))
    return
}

// Write a new secret
secretData := map[string]interface{}{
    "api_key":    "your-api-key",
    "api_secret": "your-api-secret",
}

err = vaultClient.WriteSecret(ctx, "secret/data/wallet/api", secretData)
if err != nil {
    log.Error(ctx, "Failed to write secret", zap.Error(err))
    return
}

// List all secrets
secrets, err := vaultClient.ListSecrets(ctx, "secret/data/wallet/")
if err != nil {
    log.Error(ctx, "Failed to list secrets", zap.Error(err))
    return
}

// Delete a secret
err = vaultClient.DeleteSecret(ctx, "secret/data/wallet/old-api")
if err != nil {
    log.Error(ctx, "Failed to delete secret", zap.Error(err))
    return
}
```

## API Reference

### VaultClient Methods

- `NewVaultClient(address, token string, logger logger.Logger) (*VaultClient, error)`
  - Creates a new Vault client with connection validation

- `GetSecret(ctx context.Context, path string) (map[string]interface{}, error)`
  - Retrieves a complete secret from Vault

- `GetSecretValue(ctx context.Context, path, key string) (string, error)`
  - Retrieves a specific value from a secret

- `WriteSecret(ctx context.Context, path string, data map[string]interface{}) error`
  - Writes a secret to Vault

- `DeleteSecret(ctx context.Context, path string) error`
  - Deletes a secret from Vault

- `ListSecrets(ctx context.Context, path string) ([]string, error)`
  - Lists all secrets at a given path

- `GetClient() *api.Client`
  - Returns the underlying Vault client for advanced operations

### Configuration Methods

- `LoadVault(logger logger.Logger) (*VaultConfig, error)`
  - Loads configuration from environment variables and .env file

## Security Best Practices

1. **Never commit secrets to version control**
2. **Use environment variables for Vault tokens**
3. **Implement proper token rotation**
4. **Use least privilege access policies**
5. **Enable audit logging in Vault**
6. **Use TLS in production environments**

## Error Handling

All Vault operations include comprehensive error handling and logging:

- Connection failures are logged with context
- Secret retrieval failures include path information
- Type validation errors are handled gracefully
- All operations are context-aware for cancellation

## Logging

The Vault client integrates with your structured logger and automatically logs:

- Connection status and health checks
- Secret operations (read, write, delete, list)
- Error conditions with full context
- Performance metrics where applicable

## Production Considerations

1. **Use Vault Agent** for token management
2. **Implement proper authentication methods** (AWS IAM, Kubernetes, etc.)
3. **Set up Vault clustering** for high availability
4. **Configure proper backup strategies**
5. **Monitor Vault metrics and health**


