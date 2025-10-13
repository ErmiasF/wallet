package config

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"gitlab.com/microservices3192527/wallet/platform/logger"
	"go.uber.org/zap"
)

func InitializePostgres(ctx context.Context, cfg *VaultConfig, log logger.Logger) (*pgxpool.Pool, error) {
	dsn := cfg.PostgresDSN()

	// Parse DSN into a tunable pool config
	poolCfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("parse pg dsn: %w", err)
	}

	// Pool tuning (adjust or expose via VaultConfig if needed)
	poolCfg.MinConns = 2
	poolCfg.MaxConns = 20
	poolCfg.MaxConnIdleTime = 10 * time.Minute
	poolCfg.MaxConnLifetime = 0
	poolCfg.HealthCheckPeriod = 30 * time.Second

	// Timeouts
	connectTimeout := 10 * time.Second
	poolCfg.ConnConfig.ConnectTimeout = connectTimeout

	ctx, cancel := context.WithTimeout(context.Background(), connectTimeout)
	defer cancel()

	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		return nil, fmt.Errorf("unable to create connection pool: %w", err)
	}

	// Verify we can actually talk to the DB
	pingCtx, pingCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer pingCancel()
	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("unable to connect to database: %w", err)
	}

	log.Info(ctx, "connected to database successfully",
		zap.String("host", cfg.PostgresURI),
		zap.String("port", cfg.PostgresPort),
		zap.String("database", cfg.PostgresDB),
	)
	return pool, nil
}

func DisconnectPostgres(ctx context.Context, pool *pgxpool.Pool, log logger.Logger) {
	if pool == nil {
		return
	}
	pool.Close()
	log.Info(ctx, "disconnected from database successfully")
}
