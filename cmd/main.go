package main

import (
	"context"
	"fmt"
	"net/http"

	"go.uber.org/zap"
	"gitlab.com/microservices3192527/wallet/config"
	"gitlab.com/microservices3192527/wallet/platform/database"
	httpplatform "gitlab.com/microservices3192527/wallet/platform/http"
	"gitlab.com/microservices3192527/wallet/platform/logger"
)

func handler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Hello, World! Your Go HTTP server is running 🚀")
}

func main() {
	// Create logger
	log := logger.NewDefaultLogger()
	ctx := context.Background()

	// Load configuration with Vault integration
	cfg, err := config.LoadVault(log)
	if err != nil {
		log.Fatal(ctx, "failed to load config", zap.Error(err))
	}

	// Initialize database connection pool
	dbManager, err := database.NewDatabaseManager(cfg, log)
	if err != nil {
		log.Fatal(ctx, "failed to initialize database", zap.Error(err))
	}
	defer dbManager.Close()

	// Perform database health check
	err = dbManager.HealthCheck(ctx)
	if err != nil {
		log.Fatal(ctx, "database health check failed", zap.Error(err))
	}

	// Log configuration status
	log.Info(ctx, "application started",
		zap.String("host", cfg.Host),
		zap.String("port", cfg.Port),
		zap.String("vault_address", cfg.VaultAddress),
		zap.Bool("vault_enabled", cfg.IsVaultEnabled()),
		zap.String("postgres_host", cfg.PostgresURI),
		zap.String("postgres_db", cfg.PostgresDB),
	)

	// Example: Get a secret from Vault if enabled
	if cfg.IsVaultEnabled() {
		secret, err := cfg.GetSecret(ctx, "secret/data/wallet/example")
		if err != nil {
			log.Warn(ctx, "failed to get example secret from vault", zap.Error(err))
		} else {
			log.Info(ctx, "retrieved example secret from vault", zap.Any("secret", secret))
		}
	}

	// Create HTTP router with Chi
	router := httpplatform.NewRouter(cfg, dbManager, log)

	// Start server
	serverAddr := fmt.Sprintf("%s:%s", cfg.Host, cfg.Port)
	log.Info(ctx, "starting HTTP server with Chi router", 
		zap.String("address", serverAddr),
		zap.String("router", "chi"))

	server := &http.Server{
		Addr:    serverAddr,
		Handler: router,
	}

	// Start server in a goroutine
	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal(ctx, "failed to start server", zap.Error(err))
		}
	}()

	log.Info(ctx, "HTTP server started successfully", 
		zap.String("address", serverAddr),
		zap.Strings("endpoints", []string{
			"/",
			"/health",
			"/db/health",
			"/api/v1/wallets",
			"/api/v1/transactions",
		}))

	// Keep the main goroutine alive
	select {}
}
