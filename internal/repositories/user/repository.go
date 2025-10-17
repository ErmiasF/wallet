package user

import (
	"context"

	"go.uber.org/zap"

	"gitlab.com/microservices3192527/wallet/internal/constants"
	"gitlab.com/microservices3192527/wallet/internal/constants/domain/user"
	"gitlab.com/microservices3192527/wallet/internal/db"
	"gitlab.com/microservices3192527/wallet/internal/handlers/middleware"
	"gitlab.com/microservices3192527/wallet/platform/database"
	"gitlab.com/microservices3192527/wallet/platform/logger"
)

type Repository interface {
	ExecuteTx(ctx context.Context, fn func(txRepo Repository) error) error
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

type UserRepository struct {
	db      *database.DatabaseManager
	queries *db.Queries
	logger  logger.Logger
}

// CountUsers implements UserRepository.
func (u *UserRepository) CountUsers(ctx context.Context) (int64, error) {
	return u.queries.CountUsers(ctx)
}

// CreateUser implements UserRepository.
func (u *UserRepository) CreateUser(ctx context.Context, user user.CreateUserDTO) (*user.User, error) {
	param := toCreateUserParam(user)

	dbUser, err := u.queries.CreateUser(ctx, param)
	if err != nil {
		u.logger.Error(ctx, "failed to create user", zap.Error(err))
		return nil, err
	}

	return toDomain(*dbUser), nil
}

// DeleteUser implements UserRepository.
func (u *UserRepository) DeleteUser(ctx context.Context, id string) error {
	return u.queries.SoftDeleteUser(ctx, id)
}

// GetUserByEmail implements UserRepository.
func (u *UserRepository) GetUserByEmail(ctx context.Context, email string) (*user.User, error) {
	dbUser, err := u.queries.GetUserByEmail(ctx, email)

	if err != nil {
		u.logger.Error(ctx, "failed to get user by email", zap.Error(err))
		return nil, err
	}
	return toDomain(*dbUser), nil
}

// GetUserByID implements UserRepository.
func (u *UserRepository) GetUserByID(ctx context.Context, id string) (*user.User, error) {
	dbUser, err := u.queries.GetUserByID(ctx, id)

	if err != nil {
		u.logger.Error(ctx, "failed to get user by id", zap.Error(err))
		return nil, err
	}
	return toDomain(*dbUser), nil
}

// GetUserByPhoneNumber implements UserRepository.
func (u *UserRepository) GetUserByPhoneNumber(ctx context.Context, phoneNumber string) (*user.User, error) {
	dbUser, err := u.queries.GetUserByPhoneNumber(ctx, phoneNumber)

	if err != nil {
		u.logger.Error(ctx, "failed to get user by phone number", zap.Error(err))
		return nil, err
	}
	return toDomain(*dbUser), nil
}

// GetUserByUsername implements UserRepository.
func (u *UserRepository) GetUserByUsername(ctx context.Context, username string) (*user.User, error) {
	dbUser, err := u.queries.GetUserByUsername(ctx, username)

	if err != nil {
		u.logger.Error(ctx, "failed to get user by username", zap.Error(err))
		return nil, err
	}
	return toDomain(*dbUser), nil
}

// ListUsers implements UserRepository.
func (u *UserRepository) ListUsers(ctx context.Context, params middleware.FilterParams) (*user.PaginatedUsersResult, error) {
	// Calculate offset from page and limit
	offset := (params.Page - 1) * params.Limit

	// Extract filter values from FilterParams
	search := params.Search
	kycStatus := ""
	userType := ""
	userLevel := ""
	country := ""
	sortField := ""
	sortDirection := ""

	// Extract filters from the Filter map
	if params.Filter != nil {
		if kycFilter, exists := params.Filter["kyc_status"]; exists {
			if val, ok := kycFilter["eq"].(string); ok {
				kycStatus = val
			}
		}
		if typeFilter, exists := params.Filter["type"]; exists {
			if val, ok := typeFilter["eq"].(string); ok {
				userType = val
			}
		}
		if levelFilter, exists := params.Filter["level"]; exists {
			if val, ok := levelFilter["eq"].(string); ok {
				userLevel = val
			}
		}
		if countryFilter, exists := params.Filter["country"]; exists {
			if val, ok := countryFilter["eq"].(string); ok {
				country = val
			}
		}
	}

	// Extract sort parameters
	if len(params.Sort) > 0 {
		sortField = params.Sort[0].Field
		sortDirection = params.Sort[0].Direction
	}

	// Create filter parameters for both queries
	filterParams := &db.CountUsersWithFiltersParams{
		Column1: search,    // Search term
		Column2: kycStatus, // KYC status filter
		Column3: userType,  // User type filter
		Column4: userLevel, // User level filter
		Column5: country,   // Country filter
	}

	// Get total count first
	total, err := u.queries.CountUsersWithFilters(ctx, filterParams)
	if err != nil {
		u.logger.Error(ctx, "failed to count users with filters", zap.Error(err))
		return nil, err
	}

	// Get paginated results
	rows, err := u.queries.ListUsersWithFilters(ctx, &db.ListUsersWithFiltersParams{
		Column1: search,        // Search term
		Column2: kycStatus,     // KYC status filter
		Column3: userType,      // User type filter
		Column4: userLevel,     // User level filter
		Column5: country,       // Country filter
		Column6: sortField,     // Sort field
		Column7: sortDirection, // Sort direction
		Limit:   int32(params.Limit),
		Offset:  int32(offset),
	})

	if err != nil {
		u.logger.Error(ctx, "failed to list users with filters", zap.Error(err))
		return nil, err
	}

	var users []*user.User
	for _, dbUser := range rows {
		users = append(users, toDomain(*dbUser))
	}

	// Calculate pagination metadata
	totalPages := (total + params.Limit - 1) / params.Limit // Ceiling division

	result := &user.PaginatedUsersResult{
		Users:        users,
		Total:        total,
		Page:         params.Page,
		Limit:        params.Limit,
		PreviousPage: params.Page > 1,
		NextPage:     params.Page < totalPages,
		FirstPage:    params.Page == 1,
		LastPage:     params.Page == totalPages,
		TotalPages:   totalPages,
		TotalItems:   total,
		CurrentPage:  params.Page,
	}

	u.logger.Info(ctx, "listed users with filters",
		zap.String("search", search),
		zap.String("kyc_status", kycStatus),
		zap.String("type", userType),
		zap.String("level", userLevel),
		zap.String("country", country),
		zap.String("sort_field", sortField),
		zap.String("sort_direction", sortDirection),
		zap.Int64("page", params.Page),
		zap.Int64("limit", params.Limit),
		zap.Int64("total", total),
		zap.Int64("total_pages", totalPages),
		zap.Int("result_count", len(users)))

	return result, nil
}

// UpdateUser implements UserRepository.
func (u *UserRepository) UpdateUser(ctx context.Context, user user.UpdateUserDTO) (*user.User, error) {
	param := toUpdateUserParam(user)

	dbUser, err := u.queries.UpdateUser(ctx, param)
	if err != nil {
		u.logger.Error(ctx, "failed to update user", zap.Error(err))
		return nil, err
	}
	return toDomain(*dbUser), nil
}

// UpdateUserKYCStatus implements UserRepository.
func (u *UserRepository) UpdateUserKYCStatus(ctx context.Context, id string, kycStatus constants.KYCStatus) (*user.User, error) {

	dbUser, err := u.queries.UpdateUserKYCStatus(ctx, &db.UpdateUserKYCStatusParams{
		ID:        id,
		KycStatus: string(kycStatus),
	})
	if err != nil {
		u.logger.Error(ctx, "failed to update user kyc status", zap.Error(err))
		return nil, err
	}
	return toDomain(*dbUser), nil
}

func (u *UserRepository) ExecuteTx(ctx context.Context, fn func(txRepo Repository) error) error {
	tx, err := u.db.GetPool().Begin(ctx)
	if err != nil {
		u.logger.Error(ctx, "failed to begin transaction", zap.Error(err))
		return err
	}
	defer tx.Rollback(ctx)

	txRepo := &UserRepository{
		db:      u.db,
		queries: u.queries.WithTx(tx),
		logger:  u.logger,
	}

	if err := fn(txRepo); err != nil {
		u.logger.Error(ctx, "failed to execute transaction", zap.Error(err))
		return err
	}

	return tx.Commit(ctx)
}

func NewUserRepository(dbManager *database.DatabaseManager, logger logger.Logger) Repository {
	return &UserRepository{
		db:      dbManager,
		queries: db.New(dbManager.GetPool()),
		logger:  logger,
	}
}
