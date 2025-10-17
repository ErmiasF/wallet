package initiator

import (
	"gitlab.com/microservices3192527/wallet/internal/repositories/user"
	"gitlab.com/microservices3192527/wallet/platform/database"
	"gitlab.com/microservices3192527/wallet/platform/logger"
)

type PersistanceLayer struct {
	UserRepository user.Repository
	Database       *database.DatabaseManager
}

func NewPersistanceLayer(dbManager *database.DatabaseManager, logger logger.Logger) *PersistanceLayer {
	return &PersistanceLayer{
		UserRepository: user.NewUserRepository(dbManager, logger),
		Database:       dbManager,
	}
}
