package account_number

import (
	"time"

	"gitlab.com/microservices3192527/wallet/internal/constants"
	user "gitlab.com/microservices3192527/wallet/internal/constants/domain/user"
)

type AccountNumber struct {
	ID        string     `json:"id"`
	CreatedAt time.Time  `json:"createdAt"`
	UpdatedAt time.Time  `json:"updatedAt"`
	DeletedAt *time.Time `json:"deletedAt"`
	IsDeleted bool       `json:"isDeleted"`

	AccNumber string `json:"number"`
	IsPrimary bool   `json:"isPrimary"`
	IsDefault bool   `json:"isDefault"`
	IsActive  bool   `json:"isActive"`

	User           user.User              `json:"user"`
	Currency       constants.Currency     `json:"currency"`
	AccType        constants.AccountType  `json:"accType"`
	IdempotencyKey string                 `json:"idempotencyKey"`
	Metadata       map[string]interface{} `json:"metadata"`
}
