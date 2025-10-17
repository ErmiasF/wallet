package user

import (
	"context"
	"errors"
	"regexp"
	"strings"

	"github.com/jackc/pgx/v5"
	"gitlab.com/microservices3192527/wallet/internal/constants"
	"gitlab.com/microservices3192527/wallet/internal/constants/domain/user"
	apperrors "gitlab.com/microservices3192527/wallet/internal/errors"
	"gitlab.com/microservices3192527/wallet/internal/handlers/middleware"
	userRepo "gitlab.com/microservices3192527/wallet/internal/repositories/user"
	"gitlab.com/microservices3192527/wallet/platform/kafka"
	"gitlab.com/microservices3192527/wallet/platform/logger"
	"go.uber.org/zap"
)

var serviceName = "user-service"

var (
	ErrUserNotFound      = errors.New("user not found")
	ErrUserAlreadyExists = errors.New("user already exists")

	// Email validation regex
	emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
	// Phone validation regex (E.164 format)
	phoneRegex = regexp.MustCompile(`^\+[1-9]\d{1,14}$`)
)

type Service interface {
	CreateUser(ctx context.Context, user user.CreateUserDTO) (*user.User, error)
	GetUserByID(ctx context.Context, id string) (*user.User, error)
	GetUserByEmail(ctx context.Context, email string) (*user.User, error)
	GetUserByPhoneNumber(ctx context.Context, phoneNumber string) (*user.User, error)
	GetUserByUsername(ctx context.Context, username string) (*user.User, error)
	ListUsers(ctx context.Context, params middleware.FilterParams) (*user.PaginatedUsersResult, error)
	UpdateUser(ctx context.Context, user user.UpdateUserDTO) (*user.User, error)
	DeleteUser(ctx context.Context, id string) error
	CountUsers(ctx context.Context) (int64, error)
	UpdateUserKYCStatus(ctx context.Context, id string, kycStatus constants.KYCStatus) (*user.User, error)
}

type UserService struct {
	userRepo     userRepo.Repository
	logger       logger.Logger
	kafkaManager kafka.KafkaManager
}

// CountUsers implements Service.
func (u *UserService) CountUsers(ctx context.Context) (int64, error) {
	return u.userRepo.CountUsers(ctx)
}

// CreateUser implements Service.
// validateCreateUserRequest validates the user creation request
func (u *UserService) validateCreateUserRequest(ctx context.Context, userDTO user.CreateUserDTO) error {
	// Validate required fields
	if strings.TrimSpace(userDTO.FirstName) == "" {
		return apperrors.NewRequiredFieldError("first_name")
	}
	if strings.TrimSpace(userDTO.LastName) == "" {
		return apperrors.NewRequiredFieldError("last_name")
	}
	if strings.TrimSpace(userDTO.Username) == "" {
		return apperrors.NewRequiredFieldError("username")
	}
	if strings.TrimSpace(userDTO.Email) == "" {
		return apperrors.NewRequiredFieldError("email")
	}
	if strings.TrimSpace(userDTO.PhoneNumber) == "" {
		return apperrors.NewRequiredFieldError("phone_number")
	}
	if strings.TrimSpace(userDTO.Country) == "" {
		return apperrors.NewRequiredFieldError("country")
	}

	// Validate email format
	if !emailRegex.MatchString(userDTO.Email) {
		return apperrors.NewInvalidEmailError(userDTO.Email)
	}

	// Validate phone format
	if !phoneRegex.MatchString(userDTO.PhoneNumber) {
		return apperrors.NewInvalidPhoneError(userDTO.PhoneNumber)
	}

	// Check for existing username
	existingUser, err := u.userRepo.GetUserByUsername(ctx, userDTO.Username)
	if err == nil && existingUser != nil {
		return apperrors.NewUsernameExistsError(userDTO.Username)
	}

	// Check for existing email
	existingUser, err = u.userRepo.GetUserByEmail(ctx, userDTO.Email)
	if err == nil && existingUser != nil {
		return apperrors.NewEmailExistsError(userDTO.Email)
	}

	// Check for existing phone number
	existingUser, err = u.userRepo.GetUserByPhoneNumber(ctx, userDTO.PhoneNumber)
	if err == nil && existingUser != nil {
		return apperrors.NewPhoneExistsError(userDTO.PhoneNumber)
	}

	return nil
}

func (u *UserService) CreateUser(ctx context.Context, userDTO user.CreateUserDTO) (*user.User, error) {
	// Pre-validate the request
	if err := u.validateCreateUserRequest(ctx, userDTO); err != nil {
		// If it's already an AppError, return it directly
		if appErr, ok := err.(*apperrors.AppError); ok {
			return nil, appErr.WithService(serviceName).WithOperation("CreateUser")
		}
		// Otherwise, wrap it
		return nil, apperrors.NewInternalServerError("CreateUser", err).WithService(serviceName)
	}

	var createdUser *user.User

	// Execute user creation within a transaction
	err := u.userRepo.ExecuteTx(ctx, func(txRepo userRepo.Repository) error {
		// Create the user within the transaction
		user, err := txRepo.CreateUser(ctx, userDTO)
		if err != nil {
			u.logger.Error(ctx, "failed to create user in transaction", zap.Error(err))
			return err
		}

		createdUser = user
		return nil
	})

	if err != nil {
		u.logger.Error(ctx, "failed to create user", zap.Error(err))
		// Parse database error and return appropriate AppError
		dbParser := apperrors.NewDatabaseErrorParser()
		return nil, dbParser.ParseError("CreateUser", err).WithService(serviceName)
	}

	// Publish event after successful transaction
	if err := u.kafkaManager.PublishUserEvent(ctx, kafka.EventUserCreated, createdUser.ID.String(), createdUser); err != nil {
		u.logger.Warn(ctx, "failed to publish user created event", zap.Error(err))
		// Don't fail the operation if event publishing fails
	}

	u.logger.Info(ctx, "user created successfully",
		zap.String("user_id", createdUser.ID.String()),
		zap.String("email", createdUser.Email),
		zap.String("username", createdUser.Username))

	return createdUser, nil
}

// DeleteUser implements Service.
func (u *UserService) DeleteUser(ctx context.Context, id string) error {
	// Execute user deletion within a transaction
	err := u.userRepo.ExecuteTx(ctx, func(txRepo userRepo.Repository) error {
		// Delete the user within the transaction
		err := txRepo.DeleteUser(ctx, id)
		if err != nil {
			u.logger.Error(ctx, "failed to delete user in transaction", zap.Error(err))
			return err
		}
		return nil
	})

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			u.logger.Error(ctx, "user not found for deletion", zap.Error(err))
			return apperrors.NewUserNotFoundError(id).
				WithOperation("DeleteUser").
				WithService(serviceName).
				WithTechnicalError(err)
		}
		u.logger.Error(ctx, "failed to delete user", zap.Error(err))
		return apperrors.NewInternalServerError("DeleteUser", err).
			WithService(serviceName)
	}

	// Publish event after successful transaction
	if err := u.kafkaManager.PublishUserEvent(ctx, kafka.EventUserDeleted, id, nil); err != nil {
		u.logger.Warn(ctx, "failed to publish user deleted event", zap.Error(err))
		// Don't fail the operation if event publishing fails
	}

	u.logger.Info(ctx, "user deleted successfully", zap.String("user_id", id))

	return nil
}

// GetUserByEmail implements Service.
func (u *UserService) GetUserByEmail(ctx context.Context, email string) (*user.User, error) {
	user, err := u.userRepo.GetUserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			u.logger.Error(ctx, "user not found by email", zap.Error(err))
			return nil, apperrors.NewUserNotFoundError(email).
				WithOperation("GetUserByEmail").
				WithService(serviceName).
				WithTechnicalError(err)
		}
		u.logger.Error(ctx, "failed to get user by email", zap.Error(err))
		return nil, apperrors.NewInternalServerError("GetUserByEmail", err).
			WithService(serviceName)
	}

	return user, nil
}

// GetUserByID implements Service.
func (u *UserService) GetUserByID(ctx context.Context, id string) (*user.User, error) {
	user, err := u.userRepo.GetUserByID(ctx, id)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			u.logger.Error(ctx, "user not found", zap.Error(err))
			return nil, apperrors.NewUserNotFoundError(id).
				WithOperation("GetUserByID").
				WithService(serviceName).
				WithTechnicalError(err)
		}
		u.logger.Error(ctx, "failed to get user by id", zap.Error(err))
		return nil, apperrors.NewInternalServerError("GetUserByID", err).
			WithService(serviceName)
	}
	return user, nil
}

// GetUserByPhoneNumber implements Service.
func (u *UserService) GetUserByPhoneNumber(ctx context.Context, phoneNumber string) (*user.User, error) {
	user, err := u.userRepo.GetUserByPhoneNumber(ctx, phoneNumber)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			u.logger.Error(ctx, "user not found by phone number", zap.Error(err))
			return nil, apperrors.NewUserNotFoundError(phoneNumber).
				WithOperation("GetUserByPhoneNumber").
				WithService(serviceName).
				WithTechnicalError(err)
		}
		u.logger.Error(ctx, "failed to get user by phone number", zap.Error(err))
		return nil, apperrors.NewInternalServerError("GetUserByPhoneNumber", err).
			WithService(serviceName)
	}
	return user, nil
}

// GetUserByUsername implements Service.
func (u *UserService) GetUserByUsername(ctx context.Context, username string) (*user.User, error) {
	user, err := u.userRepo.GetUserByUsername(ctx, username)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			u.logger.Error(ctx, "user not found by username", zap.Error(err))
			return nil, apperrors.NewUserNotFoundError(username).
				WithOperation("GetUserByUsername").
				WithService(serviceName).
				WithTechnicalError(err)
		}
		u.logger.Error(ctx, "failed to get user by username", zap.Error(err))
		return nil, apperrors.NewInternalServerError("GetUserByUsername", err).
			WithService(serviceName)
	}
	return user, nil
}

// ListUsers implements Service.
func (u *UserService) ListUsers(ctx context.Context, params middleware.FilterParams) (*user.PaginatedUsersResult, error) {
	result, err := u.userRepo.ListUsers(ctx, params)
	if err != nil {
		u.logger.Error(ctx, "failed to list users", zap.Error(err))
		return nil, middleware.NewInternalError("failed to list users", err).WithService(serviceName).WithOperation("ListUsers").WithCause(err)
	}
	return result, nil
}

// UpdateUser implements Service.
func (u *UserService) UpdateUser(ctx context.Context, user user.UpdateUserDTO) (*user.User, error) {
	updatedUser, err := u.userRepo.UpdateUser(ctx, user)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			u.logger.Error(ctx, "user not found for update", zap.Error(err))
			return nil, apperrors.NewUserNotFoundError(user.ID.String()).
				WithOperation("UpdateUser").
				WithService(serviceName).
				WithTechnicalError(err)
		}
		u.logger.Error(ctx, "failed to update user", zap.Error(err))
		return nil, apperrors.NewInternalServerError("UpdateUser", err).
			WithService(serviceName)
	}
	return updatedUser, nil
}

// UpdateUserKYCStatus implements Service.
func (u *UserService) UpdateUserKYCStatus(ctx context.Context, id string, kycStatus constants.KYCStatus) (*user.User, error) {
	updatedUser, err := u.userRepo.UpdateUserKYCStatus(ctx, id, kycStatus)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			u.logger.Error(ctx, "user not found for KYC status update", zap.Error(err))
			return nil, apperrors.NewUserNotFoundError(id).
				WithOperation("UpdateUserKYCStatus").
				WithService(serviceName).
				WithTechnicalError(err)
		}
		u.logger.Error(ctx, "failed to update user kyc status", zap.Error(err))
		return nil, apperrors.NewInternalServerError("UpdateUserKYCStatus", err).
			WithService(serviceName)
	}

	u.kafkaManager.PublishUserEvent(ctx, kafka.EventUserKYCStatusUpdated, id, updatedUser)
	u.logger.Info(ctx, "user kyc status updated successfully", zap.String("user_id", id), zap.String("kyc_status", string(kycStatus)))

	return updatedUser, nil
}

func NewUserService(userRepo userRepo.Repository, logger logger.Logger, kafkaManager kafka.KafkaManager) Service {
	return &UserService{
		userRepo:     userRepo,
		logger:       logger,
		kafkaManager: kafkaManager,
	}
}
