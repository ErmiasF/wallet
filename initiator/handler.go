package initiator

import (
	"gitlab.com/microservices3192527/wallet/config"
	"gitlab.com/microservices3192527/wallet/internal/handlers/rest/health"
	"gitlab.com/microservices3192527/wallet/internal/handlers/rest/user"
	"gitlab.com/microservices3192527/wallet/platform/kafka"
	"gitlab.com/microservices3192527/wallet/platform/keycloak"
	"gitlab.com/microservices3192527/wallet/platform/logger"
)

type HandlerLayer struct {
	userHandler   user.Handler
	healthHandler health.Handler
}

func NewHandler(serviceLayer *ServiceLayer, kafkaManager *kafka.KafkaManager, keycloakManager *keycloak.KeycloakManager, keycloakAdminClient *keycloak.KeycloakAdminClient, vaultConfig *config.VaultConfig, logger logger.Logger) *HandlerLayer {
	return &HandlerLayer{
		userHandler:   user.NewUserHandler(serviceLayer.UserService, logger),
		healthHandler: health.NewHealthHandler(serviceLayer.Database, kafkaManager, vaultConfig, logger),
	}
}
