package config

import (
	"context"
	"fmt"

	"go.uber.org/zap"
	"gitlab.com/microservices3192527/wallet/platform/logger"
)

// ExampleVaultUsage demonstrates how to use the integrated Vault configuration
func ExampleVaultUsage() {
	// Create a logger
	log := logger.NewDefaultLogger()
	ctx := context.Background()

	// Load configuration with Vault integration
	cfg, err := LoadVault(log)
	if err != nil {
		log.Fatal(ctx, "failed to load config", zap.Error(err))
		return
	}

	// Check if Vault is enabled
	if !cfg.IsVaultEnabled() {
		log.Info(ctx, "vault is not enabled, using environment variables only")
		return
	}

	log.Info(ctx, "vault is enabled and configured",
		zap.String("vault_address", cfg.VaultAddress),
		zap.String("vault_path", cfg.VaultPath),
	)

	// Example 1: Get database credentials from Vault
	err = cfg.GetDatabaseCredentialsFromVault(ctx)
	if err != nil {
		log.Warn(ctx, "failed to load database credentials from vault", zap.Error(err))
	} else {
		log.Info(ctx, "database credentials loaded from vault",
			zap.String("host", cfg.PostgresURI),
			zap.String("database", cfg.PostgresDB),
			zap.String("user", cfg.PostgresUser),
		)
	}

	// Example 2: Get a specific secret
	secret, err := cfg.GetSecret(ctx, "secret/data/wallet/api")
	if err != nil {
		log.Warn(ctx, "failed to get API secret from vault", zap.Error(err))
	} else {
		log.Info(ctx, "retrieved API secret from vault", zap.Any("secret", secret))
	}

	// Example 3: Get a specific value from a secret
	apiKey, err := cfg.GetSecretValue(ctx, "secret/data/wallet/api", "api_key")
	if err != nil {
		log.Warn(ctx, "failed to get API key from vault", zap.Error(err))
	} else {
		log.Info(ctx, "retrieved API key from vault", 
			zap.String("key_length", fmt.Sprintf("%d", len(apiKey))))
	}

	// Example 4: Write a new secret
	secretData := map[string]interface{}{
		"jwt_secret":    "your-jwt-secret-key",
		"encryption_key": "your-encryption-key",
		"webhook_url":   "https://api.example.com/webhook",
	}

	err = cfg.WriteSecret(ctx, "secret/data/wallet/security", secretData)
	if err != nil {
		log.Error(ctx, "failed to write security secret to vault", zap.Error(err))
	} else {
		log.Info(ctx, "security secret written to vault successfully")
	}

	// Example 5: List all secrets
	secrets, err := cfg.ListSecrets(ctx, "secret/data/wallet/")
	if err != nil {
		log.Error(ctx, "failed to list secrets from vault", zap.Error(err))
	} else {
		log.Info(ctx, "listed secrets from vault", 
			zap.Strings("secrets", secrets),
			zap.Int("count", len(secrets)))
	}

	// Example 6: Update database configuration dynamically
	if cfg.IsVaultEnabled() {
		// This would typically be called when you need to refresh credentials
		err = cfg.LoadSecretsFromVault(ctx)
		if err != nil {
			log.Warn(ctx, "failed to refresh secrets from vault", zap.Error(err))
		} else {
			log.Info(ctx, "secrets refreshed from vault")
		}
	}

	// Example 7: Get the database connection string
	dsn := cfg.PostgresDSN()
	log.Info(ctx, "database connection string generated", 
		zap.String("dsn", dsn))
}

// ExampleVaultSetup demonstrates how to set up Vault for the first time
func ExampleVaultSetup() {
	log := logger.NewDefaultLogger()
	ctx := context.Background()

	// Create a new config instance
	cfg := NewVaultConfig(log)

	// Set Vault credentials
	cfg.SetVaultCredentials(
		"http://localhost:8200",
		"your-vault-token",
		"secret/data/wallet",
	)

	// Initialize Vault client
	err := cfg.InitializeVaultClient()
	if err != nil {
		log.Fatal(ctx, "failed to initialize vault client", zap.Error(err))
		return
	}

	// Set up initial secrets
	secrets := map[string]map[string]interface{}{
		"secret/data/wallet/database": {
			"host":     "localhost",
			"database": "wallet_db",
			"username": "wallet_user",
			"password": "secure_password",
			"port":     "5432",
		},
		"secret/data/wallet/api": {
			"api_key":    "your-api-key",
			"api_secret": "your-api-secret",
		},
		"secret/data/wallet/security": {
			"jwt_secret":     "your-jwt-secret-key",
			"encryption_key": "your-encryption-key",
		},
	}

	// Write all secrets to Vault
	for path, data := range secrets {
		err = cfg.WriteSecret(ctx, path, data)
		if err != nil {
			log.Error(ctx, "failed to write secret", 
				zap.String("path", path), 
				zap.Error(err))
		} else {
			log.Info(ctx, "secret written successfully", zap.String("path", path))
		}
	}

	log.Info(ctx, "vault setup completed successfully")
}
