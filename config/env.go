package config

import (
	"context"
	"fmt"
	"net/url"

	"github.com/hashicorp/vault/api"
	"github.com/spf13/viper"
	"gitlab.com/microservices3192527/wallet/platform/logger"
	"go.uber.org/zap"
)

type VaultConfig struct {
	// Application Configuration
	Host string `mapstructure:"HOST"`
	Port string `mapstructure:"PORT"`

	// Vault Configuration
	VaultAddress string `mapstructure:"VAULT_ADDRESS"`
	VaultToken   string `mapstructure:"VAULT_TOKEN"`
	VaultPath    string `mapstructure:"VAULT_PATH"`

	// Database Configuration
	PostgresURI  string `mapstructure:"POSTGRES_HOST"`
	PostgresDB   string `mapstructure:"POSTGRES_DATABASE_NAME"`
	PostgresUser string `mapstructure:"POSTGRES_USERNAME"`
	PostgresPass string `mapstructure:"POSTGRES_PASSWORD"`
	PostgresPort string `mapstructure:"POSTGRES_PORT"`

	// Kafka Configuration
	KafkaBrokers          string `mapstructure:"KAFKA_BROKERS"`
	KafkaTopic            string `mapstructure:"KAFKA_TOPIC"`
	KafkaSecurityProtocol string `mapstructure:"KAFKA_SECURITY_PROTOCOL"`
	KafkaConsumerGroup    string `mapstructure:"KAFKA_CONSUMER_GROUP"`

	// Keycloak Configuration
	KeycloakURL          string `mapstructure:"KEYCLOAK_URL"`
	KeycloakRealm        string `mapstructure:"KEYCLOAK_REALM"`
	KeycloakClientID     string `mapstructure:"KEYCLOAK_CLIENT_ID"`
	KeycloakClientSecret string `mapstructure:"KEYCLOAK_CLIENT_SECRET"`
	KeycloakAdminUser    string `mapstructure:"KEYCLOAK_ADMIN_USERNAME"`
	KeycloakAdminPass    string `mapstructure:"KEYCLOAK_ADMIN_PASSWORD"`

	// Vault Client
	vaultClient *api.Client
	logger      logger.Logger
}

func (c *VaultConfig) PostgresDSN() string {
	pw := url.QueryEscape(c.PostgresPass)
	return fmt.Sprintf("postgres://%s:%s@%s:%v/%s?sslmode=disable",
		c.PostgresUser, pw, c.PostgresURI, c.PostgresPort, c.PostgresDB,
	)
}

// InitializeVaultClient initializes the Vault client
func (c *VaultConfig) InitializeVaultClient() error {
	if c.VaultAddress == "" {
		return fmt.Errorf("vault address is required")
	}

	if c.VaultToken == "" {
		return fmt.Errorf("vault token is required")
	}

	config := api.DefaultConfig()
	config.Address = c.VaultAddress

	client, err := api.NewClient(config)
	if err != nil {
		c.logger.Error(context.Background(), "failed to create vault client", zap.Error(err))
		return fmt.Errorf("failed to create vault client: %w", err)
	}

	client.SetToken(c.VaultToken)

	// Test the connection
	health, err := client.Sys().Health()
	if err != nil {
		c.logger.Error(context.Background(), "failed to connect to vault", zap.Error(err))
		return fmt.Errorf("failed to connect to vault: %w", err)
	}

	c.vaultClient = client

	c.logger.Info(context.Background(), "connected to vault successfully",
		zap.Bool("initialized", health.Initialized),
		zap.Bool("sealed", health.Sealed),
		zap.String("version", health.Version),
		zap.String("vault_address", c.VaultAddress),
	)

	return nil
}

// GetSecret retrieves a secret from Vault
func (c *VaultConfig) GetSecret(ctx context.Context, path string) (map[string]interface{}, error) {
	if c.vaultClient == nil {
		return nil, fmt.Errorf("vault client not initialized")
	}

	secret, err := c.vaultClient.Logical().Read(path)
	if err != nil {
		c.logger.Error(ctx, "failed to read secret from vault",
			zap.String("path", path),
			zap.Error(err),
		)
		return nil, fmt.Errorf("failed to read secret from vault: %w", err)
	}

	if secret == nil || secret.Data == nil {
		c.logger.Warn(ctx, "secret not found in vault", zap.String("path", path))
		return nil, fmt.Errorf("secret not found at path: %s", path)
	}

	c.logger.Info(ctx, "secret retrieved from vault", zap.String("path", path))
	return secret.Data, nil
}

// GetSecretValue retrieves a specific value from a secret
func (c *VaultConfig) GetSecretValue(ctx context.Context, path, key string) (string, error) {
	secret, err := c.GetSecret(ctx, path)
	if err != nil {
		return "", err
	}

	value, exists := secret[key]
	if !exists {
		c.logger.Warn(ctx, "key not found in secret",
			zap.String("path", path),
			zap.String("key", key),
		)
		return "", fmt.Errorf("key '%s' not found in secret at path: %s", key, path)
	}

	valueStr, ok := value.(string)
	if !ok {
		c.logger.Warn(ctx, "key value is not a string",
			zap.String("path", path),
			zap.String("key", key),
		)
		return "", fmt.Errorf("key '%s' value is not a string in secret at path: %s", key, path)
	}

	return valueStr, nil
}

// WriteSecret writes a secret to Vault
func (c *VaultConfig) WriteSecret(ctx context.Context, path string, data map[string]interface{}) error {
	if c.vaultClient == nil {
		return fmt.Errorf("vault client not initialized")
	}

	_, err := c.vaultClient.Logical().Write(path, data)
	if err != nil {
		c.logger.Error(ctx, "failed to write secret to vault",
			zap.String("path", path),
			zap.Error(err),
		)
		return fmt.Errorf("failed to write secret to vault: %w", err)
	}

	c.logger.Info(ctx, "secret written to vault", zap.String("path", path))
	return nil
}

// DeleteSecret deletes a secret from Vault
func (c *VaultConfig) DeleteSecret(ctx context.Context, path string) error {
	if c.vaultClient == nil {
		return fmt.Errorf("vault client not initialized")
	}

	_, err := c.vaultClient.Logical().Delete(path)
	if err != nil {
		c.logger.Error(ctx, "failed to delete secret from vault",
			zap.String("path", path),
			zap.Error(err),
		)
		return fmt.Errorf("failed to delete secret from vault: %w", err)
	}

	c.logger.Info(ctx, "secret deleted from vault", zap.String("path", path))
	return nil
}

// ListSecrets lists secrets at a given path
func (c *VaultConfig) ListSecrets(ctx context.Context, path string) ([]string, error) {
	if c.vaultClient == nil {
		return nil, fmt.Errorf("vault client not initialized")
	}

	secret, err := c.vaultClient.Logical().List(path)
	if err != nil {
		c.logger.Error(ctx, "failed to list secrets from vault",
			zap.String("path", path),
			zap.Error(err),
		)
		return nil, fmt.Errorf("failed to list secrets from vault: %w", err)
	}

	if secret == nil || secret.Data == nil {
		c.logger.Info(ctx, "no secrets found at path", zap.String("path", path))
		return []string{}, nil
	}

	keys, exists := secret.Data["keys"]
	if !exists {
		c.logger.Info(ctx, "no keys found in secret list", zap.String("path", path))
		return []string{}, nil
	}

	keysList, ok := keys.([]interface{})
	if !ok {
		c.logger.Warn(ctx, "keys is not a list", zap.String("path", path))
		return nil, fmt.Errorf("keys is not a list at path: %s", path)
	}

	result := make([]string, len(keysList))
	for i, key := range keysList {
		if keyStr, ok := key.(string); ok {
			result[i] = keyStr
		}
	}

	c.logger.Info(ctx, "secrets listed from vault",
		zap.String("path", path),
		zap.Int("count", len(result)),
	)

	return result, nil
}

// GetVaultClient returns the underlying Vault client
func (c *VaultConfig) GetVaultClient() *api.Client {
	return c.vaultClient
}

// LoadSecretsFromVault loads configuration secrets from Vault
func (c *VaultConfig) LoadSecretsFromVault(ctx context.Context) error {
	if c.VaultPath == "" {
		c.logger.Info(ctx, "no vault path configured, skipping secret loading")
		return nil
	}

	// Load database credentials from Vault
	if c.VaultPath != "" {
		dbSecret, err := c.GetSecret(ctx, fmt.Sprintf("%s/database", c.VaultPath))
		if err != nil {
			c.logger.Warn(ctx, "failed to load database secrets from vault, using config values", zap.Error(err))
		} else {
			// Update database configuration from Vault
			if host, ok := dbSecret["host"].(string); ok && host != "" {
				c.PostgresURI = host
			}
			if db, ok := dbSecret["database"].(string); ok && db != "" {
				c.PostgresDB = db
			}
			if user, ok := dbSecret["username"].(string); ok && user != "" {
				c.PostgresUser = user
			}
			if pass, ok := dbSecret["password"].(string); ok && pass != "" {
				c.PostgresPass = pass
			}
			if port, ok := dbSecret["port"].(string); ok && port != "" {
				c.PostgresPort = port
			}

			c.logger.Info(ctx, "database configuration loaded from vault")
		}
	}

	return nil
}

func LoadVault(log logger.Logger) (*VaultConfig, error) {
	viper.SetConfigFile(".env")
	viper.SetConfigType("env")
	viper.AutomaticEnv()

	// Explicitly bind environment variables
	viper.BindEnv("HOST")
	viper.BindEnv("PORT")
	viper.BindEnv("VAULT_ADDRESS")
	viper.BindEnv("VAULT_TOKEN")
	viper.BindEnv("VAULT_PATH")
	viper.BindEnv("POSTGRES_HOST")
	viper.BindEnv("POSTGRES_DATABASE_NAME")
	viper.BindEnv("POSTGRES_USERNAME")
	viper.BindEnv("POSTGRES_PASSWORD")
	viper.BindEnv("POSTGRES_PORT")
	viper.BindEnv("KAFKA_BROKERS")
	viper.BindEnv("KAFKA_TOPIC")
	viper.BindEnv("KAFKA_SECURITY_PROTOCOL")
	viper.BindEnv("KAFKA_CONSUMER_GROUP")
	viper.BindEnv("KEYCLOAK_URL")
	viper.BindEnv("KEYCLOAK_REALM")
	viper.BindEnv("KEYCLOAK_CLIENT_ID")
	viper.BindEnv("KEYCLOAK_CLIENT_SECRET")
	viper.BindEnv("KEYCLOAK_ADMIN_USERNAME")
	viper.BindEnv("KEYCLOAK_ADMIN_PASSWORD")

	// Try to read config file, but don't fail if it doesn't exist
	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); ok {
			log.Info(context.Background(), "config file not found, using environment variables only")
		} else {
			log.Warn(context.Background(), "error reading config file, using environment variables", zap.Error(err))
		}
	} else {
		log.Info(context.Background(), "config file loaded", zap.String("config_file", viper.ConfigFileUsed()))
	}

	var config VaultConfig
	err := viper.Unmarshal(&config)
	if err != nil {
		log.Error(context.Background(), "error unmarshaling config", zap.Error(err))
		return nil, err
	}

	// Set the logger
	config.logger = log

	log.Info(context.Background(), "vault config loaded successfully",
		zap.String("vault_address", config.VaultAddress),
		zap.String("vault_path", config.VaultPath),
		zap.String("postgres_host", config.PostgresURI),
		zap.String("postgres_db", config.PostgresDB),
	)

	// Initialize Vault client if Vault is configured
	if config.VaultAddress != "" && config.VaultToken != "" {
		err = config.InitializeVaultClient()
		if err != nil {
			log.Warn(context.Background(), "failed to initialize vault client, continuing without vault", zap.Error(err))
		} else {
			// Load secrets from Vault
			ctx := context.Background()
			err = config.LoadSecretsFromVault(ctx)
			if err != nil {
				log.Warn(context.Background(), "failed to load secrets from vault, using config values", zap.Error(err))
			}
		}
	} else {
		log.Info(context.Background(), "vault not configured, using environment variables only")
	}

	return &config, nil
}

// NewVaultConfig creates a new VaultConfig with default values
func NewVaultConfig(log logger.Logger) *VaultConfig {
	return &VaultConfig{
		logger: log,
	}
}

// SetVaultCredentials sets Vault connection credentials
func (c *VaultConfig) SetVaultCredentials(address, token, path string) {
	c.VaultAddress = address
	c.VaultToken = token
	c.VaultPath = path
}

// IsVaultEnabled returns true if Vault is properly configured
func (c *VaultConfig) IsVaultEnabled() bool {
	return c.VaultAddress != "" && c.VaultToken != "" && c.vaultClient != nil
}

// GetDatabaseCredentialsFromVault retrieves database credentials from Vault
func (c *VaultConfig) GetDatabaseCredentialsFromVault(ctx context.Context) error {
	if !c.IsVaultEnabled() {
		return fmt.Errorf("vault is not enabled or not properly configured")
	}

	secret, err := c.GetSecret(ctx, fmt.Sprintf("%s/database", c.VaultPath))
	if err != nil {
		return fmt.Errorf("failed to get database credentials from vault: %w", err)
	}

	// Update database configuration from Vault
	if host, ok := secret["host"].(string); ok && host != "" {
		c.PostgresURI = host
	}
	if db, ok := secret["database"].(string); ok && db != "" {
		c.PostgresDB = db
	}
	if user, ok := secret["username"].(string); ok && user != "" {
		c.PostgresUser = user
	}
	if pass, ok := secret["password"].(string); ok && pass != "" {
		c.PostgresPass = pass
	}
	if port, ok := secret["port"].(string); ok && port != "" {
		c.PostgresPort = port
	}

	c.logger.Info(ctx, "database credentials loaded from vault")
	return nil
}
