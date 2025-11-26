package initiator

import (
	"context"
	"github.com/go-chi/chi/v5"
	"log"

	"gitlab.com/microservices3192527/wallet/cmd/server"
	"gitlab.com/microservices3192527/wallet/config"
	"gitlab.com/microservices3192527/wallet/platform/database"
	"gitlab.com/microservices3192527/wallet/platform/kafka"
	"gitlab.com/microservices3192527/wallet/platform/keycloak"
	"gitlab.com/microservices3192527/wallet/platform/logger"
	"go.uber.org/zap"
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

	// database initialization (removed - handled by DatabaseManager)

	// kafka initialization
	kafkaManager, err := kafka.NewKafkaManager(cfg, appLogger)
	if err != nil {
		appLogger.Fatal(ctx, "failed to initialize kafka", zap.Error(err))
	}
	defer kafkaManager.Close()

	// perform kafka health check
	err = kafkaManager.HealthCheck(ctx)
	if err != nil {
		appLogger.Warn(ctx, "kafka health check failed", zap.Error(err))
	} else {
		appLogger.Info(ctx, "kafka health check passed")
	}

	// start kafka consumer
	consumerHandler := kafka.NewDefaultConsumerHandler(appLogger)
	err = kafkaManager.StartConsumer(ctx, consumerHandler)
	if err != nil {
		appLogger.Warn(ctx, "failed to start kafka consumer", zap.Error(err))
	} else {
		appLogger.Info(ctx, "kafka consumer started successfully")
	}

	// database manager initialization
	dbManager, err := database.NewDatabaseManager(cfg, appLogger)
	if err != nil {
		appLogger.Fatal(ctx, "failed to initialize database manager", zap.Error(err))
	}

	// keycloak initialization
	keycloakManager, err := keycloak.NewKeycloakManager(cfg, appLogger)
	if err != nil {
		appLogger.Fatal(ctx, "failed to initialize keycloak manager", zap.Error(err))
	}

	// keycloak admin client initialization
	keycloakAdminClient, err := keycloak.NewKeycloakAdminClient(cfg, appLogger)
	if err != nil {
		appLogger.Warn(ctx, "failed to initialize keycloak admin client", zap.Error(err))
		// Continue without admin client - it's optional for basic operations
	}

	// persistence layer initialization
	persistenceLayer := NewPersistanceLayer(dbManager, appLogger)

	// service layer initialization
	serviceLayer := NewService(persistenceLayer, appLogger, *kafkaManager)

	// handler layer initialization
	handlerLayer := NewHandler(serviceLayer, kafkaManager, keycloakManager, keycloakAdminClient, cfg, appLogger)

	// router initialization
	router := chi.NewRouter()
	// initialize routes
	InitializeRoutes(router, handlerLayer, keycloakManager, appLogger)

	// http-server initialize
	srv := server.NewHttpServer(cfg, router)

	go func() {
		srv.Start(ctx, appLogger)
	}()

	srv.Shutdown(ctx, appLogger)
}
