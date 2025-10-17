package initiator

import (
	"gitlab.com/microservices3192527/wallet/internal/services/user"
	"gitlab.com/microservices3192527/wallet/platform/database"
	"gitlab.com/microservices3192527/wallet/platform/kafka"
	"gitlab.com/microservices3192527/wallet/platform/logger"
)

type ServiceLayer struct {
	UserService user.Service
	Database    *database.DatabaseManager
}

func NewService(persistanceLayer *PersistanceLayer, logger logger.Logger, kafkaManager kafka.KafkaManager) *ServiceLayer {
	return &ServiceLayer{
		UserService: user.NewUserService(persistanceLayer.UserRepository, logger, kafkaManager),
		Database:    persistanceLayer.Database,
	}
}
