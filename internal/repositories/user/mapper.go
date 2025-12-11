package user

import (
	"time"

	"github.com/gofrs/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"gitlab.com/microservices3192527/wallet/internal/constants"
	"gitlab.com/microservices3192527/wallet/internal/constants/domain/user"
	"gitlab.com/microservices3192527/wallet/internal/db"
)

func toCreateUserParam(dto user.CreateUserDTO) *db.CreateUserParams {
	return &db.CreateUserParams{
		FirstName:          dto.FirstName,
		MiddleName:         &dto.MiddleName,
		LastName:           dto.LastName,
		BirthDate:          pgtype.Date{Time: dto.BirthDate, Valid: true},
		Username:           dto.Username,
		Email:              dto.Email,
		PhoneNumber:        dto.PhoneNumber,
		Address:            &dto.Address,
		City:               &dto.City,
		State:              &dto.State,
		Zip:                &dto.Zip,
		Country:            dto.Country,
		ProfilePicture:     &dto.ProfilePicture,
		LanguagePreference: string(dto.LanguagePreference),
		KycStatus:          string(constants.KYCStatusPending), // Default KYC status
		Level:              string(constants.Level_1),          // Default user level
		Type:               string(dto.Type),
	}
}

func toDomain(dbUser db.User) *user.User {
	// Helper function to safely dereference string pointers
	safeString := func(s *string) string {
		if s == nil {
			return ""
		}
		return *s
	}

	// Helper function to safely dereference double time pointers
	safeDoubleTime := func(t **time.Time) *time.Time {
		if t == nil || *t == nil {
			return nil
		}
		return *t
	}

	return &user.User{
		ID:                 uuid.Must(uuid.FromString(dbUser.ID)),
		CreatedAt:          dbUser.CreatedAt,
		UpdatedAt:          dbUser.UpdatedAt,
		DeletedAt:          safeDoubleTime(dbUser.DeletedAt),
		IsDeleted:          dbUser.IsDeleted,
		FirstName:          dbUser.FirstName,
		MiddleName:         safeString(dbUser.MiddleName),
		LastName:           dbUser.LastName,
		BirthDate:          dbUser.BirthDate.Time,
		Username:           dbUser.Username,
		Email:              dbUser.Email,
		PhoneNumber:        dbUser.PhoneNumber,
		Address:            safeString(dbUser.Address),
		City:               safeString(dbUser.City),
		State:              safeString(dbUser.State),
		Zip:                safeString(dbUser.Zip),
		Country:            dbUser.Country,
		ProfilePicture:     safeString(dbUser.ProfilePicture),
		LanguagePreference: constants.LanguagePreference(dbUser.LanguagePreference),
		KYCStatus:          constants.KYCStatus(dbUser.KycStatus),
		Level:              constants.UserLevel(dbUser.Level),
		Type:               constants.UserType(dbUser.Type),
	}
}

func toUpdateUserParam(dto user.UpdateUserDTO) *db.UpdateUserParams {
	return &db.UpdateUserParams{
		ID:                 dto.ID.String(),
		FirstName:          dto.FirstName,
		MiddleName:         &dto.MiddleName,
		LastName:           dto.LastName,
		BirthDate:          pgtype.Date{Time: dto.BirthDate, Valid: true},
		Username:           dto.Username,
		Email:              dto.Email,
		PhoneNumber:        dto.PhoneNumber,
		Address:            &dto.Address,
		City:               &dto.City,
		State:              &dto.State,
		Zip:                &dto.Zip,
		Country:            dto.Country,
		ProfilePicture:     &dto.ProfilePicture,
		LanguagePreference: string(dto.LanguagePreference),
		KycStatus:          string(dto.KycStatus),
		Level:              string(dto.Level),
		Type:               string(dto.Type),
	}
}
