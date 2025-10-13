package initiator

import (
	"context"
	"gitlab.com/microservices3192527/wallet/cmd/server"
	"gitlab.com/microservices3192527/wallet/config"
	"gitlab.com/microservices3192527/wallet/platform/http"
	"gitlab.com/microservices3192527/wallet/platform/logger"
	"go.uber.org/zap"
	"log"
)

func Init(ctx context.Context) {
	// logger initialization
	zapConfig := zap.NewProductionConfig()
	zapLogger, err := zapConfig.Build(zap.AddCallerSkip(1))

	if err != nil {
		log.Fatal(ctx, "failed to initialize logger", zap.Error(err))
	}

	appLogger := logger.NewLogger(zapLogger, logger.Options{})

	// config initialization
	cfg, err := config.LoadVault(appLogger)

	if err != nil {
		appLogger.Fatal(ctx, "failed to initialize config", zap.Error(err))
	}

	// vault initialization
	err = cfg.InitializeVaultClient()

	if err != nil {
		appLogger.Fatal(ctx, "failed to initialize vault", zap.Error(err))
	}

	// database initialization
	pool, err := config.InitializePostgres(ctx, cfg, appLogger)
	if err != nil {
		appLogger.Fatal(ctx, "failed to initialize database", zap.Error(err))
	}

	router := http.NewRouter(cfg, pool)

	// http-server initialize
	srv := server.NewHttpServer(cfg, router)

	go func() {
		srv.Start(ctx, router)
	}()

	srv.Shutdown(ctx, appLogger)
}
