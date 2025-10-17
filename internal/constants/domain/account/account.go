package account

import (
	"time"

	"github.com/gofrs/uuid"
	"gitlab.com/microservices3192527/wallet/internal/constants"
	"gitlab.com/microservices3192527/wallet/internal/constants/domain/account_number"
	user "gitlab.com/microservices3192527/wallet/internal/constants/domain/user"
)

type Account struct {
	ID        uuid.UUID  `json:"id"`
	CreatedAt time.Time  `json:"createdAt"`
	UpdatedAt time.Time  `json:"updatedAt"`
	DeletedAt *time.Time `json:"deletedAt"`
	IsDeleted bool       `json:"isDeleted"`

	FirstName   string    `json:"firstName"`
	MiddleName  string    `json:"middleName"`
	LastName    string    `json:"lastName"`
	BirthDate   time.Time `json:"birthDate"`
	Username    string    `json:"username"`
	Email       string    `json:"email"`
	PhoneNumber string    `json:"phoneNumber"`

	User      user.User             `json:"user"`
	KYCStatus constants.KYCStatus   `json:"kycStatus"`
	WalletId  string                `json:"walletId"`
	AccType   constants.AccountType `json:"accType"`

	Status       constants.AccountStatus `json:"status"`
	StatusReason string                  `json:"statusReason"`

	AccountNumbers []account_number.AccountNumber `json:"accountNumbers"`
}
