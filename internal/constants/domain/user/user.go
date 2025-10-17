package user

import (
	"github.com/gofrs/uuid"
	"time"

	"gitlab.com/microservices3192527/wallet/internal/constants"
)

type User struct {
	ID        uuid.UUID  `json:"id"`
	CreatedAt time.Time  `json:"createdAt"`
	UpdatedAt time.Time  `json:"updatedAt"`
	DeletedAt *time.Time `json:"deletedAt"`
	IsDeleted bool       `json:"isDeleted"`

	FirstName          string                       `json:"firstName"`
	MiddleName         string                       `json:"middleName"`
	LastName           string                       `json:"lastName"`
	BirthDate          time.Time                    `json:"birthDate"`
	Username           string                       `json:"username"`
	Email              string                       `json:"email"`
	PhoneNumber        string                       `json:"phoneNumber"`
	Address            string                       `json:"address"`
	City               string                       `json:"city"`
	State              string                       `json:"state"`
	Zip                string                       `json:"zip"`
	Country            string                       `json:"country"`
	ProfilePicture     string                       `json:"profilePicture"`
	LanguagePreference constants.LanguagePreference `json:"languagePreference"`
	KYCStatus          constants.KYCStatus          `json:"kycStatus"`
	Level              constants.UserLevel          `json:"level"`
	Type               constants.UserType           `json:"type"`
}
