package user

import (
	"time"

	"github.com/gofrs/uuid"
	"gitlab.com/microservices3192527/wallet/internal/constants"
)

type CreateUserDTO struct {
	FirstName          string                       `json:"firstName"`
	MiddleName         string                       `json:"middleName"`
	LastName           string                       `json:"lastName"`
	BirthDate          time.Time                    `json:"birthDate"`
	Username           string                       `json:"userName"`
	Email              string                       `json:"email"`
	PhoneNumber        string                       `json:"phoneNumber"`
	Address            string                       `json:"address"`
	City               string                       `json:"city"`
	State              string                       `json:"state"`
	Zip                string                       `json:"zip"`
	Country            string                       `json:"country"`
	ProfilePicture     string                       `json:"profilePicture"`
	LanguagePreference constants.LanguagePreference `json:"languagePreference"`
	Type               constants.UserType           `json:"type"`
}

type UpdateUserDTO struct {
	ID                 uuid.UUID                    `json:"id"`
	FirstName          string                       `json:"firstName"`
	MiddleName         string                       `json:"middleName"`
	LastName           string                       `json:"lastName"`
	BirthDate          time.Time                    `json:"birthDate"`
	Username           string                       `json:"userName"`
	Email              string                       `json:"email"`
	PhoneNumber        string                       `json:"phoneNumber"`
	Address            string                       `json:"address"`
	City               string                       `json:"city"`
	State              string                       `json:"state"`
	Zip                string                       `json:"zip"`
	Country            string                       `json:"country"`
	ProfilePicture     string                       `json:"profilePicture"`
	LanguagePreference constants.LanguagePreference `json:"languagePreference"`
	KycStatus          constants.KYCStatus          `json:"kycStatus"`
	Level              constants.UserLevel          `json:"level"`
	Type               constants.UserType           `json:"type"`
}

type GetUserDTO struct {
	ID uuid.UUID `json:"id"`
}

type ListUserDTO struct {
	Limit  int `json:"limit"`
	Offset int `json:"offset"`
}

type DeleteUserDTO struct {
	ID string `json:"id"`
}

type UserDTO struct {
	ID          uuid.UUID                    `json:"id"`
	FirstName   string                       `json:"firstName"`
	MiddleName  string                       `json:"middleName"`
	LastName    string                       `json:"lastName"`
	BirthDate   time.Time                    `json:"birthDate"`
	Username    string                       `json:"username"`
	Email       string                       `json:"email"`
	PhoneNumber string                       `json:"phoneNumber"`
	Address     string                       `json:"address"`
	City        string                       `json:"city"`
	State       string                       `json:"state"`
	Zip         string                       `json:"zip"`
	Country     string                       `json:"country"`
	Language    constants.LanguagePreference `json:"languagePreference"`
	Type        constants.UserType           `json:"type"`
	KYCStatus   constants.KYCStatus          `json:"kycStatus"`
	Level       constants.UserLevel          `json:"level"`
	CreatedAt   time.Time                    `json:"createdAt"`
	UpdatedAt   time.Time                    `json:"updatedAt"`
	DeletedAt   *time.Time                   `json:"deletedAt"`
	IsDeleted   bool                         `json:"isDeleted"`
}

type PaginatedUsersResult struct {
	Users        []*User `json:"users"`
	Total        int64   `json:"total"`
	Page         int64   `json:"page"`
	Limit        int64   `json:"limit"`
	PreviousPage bool    `json:"previousPage"`
	NextPage     bool    `json:"nextPage"`
	FirstPage    bool    `json:"firstPage"`
	LastPage     bool    `json:"lastPage"`
	TotalPages   int64   `json:"totalPages"`
	TotalItems   int64   `json:"totalItems"`
	CurrentPage  int64   `json:"currentPage"`
}
