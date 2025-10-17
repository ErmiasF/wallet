package account_number

import (
	"time"

	"github.com/gofrs/uuid"
	"gitlab.com/microservices3192527/wallet/internal/constants"
	user "gitlab.com/microservices3192527/wallet/internal/constants/domain/user"
)

type CreateAccountNumberDTO struct {
	AccNumber      string                 `json:"number"`
	IsPrimary      bool                   `json:"isPrimary"`
	IsDefault      bool                   `json:"isDefault"`
	IsActive       bool                   `json:"isActive"`
	Currency       constants.Currency     `json:"currency"`
	Type           constants.AccountType  `json:"type"`
	User           user.User              `json:"user"`
	IdempotencyKey string                 `json:"idempotencyKey"`
	Metadata       map[string]interface{} `json:"metadata"`
}

type UpdateAccountNumberDTO struct {
	AccNumber      string                 `json:"number"`
	IsPrimary      bool                   `json:"isPrimary"`
	IsDefault      bool                   `json:"isDefault"`
	IsActive       bool                   `json:"isActive"`
	Currency       constants.Currency     `json:"currency"`
	Type           constants.AccountType  `json:"type"`
	IdempotencyKey string                 `json:"idempotencyKey"`
	Metadata       map[string]interface{} `json:"metadata"`
}

type GetAccountNumberDTO struct {
	ID uuid.UUID `json:"id"`
}

type ListAccountNumberDTO struct {
	Limit  int `json:"limit"`
	Offset int `json:"offset"`
}

type DeleteAccountNumberDTO struct {
	ID uuid.UUID `json:"id"`
}

type AccountNumberDTO struct {
	ID             uuid.UUID              `json:"id"`
	AccNumber      string                 `json:"number"`
	IsPrimary      bool                   `json:"isPrimary"`
	IsDefault      bool                   `json:"isDefault"`
	IsActive       bool                   `json:"isActive"`
	Currency       constants.Currency     `json:"currency"`
	Type           constants.AccountType  `json:"type"`
	IdempotencyKey string                 `json:"idempotencyKey"`
	Metadata       map[string]interface{} `json:"metadata"`
	CreatedAt      time.Time              `json:"createdAt"`
	UpdatedAt      time.Time              `json:"updatedAt"`
	DeletedAt      *time.Time             `json:"deletedAt"`
	IsDeleted      bool                   `json:"isDeleted"`
}
