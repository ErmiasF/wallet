package account

import (
	"time"

	"github.com/gofrs/uuid"
	"gitlab.com/microservices3192527/wallet/internal/constants"
	"gitlab.com/microservices3192527/wallet/internal/constants/domain/account_number"
)

type CreateAccountDTO struct {
	User uuid.UUID `json:"user"`

	FirstName   string    `json:"firstName"`
	MiddleName  string    `json:"middleName"`
	LastName    string    `json:"lastName"`
	BirthDate   time.Time `json:"birthDate"`
	Username    string    `json:"username"`
	Email       string    `json:"email"`
	PhoneNumber string    `json:"phoneNumber"`

	KYCStatus constants.KYCStatus     `json:"kycStatus"`
	Type      constants.AccountType   `json:"type"`
	Status    constants.AccountStatus `json:"status"`
}

type UpdateAccountDTO struct {
	FirstName   string                  `json:"firstName"`
	MiddleName  string                  `json:"middleName"`
	LastName    string                  `json:"lastName"`
	BirthDate   time.Time               `json:"birthDate"`
	Username    string                  `json:"username"`
	Email       string                  `json:"email"`
	PhoneNumber string                  `json:"phoneNumber"`
	KYCStatus   constants.KYCStatus     `json:"kycStatus"`
	Type        constants.AccountType   `json:"type"`
	Status      constants.AccountStatus `json:"status"`
}

type GetAccountDTO struct {
	ID uuid.UUID `json:"id"`
}

type ListAccountDTO struct {
	Limit  int `json:"limit"`
	Offset int `json:"offset"`
}

type DeleteAccountDTO struct {
	ID uuid.UUID `json:"id"`
}

type AccountDTO struct {
	ID             uuid.UUID                      `json:"id"`
	FirstName      string                         `json:"firstName"`
	MiddleName     string                         `json:"middleName"`
	LastName       string                         `json:"lastName"`
	BirthDate      time.Time                      `json:"birthDate"`
	Username       string                         `json:"username"`
	Email          string                         `json:"email"`
	PhoneNumber    string                         `json:"phoneNumber"`
	KYCStatus      constants.KYCStatus            `json:"kycStatus"`
	Type           constants.AccountType          `json:"type"`
	Status         constants.AccountStatus        `json:"status"`
	StatusReason   string                         `json:"statusReason"`
	AccountNumbers []account_number.AccountNumber `json:"accountNumbers"`
	CreatedAt      time.Time                      `json:"createdAt"`
	UpdatedAt      time.Time                      `json:"updatedAt"`
	DeletedAt      *time.Time                     `json:"deletedAt"`
	IsDeleted      bool                           `json:"isDeleted"`
}
