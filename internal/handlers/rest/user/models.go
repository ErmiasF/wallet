package user

import (
	"time"

	"github.com/gofrs/uuid"
	"gitlab.com/microservices3192527/wallet/internal/constants"
	"gitlab.com/microservices3192527/wallet/internal/constants/domain/user"
)

// CreateUserRequest represents the request payload for creating a user
// @Description Request payload for creating a new user
type CreateUserRequest struct {
	FirstName          string                       `json:"first_name" validate:"required,min=2,max=50" example:"John"`
	MiddleName         string                       `json:"middle_name,omitempty" validate:"omitempty,min=2,max=50" example:"Michael"`
	LastName           string                       `json:"last_name" validate:"required,min=2,max=50" example:"Doe"`
	BirthDate          time.Time                    `json:"birth_date" validate:"required" example:"1990-01-15T00:00:00Z"`
	Username           string                       `json:"username" validate:"required,min=3,max=30" example:"johndoe"`
	Email              string                       `json:"email" validate:"required,email" example:"john.doe@example.com"`
	PhoneNumber        string                       `json:"phone_number" validate:"required,e164" example:"+1234567890"`
	Address            string                       `json:"address" validate:"required,min=5,max=200" example:"123 Main St"`
	City               string                       `json:"city" validate:"required,min=2,max=50" example:"New York"`
	State              string                       `json:"state" validate:"required,min=2,max=50" example:"NY"`
	Zip                string                       `json:"zip" validate:"required,min=5,max=10" example:"10001"`
	Country            string                       `json:"country" validate:"required,min=2,max=50" example:"US"`
	ProfilePicture     string                       `json:"profile_picture,omitempty" validate:"omitempty,url" example:"https://example.com/profile.jpg"`
	LanguagePreference constants.LanguagePreference `json:"language_preference" validate:"required" example:"en"`
	Type               constants.UserType           `json:"type" validate:"required" example:"individual"`
}

// UpdateUserRequest represents the request payload for updating a user
// @Description Request payload for updating an existing user. Only provided fields will be updated.
type UpdateUserRequest struct {
	FirstName          *string                       `json:"first_name,omitempty" validate:"omitempty,min=2,max=50" example:"John"`
	MiddleName         *string                       `json:"middle_name,omitempty" validate:"omitempty,min=2,max=50" example:"Michael"`
	LastName           *string                       `json:"last_name,omitempty" validate:"omitempty,min=2,max=50" example:"Doe"`
	BirthDate          *time.Time                    `json:"birth_date,omitempty" validate:"omitempty" example:"1990-01-15T00:00:00Z"`
	Username           *string                       `json:"username,omitempty" validate:"omitempty,min=3,max=30" example:"johndoe"`
	Email              *string                       `json:"email,omitempty" validate:"omitempty,email" example:"john.doe@example.com"`
	PhoneNumber        *string                       `json:"phone_number,omitempty" validate:"omitempty,e164" example:"+1234567890"`
	Address            *string                       `json:"address,omitempty" validate:"omitempty,min=5,max=200" example:"123 Main St"`
	City               *string                       `json:"city,omitempty" validate:"omitempty,min=2,max=50" example:"New York"`
	State              *string                       `json:"state,omitempty" validate:"omitempty,min=2,max=50" example:"NY"`
	Zip                *string                       `json:"zip,omitempty" validate:"omitempty,min=5,max=10" example:"10001"`
	Country            *string                       `json:"country,omitempty" validate:"omitempty,min=2,max=50" example:"US"`
	LanguagePreference *constants.LanguagePreference `json:"language_preference,omitempty" validate:"omitempty" example:"en"`
}

// UpdateUserKYCStatusRequest represents the request payload for updating user KYC status
// @Description Request payload for updating user KYC status
type UpdateUserKYCStatusRequest struct {
	ID        uuid.UUID           `json:"id" validate:"required" example:"123e4567-e89b-12d3-a456-426614174000"`
	KYCStatus constants.KYCStatus `json:"kyc_status" validate:"required" example:"verified"`
}

// GetUserRequest represents the request payload for getting a user by ID
// @Description Request payload for getting a user by ID
type GetUserRequest struct {
	ID uuid.UUID `json:"id" validate:"required" example:"123e4567-e89b-12d3-a456-426614174000"`
}

// GetUserByEmailRequest represents the request payload for getting a user by email
// @Description Request payload for getting a user by email
type GetUserByEmailRequest struct {
	Email string `json:"email" validate:"required,email" example:"john.doe@example.com"`
}

// GetUserByPhoneNumberRequest represents the request payload for getting a user by phone number
// @Description Request payload for getting a user by phone number
type GetUserByPhoneNumberRequest struct {
	PhoneNumber string `json:"phone_number" validate:"required,e164" example:"+1234567890"`
}

// GetUserByUsernameRequest represents the request payload for getting a user by username
// @Description Request payload for getting a user by username
type GetUserByUsernameRequest struct {
	Username string `json:"username" validate:"required,min=3,max=30" example:"johndoe"`
}

// UserResponse represents the response payload for user data
// @Description Response payload containing user information
type UserResponse struct {
	ID                 uuid.UUID                    `json:"id" example:"123e4567-e89b-12d3-a456-426614174000"`
	CreatedAt          time.Time                    `json:"created_at" example:"2023-01-01T00:00:00Z"`
	UpdatedAt          time.Time                    `json:"updated_at" example:"2023-01-01T00:00:00Z"`
	DeletedAt          *time.Time                   `json:"deleted_at,omitempty" example:"2023-01-01T00:00:00Z"`
	IsDeleted          bool                         `json:"is_deleted" example:"false"`
	FirstName          string                       `json:"first_name" example:"John"`
	MiddleName         string                       `json:"middle_name,omitempty" example:"Michael"`
	LastName           string                       `json:"last_name" example:"Doe"`
	BirthDate          time.Time                    `json:"birth_date" example:"1990-01-15T00:00:00Z"`
	Username           string                       `json:"username" example:"johndoe"`
	Email              string                       `json:"email" example:"john.doe@example.com"`
	PhoneNumber        string                       `json:"phone_number" example:"+1234567890"`
	Address            string                       `json:"address" example:"123 Main St"`
	City               string                       `json:"city" example:"New York"`
	State              string                       `json:"state" example:"NY"`
	Zip                string                       `json:"zip" example:"10001"`
	Country            string                       `json:"country" example:"US"`
	ProfilePicture     string                       `json:"profile_picture,omitempty" example:"https://example.com/profile.jpg"`
	LanguagePreference constants.LanguagePreference `json:"language_preference" example:"en"`
	KYCStatus          constants.KYCStatus          `json:"kyc_status" example:"verified"`
	Level              constants.UserLevel          `json:"level" example:"standard"`
	Type               constants.UserType           `json:"type" example:"individual"`
}

// PaginatedUsersResponse represents the response payload for paginated users list
// @Description Response payload containing paginated list of users
type PaginatedUsersResponse struct {
	Users      []UserResponse `json:"users"`
	Total      int64          `json:"total" example:"100"`
	Page       int64          `json:"page" example:"1"`
	Limit      int64          `json:"limit" example:"10"`
	TotalPages int64          `json:"total_pages" example:"10"`
}

// Conversion functions
func toCreateUserDTO(req CreateUserRequest) user.CreateUserDTO {
	return user.CreateUserDTO{
		FirstName:          req.FirstName,
		MiddleName:         req.MiddleName,
		LastName:           req.LastName,
		BirthDate:          req.BirthDate,
		Username:           req.Username,
		Email:              req.Email,
		PhoneNumber:        req.PhoneNumber,
		Address:            req.Address,
		City:               req.City,
		State:              req.State,
		Zip:                req.Zip,
		Country:            req.Country,
		ProfilePicture:     req.ProfilePicture,
		LanguagePreference: req.LanguagePreference,
		Type:               req.Type,
	}
}

func toUpdateUserDTO(id uuid.UUID, req UpdateUserRequest, existingUser *user.User) user.UpdateUserDTO {
	dto := user.UpdateUserDTO{
		ID:                 id,
		FirstName:          existingUser.FirstName,
		MiddleName:         existingUser.MiddleName,
		LastName:           existingUser.LastName,
		BirthDate:          existingUser.BirthDate,
		Username:           existingUser.Username,
		Email:              existingUser.Email,
		PhoneNumber:        existingUser.PhoneNumber,
		Address:            existingUser.Address,
		City:               existingUser.City,
		State:              existingUser.State,
		Zip:                existingUser.Zip,
		Country:            existingUser.Country,
		ProfilePicture:     existingUser.ProfilePicture,
		LanguagePreference: existingUser.LanguagePreference,
		KycStatus:          existingUser.KYCStatus,
		Level:              existingUser.Level,
		Type:               existingUser.Type,
	}

	// Only update fields that are provided (non-nil pointers)
	if req.FirstName != nil {
		dto.FirstName = *req.FirstName
	}
	if req.MiddleName != nil {
		dto.MiddleName = *req.MiddleName
	}
	if req.LastName != nil {
		dto.LastName = *req.LastName
	}
	if req.BirthDate != nil {
		dto.BirthDate = *req.BirthDate
	}
	if req.Username != nil {
		dto.Username = *req.Username
	}
	if req.Email != nil {
		dto.Email = *req.Email
	}
	if req.PhoneNumber != nil {
		dto.PhoneNumber = *req.PhoneNumber
	}
	if req.Address != nil {
		dto.Address = *req.Address
	}
	if req.City != nil {
		dto.City = *req.City
	}
	if req.State != nil {
		dto.State = *req.State
	}
	if req.Zip != nil {
		dto.Zip = *req.Zip
	}
	if req.Country != nil {
		dto.Country = *req.Country
	}
	if req.LanguagePreference != nil {
		dto.LanguagePreference = *req.LanguagePreference
	}

	return dto
}

func toUserResponse(u *user.User) UserResponse {
	return UserResponse{
		ID:                 u.ID,
		CreatedAt:          u.CreatedAt,
		UpdatedAt:          u.UpdatedAt,
		DeletedAt:          u.DeletedAt,
		IsDeleted:          u.IsDeleted,
		FirstName:          u.FirstName,
		MiddleName:         u.MiddleName,
		LastName:           u.LastName,
		BirthDate:          u.BirthDate,
		Username:           u.Username,
		Email:              u.Email,
		PhoneNumber:        u.PhoneNumber,
		Address:            u.Address,
		City:               u.City,
		State:              u.State,
		Zip:                u.Zip,
		Country:            u.Country,
		ProfilePicture:     u.ProfilePicture,
		LanguagePreference: u.LanguagePreference,
		KYCStatus:          u.KYCStatus,
		Level:              u.Level,
		Type:               u.Type,
	}
}

func toPaginatedUserResponse(users []*user.User, total, page, limit, totalPages int64) PaginatedUsersResponse {
	userResponses := make([]UserResponse, len(users))
	for i, u := range users {
		userResponses[i] = toUserResponse(u)
	}

	return PaginatedUsersResponse{
		Users:      userResponses,
		Total:      total,
		Page:       page,
		Limit:      limit,
		TotalPages: totalPages,
	}
}
