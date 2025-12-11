package user

import (
	"encoding/json"
	"net/http"
	"regexp"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/gofrs/uuid"
	"gitlab.com/microservices3192527/wallet/internal/constants"
	apperrors "gitlab.com/microservices3192527/wallet/internal/errors"
	"gitlab.com/microservices3192527/wallet/internal/handlers/middleware"
	"gitlab.com/microservices3192527/wallet/internal/services/user"
	"gitlab.com/microservices3192527/wallet/platform/logger"
	"go.uber.org/zap"
)

type Handler interface {
	CreateUser(w http.ResponseWriter, req *http.Request)
	GetUser(w http.ResponseWriter, req *http.Request)
	UpdateUser(w http.ResponseWriter, req *http.Request)
	DeleteUser(w http.ResponseWriter, req *http.Request)
	ListUsers(w http.ResponseWriter, req *http.Request)
	GetUserByID(w http.ResponseWriter, req *http.Request)
	GetUserByEmail(w http.ResponseWriter, req *http.Request)
	GetUserByPhoneNumber(w http.ResponseWriter, req *http.Request)
	GetUserByUsername(w http.ResponseWriter, req *http.Request)
	UpdateUserKYCStatus(w http.ResponseWriter, req *http.Request)
}

type UserHandler struct {
	userService user.Service
	logger      logger.Logger
}

// CreateUser creates a new user
// @Summary      Create a new user
// @Description  Create a new user with the provided information
// @Tags         users
// @Accept       json
// @Produce      json
// @Param        user body CreateUserRequest true "User information"
// @Success      201 {object} middleware.SuccessResponse{data=UserResponse} "User created successfully"
// @Failure      400 {object} middleware.ErrorResponse "Bad request"
// @Failure      500 {object} middleware.ErrorResponse "Internal server error"
// @Router       /users [post]
func (u *UserHandler) CreateUser(w http.ResponseWriter, req *http.Request) {
	ctx := req.Context()
	var request CreateUserRequest

	if err := json.NewDecoder(req.Body).Decode(&request); err != nil {
		u.logger.Error(ctx, "failed to decode request", zap.Error(err))
		requestID := req.Context().Value(chimiddleware.RequestIDKey)
		var requestIDStr string
		if requestID != nil {
			requestIDStr = requestID.(string)
		}
		appErr := apperrors.NewAppError(apperrors.ErrCodeInvalidRequest, "Invalid request format. Please check your JSON syntax.").
			WithTechnicalError(err).
			WithOperation("CreateUser").
			WithRequestID(requestIDStr)
		u.handleAppError(w, req, appErr)
		return
	}

	createUserDTO := toCreateUserDTO(request)
	fetchedUser, err := u.userService.CreateUser(ctx, createUserDTO)

	if err != nil {
		// Check if it's already an AppError
		if appErr, ok := err.(*apperrors.AppError); ok {
			requestID := req.Context().Value(chimiddleware.RequestIDKey)
			var requestIDStr string
			if requestID != nil {
				requestIDStr = requestID.(string)
			}
			appErr = appErr.WithRequestID(requestIDStr)
			u.logger.Error(ctx, "failed to create user",
				zap.String("error_code", string(appErr.Code)),
				zap.String("message", appErr.Message),
				zap.Error(appErr.TechnicalError))
			u.handleAppError(w, req, appErr)
		} else {
			// Fallback for unexpected errors
			u.logger.Error(ctx, "failed to create user", zap.Error(err))
			requestID := req.Context().Value(chimiddleware.RequestIDKey)
			var requestIDStr string
			if requestID != nil {
				requestIDStr = requestID.(string)
			}
			appErr := apperrors.NewInternalServerError("CreateUser", err).
				WithRequestID(requestIDStr)
			u.handleAppError(w, req, appErr)
		}
		return
	}

	response := toUserResponse(fetchedUser)

	middleware.WriteJSONResponse(w, http.StatusCreated, "User created successfully", response)
}

// DeleteUser deletes a user by ID
// @Summary      Delete user
// @Description  Delete a user by their ID
// @Tags         users
// @Accept       json
// @Produce      json
// @Param        userID path string true "User ID"
// @Success      204 "User deleted successfully"
// @Failure      400 {object} middleware.ErrorResponse "Bad request"
// @Failure      404 {object} middleware.ErrorResponse "User not found"
// @Failure      500 {object} middleware.ErrorResponse "Internal server error"
// @Router       /users/{userID} [delete]
func (u *UserHandler) DeleteUser(w http.ResponseWriter, req *http.Request) {
	ctx := req.Context()
	userID := chi.URLParam(req, "userID")

	if userID == "" {
		requestID := req.Context().Value(chimiddleware.RequestIDKey)
		var requestIDStr string
		if requestID != nil {
			requestIDStr = requestID.(string)
		}
		appErr := apperrors.NewRequiredFieldError("userID").
			WithOperation("DeleteUser").
			WithRequestID(requestIDStr)
		u.handleAppError(w, req, appErr)
		return
	}

	err := u.userService.DeleteUser(ctx, userID)
	if err != nil {
		// Check if it's already an AppError
		if appErr, ok := err.(*apperrors.AppError); ok {
			requestID := req.Context().Value(chimiddleware.RequestIDKey)
			var requestIDStr string
			if requestID != nil {
				requestIDStr = requestID.(string)
			}
			appErr = appErr.WithRequestID(requestIDStr)
			u.logger.Error(ctx, "failed to delete user",
				zap.String("error_code", string(appErr.Code)),
				zap.String("message", appErr.Message),
				zap.Error(appErr.TechnicalError))
			u.handleAppError(w, req, appErr)
		} else {
			// Fallback for unexpected errors
			u.logger.Error(ctx, "failed to delete user", zap.Error(err))
			requestID := req.Context().Value(chimiddleware.RequestIDKey)
			var requestIDStr string
			if requestID != nil {
				requestIDStr = requestID.(string)
			}
			appErr := apperrors.NewInternalServerError("DeleteUser", err).
				WithRequestID(requestIDStr)
			u.handleAppError(w, req, appErr)
		}
		return
	}

	middleware.WriteJSONResponse(w, http.StatusNoContent, "User deleted successfully", nil)
}

// GetUser implements Handler.
// GetUser retrieves a user by ID from request body (legacy endpoint)
// @Summary      Get user by ID (legacy)
// @Description  Retrieve a user by their ID provided in the request body (legacy endpoint)
// @Tags         users
// @Accept       json
// @Produce      json
// @Param        user body GetUserRequest true "User ID"
// @Success      200 {object} middleware.SuccessResponse{data=UserResponse} "User retrieved successfully"
// @Failure      400 {object} middleware.ErrorResponse "Bad request"
// @Failure      404 {object} middleware.ErrorResponse "User not found"
// @Failure      500 {object} middleware.ErrorResponse "Internal server error"
// @Router       /users/get [post]
func (u *UserHandler) GetUser(w http.ResponseWriter, req *http.Request) {
	ctx := req.Context()
	var request GetUserRequest

	if err := json.NewDecoder(req.Body).Decode(&request); err != nil {
		u.logger.Error(ctx, "failed to decode request", zap.Error(err))
		appErr := middleware.NewAppError(middleware.ErrorTypeValidation, "failed to decode request").WithCause(err).WithOperation("GetUser")
		middleware.HandleError(w, req, appErr)
		return
	}

	fetchedUser, err := u.userService.GetUserByID(ctx, request.ID.String())
	if err != nil {
		u.logger.Error(ctx, "failed to get user", zap.Error(err))
		middleware.HandleError(w, req, err)
		return
	}

	response := toUserResponse(fetchedUser)
	middleware.WriteJSONResponse(w, http.StatusOK, "User fetched successfully", response)
}

// GetUserByEmail retrieves a user by their email address
// @Summary      Get user by email
// @Description  Retrieve a user by their email address
// @Tags         users
// @Accept       json
// @Produce      json
// @Param        email path string true "User email address"
// @Success      200 {object} middleware.SuccessResponse{data=UserResponse} "User retrieved successfully"
// @Failure      400 {object} middleware.ErrorResponse "Bad request"
// @Failure      404 {object} middleware.ErrorResponse "User not found"
// @Failure      500 {object} middleware.ErrorResponse "Internal server error"
// @Router       /users/by-email/{email} [get]
func (u *UserHandler) GetUserByEmail(w http.ResponseWriter, req *http.Request) {
	ctx := req.Context()
	email := chi.URLParam(req, "email")

	if email == "" {
		requestID := req.Context().Value(chimiddleware.RequestIDKey)
		var requestIDStr string
		if requestID != nil {
			requestIDStr = requestID.(string)
		}
		appErr := apperrors.NewRequiredFieldError("email").
			WithOperation("GetUserByEmail").
			WithRequestID(requestIDStr)
		u.handleAppError(w, req, appErr)
		return
	}

	// Validate email format
	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
	if !emailRegex.MatchString(email) {
		requestID := req.Context().Value(chimiddleware.RequestIDKey)
		var requestIDStr string
		if requestID != nil {
			requestIDStr = requestID.(string)
		}
		appErr := apperrors.NewInvalidEmailError(email).
			WithOperation("GetUserByEmail").
			WithRequestID(requestIDStr)
		u.handleAppError(w, req, appErr)
		return
	}

	fetchedUser, err := u.userService.GetUserByEmail(ctx, email)
	if err != nil {
		// Check if it's already an AppError
		if appErr, ok := err.(*apperrors.AppError); ok {
			requestID := req.Context().Value(chimiddleware.RequestIDKey)
			var requestIDStr string
			if requestID != nil {
				requestIDStr = requestID.(string)
			}
			appErr = appErr.WithRequestID(requestIDStr)
			u.logger.Error(ctx, "failed to get user by email",
				zap.String("error_code", string(appErr.Code)),
				zap.String("message", appErr.Message),
				zap.Error(appErr.TechnicalError))
			u.handleAppError(w, req, appErr)
		} else {
			// Fallback for unexpected errors
			u.logger.Error(ctx, "failed to get user by email", zap.Error(err))
			requestID := req.Context().Value(chimiddleware.RequestIDKey)
			var requestIDStr string
			if requestID != nil {
				requestIDStr = requestID.(string)
			}
			appErr := apperrors.NewInternalServerError("GetUserByEmail", err).
				WithRequestID(requestIDStr)
			u.handleAppError(w, req, appErr)
		}
		return
	}

	response := toUserResponse(fetchedUser)
	middleware.WriteJSONResponse(w, http.StatusOK, "User fetched successfully", response)
}

// GetUserByID gets a user by their ID
// @Summary      Get user by ID
// @Description  Retrieve a user by their unique identifier
// @Tags         users
// @Accept       json
// @Produce      json
// @Param        userID path string true "User ID"
// @Success      200 {object} middleware.SuccessResponse{data=UserResponse} "User retrieved successfully"
// @Failure      400 {object} middleware.ErrorResponse "Bad request"
// @Failure      404 {object} middleware.ErrorResponse "User not found"
// @Failure      500 {object} middleware.ErrorResponse "Internal server error"
// @Router       /users/{userID} [get]
func (u *UserHandler) GetUserByID(w http.ResponseWriter, req *http.Request) {
	ctx := req.Context()
	userID := chi.URLParam(req, "userID")

	if userID == "" {
		requestID := req.Context().Value(chimiddleware.RequestIDKey)
		var requestIDStr string
		if requestID != nil {
			requestIDStr = requestID.(string)
		}
		appErr := apperrors.NewRequiredFieldError("userID").
			WithOperation("GetUserByID").
			WithRequestID(requestIDStr)
		u.handleAppError(w, req, appErr)
		return
	}

	// Validate UUID format
	if _, err := uuid.FromString(userID); err != nil {
		requestID := req.Context().Value(chimiddleware.RequestIDKey)
		var requestIDStr string
		if requestID != nil {
			requestIDStr = requestID.(string)
		}
		appErr := apperrors.NewAppError(apperrors.ErrCodeInvalidUserID, "Invalid user ID format. User ID must be a valid UUID.").
			WithDetails(map[string]interface{}{"userID": userID}).
			WithOperation("GetUserByID").
			WithRequestID(requestIDStr)
		u.handleAppError(w, req, appErr)
		return
	}

	fetchedUser, err := u.userService.GetUserByID(ctx, userID)
	if err != nil {
		// Check if it's already an AppError
		if appErr, ok := err.(*apperrors.AppError); ok {
			requestID := req.Context().Value(chimiddleware.RequestIDKey)
			var requestIDStr string
			if requestID != nil {
				requestIDStr = requestID.(string)
			}
			appErr = appErr.WithRequestID(requestIDStr)
			u.logger.Error(ctx, "failed to get user by ID",
				zap.String("error_code", string(appErr.Code)),
				zap.String("message", appErr.Message),
				zap.Error(appErr.TechnicalError))
			u.handleAppError(w, req, appErr)
		} else {
			// Fallback for unexpected errors
			u.logger.Error(ctx, "failed to get user by ID", zap.Error(err))
			requestID := req.Context().Value(chimiddleware.RequestIDKey)
			var requestIDStr string
			if requestID != nil {
				requestIDStr = requestID.(string)
			}
			appErr := apperrors.NewInternalServerError("GetUserByID", err).
				WithRequestID(requestIDStr)
			u.handleAppError(w, req, appErr)
		}
		return
	}

	response := toUserResponse(fetchedUser)
	middleware.WriteJSONResponse(w, http.StatusOK, "User fetched successfully", response)
}

// GetUserByPhoneNumber retrieves a user by their phone number
// @Summary      Get user by phone number
// @Description  Retrieve a user by their phone number
// @Tags         users
// @Accept       json
// @Produce      json
// @Param        phoneNumber path string true "User phone number"
// @Success      200 {object} middleware.SuccessResponse{data=UserResponse} "User retrieved successfully"
// @Failure      400 {object} middleware.ErrorResponse "Bad request"
// @Failure      404 {object} middleware.ErrorResponse "User not found"
// @Failure      500 {object} middleware.ErrorResponse "Internal server error"
// @Router       /users/by-phone-number/{phoneNumber} [get]
func (u *UserHandler) GetUserByPhoneNumber(w http.ResponseWriter, req *http.Request) {
	ctx := req.Context()
	phoneNumber := chi.URLParam(req, "phoneNumber")

	if phoneNumber == "" {
		requestID := req.Context().Value(chimiddleware.RequestIDKey)
		var requestIDStr string
		if requestID != nil {
			requestIDStr = requestID.(string)
		}
		appErr := apperrors.NewRequiredFieldError("phoneNumber").
			WithOperation("GetUserByPhoneNumber").
			WithRequestID(requestIDStr)
		u.handleAppError(w, req, appErr)
		return
	}

	// Validate phone number format (E.164 format)
	phoneRegex := regexp.MustCompile(`^\+[1-9]\d{1,14}$`)
	if !phoneRegex.MatchString(phoneNumber) {
		requestID := req.Context().Value(chimiddleware.RequestIDKey)
		var requestIDStr string
		if requestID != nil {
			requestIDStr = requestID.(string)
		}
		appErr := apperrors.NewInvalidPhoneError(phoneNumber).
			WithOperation("GetUserByPhoneNumber").
			WithRequestID(requestIDStr)
		u.handleAppError(w, req, appErr)
		return
	}

	fetchedUser, err := u.userService.GetUserByPhoneNumber(ctx, phoneNumber)
	if err != nil {
		// Check if it's already an AppError
		if appErr, ok := err.(*apperrors.AppError); ok {
			requestID := req.Context().Value(chimiddleware.RequestIDKey)
			var requestIDStr string
			if requestID != nil {
				requestIDStr = requestID.(string)
			}
			appErr = appErr.WithRequestID(requestIDStr)
			u.logger.Error(ctx, "failed to get user by phone number",
				zap.String("error_code", string(appErr.Code)),
				zap.String("message", appErr.Message),
				zap.Error(appErr.TechnicalError))
			u.handleAppError(w, req, appErr)
		} else {
			// Fallback for unexpected errors
			u.logger.Error(ctx, "failed to get user by phone number", zap.Error(err))
			requestID := req.Context().Value(chimiddleware.RequestIDKey)
			var requestIDStr string
			if requestID != nil {
				requestIDStr = requestID.(string)
			}
			appErr := apperrors.NewInternalServerError("GetUserByPhoneNumber", err).
				WithRequestID(requestIDStr)
			u.handleAppError(w, req, appErr)
		}
		return
	}

	response := toUserResponse(fetchedUser)
	middleware.WriteJSONResponse(w, http.StatusOK, "User fetched successfully", response)
}

// GetUserByUsername retrieves a user by their username
// @Summary      Get user by username
// @Description  Retrieve a user by their username
// @Tags         users
// @Accept       json
// @Produce      json
// @Param        username path string true "User username"
// @Success      200 {object} middleware.SuccessResponse{data=UserResponse} "User retrieved successfully"
// @Failure      400 {object} middleware.ErrorResponse "Bad request"
// @Failure      404 {object} middleware.ErrorResponse "User not found"
// @Failure      500 {object} middleware.ErrorResponse "Internal server error"
// @Router       /users/by-username/{username} [get]
func (u *UserHandler) GetUserByUsername(w http.ResponseWriter, req *http.Request) {
	ctx := req.Context()
	username := chi.URLParam(req, "username")

	if username == "" {
		requestID := req.Context().Value(chimiddleware.RequestIDKey)
		var requestIDStr string
		if requestID != nil {
			requestIDStr = requestID.(string)
		}
		appErr := apperrors.NewRequiredFieldError("username").
			WithOperation("GetUserByUsername").
			WithRequestID(requestIDStr)
		u.handleAppError(w, req, appErr)
		return
	}

	// Validate username format (alphanumeric, underscore, hyphen, 3-30 characters)
	usernameRegex := regexp.MustCompile(`^[a-zA-Z0-9_-]{3,30}$`)
	if !usernameRegex.MatchString(username) {
		requestID := req.Context().Value(chimiddleware.RequestIDKey)
		var requestIDStr string
		if requestID != nil {
			requestIDStr = requestID.(string)
		}
		appErr := apperrors.NewAppError(apperrors.ErrCodeInvalidRequest, "Invalid username format. Username must be 3-30 characters long and contain only letters, numbers, underscores, and hyphens.").
			WithDetails(map[string]interface{}{"username": username}).
			WithOperation("GetUserByUsername").
			WithRequestID(requestIDStr)
		u.handleAppError(w, req, appErr)
		return
	}

	fetchedUser, err := u.userService.GetUserByUsername(ctx, username)
	if err != nil {
		// Check if it's already an AppError
		if appErr, ok := err.(*apperrors.AppError); ok {
			requestID := req.Context().Value(chimiddleware.RequestIDKey)
			var requestIDStr string
			if requestID != nil {
				requestIDStr = requestID.(string)
			}
			appErr = appErr.WithRequestID(requestIDStr)
			u.logger.Error(ctx, "failed to get user by username",
				zap.String("error_code", string(appErr.Code)),
				zap.String("message", appErr.Message),
				zap.Error(appErr.TechnicalError))
			u.handleAppError(w, req, appErr)
		} else {
			// Fallback for unexpected errors
			u.logger.Error(ctx, "failed to get user by username", zap.Error(err))
			requestID := req.Context().Value(chimiddleware.RequestIDKey)
			var requestIDStr string
			if requestID != nil {
				requestIDStr = requestID.(string)
			}
			appErr := apperrors.NewInternalServerError("GetUserByUsername", err).
				WithRequestID(requestIDStr)
			u.handleAppError(w, req, appErr)
		}
		return
	}

	response := toUserResponse(fetchedUser)
	middleware.WriteJSONResponse(w, http.StatusOK, "User fetched successfully", response)
}

// ListUsers retrieves a paginated list of users with filtering options
// @Summary      List users
// @Description  Retrieve a paginated list of users with optional filtering, searching, and sorting
// @Tags         users
// @Accept       json
// @Produce      json
// @Param        page query int false "Page number" default(1)
// @Param        limit query int false "Number of items per page" default(10)
// @Param        search query string false "Search term for name, email, username"
// @Param        kyc_status query string false "Filter by KYC status (NEW, PENDING, ON-REVIEW, VERIFIED, REJECTED)"
// @Param        type query string false "Filter by user type (PERSONAL, BUSINESS)"
// @Param        level query string false "Filter by user level (LEVEL_1, LEVEL_2, LEVEL_3)"
// @Param        country query string false "Filter by country code"
// @Param        sort_by query string false "Sort field (first_name, last_name, email, username, kyc_status, created_at)" default(created_at)
// @Param        sort_order query string false "Sort order (asc, desc)" Enums(asc, desc) default(desc)
// @Param        sort query string false "Alternative sort format: field with - prefix for desc (e.g., -created_at, name)"
// @Success      200 {object} middleware.SuccessResponse{data=PaginatedUsersResponse} "Users listed successfully"
// @Failure      400 {object} middleware.ErrorResponse "Bad request"
// @Failure      500 {object} middleware.ErrorResponse "Internal server error"
// @Router       /users [get]
func (u *UserHandler) ListUsers(w http.ResponseWriter, req *http.Request) {
	ctx := req.Context()

	// Parse query parameters for filtering and pagination
	params := ctx.Value(middleware.QueryParamsKey).(middleware.FilterParams)

	// Call service to get paginated users
	result, err := u.userService.ListUsers(ctx, params)
	if err != nil {
		// Check if it's already an AppError
		if appErr, ok := err.(*apperrors.AppError); ok {
			requestID := req.Context().Value(chimiddleware.RequestIDKey)
			var requestIDStr string
			if requestID != nil {
				requestIDStr = requestID.(string)
			}
			appErr = appErr.WithRequestID(requestIDStr)
			u.logger.Error(ctx, "failed to list users",
				zap.String("error_code", string(appErr.Code)),
				zap.String("message", appErr.Message),
				zap.Error(appErr.TechnicalError))
			u.handleAppError(w, req, appErr)
		} else {
			// Fallback for unexpected errors
			u.logger.Error(ctx, "failed to list users", zap.Error(err))
			requestID := req.Context().Value(chimiddleware.RequestIDKey)
			var requestIDStr string
			if requestID != nil {
				requestIDStr = requestID.(string)
			}
			appErr := apperrors.NewInternalServerError("ListUsers", err).
				WithRequestID(requestIDStr)
			u.handleAppError(w, req, appErr)
		}
		return
	}

	// Convert to response format
	response := toPaginatedUserResponse(result.Users, result.Total, result.Page, result.Limit, result.TotalPages)

	u.logger.Info(ctx, "successfully listed users",
		zap.Int64("total", result.Total),
		zap.Int64("page", result.Page),
		zap.Int64("limit", result.Limit),
		zap.Int64("total_pages", result.TotalPages),
		zap.Int("result_count", len(result.Users)))

	middleware.WriteJSONResponse(w, http.StatusOK, "Users listed successfully", response)
}

// UpdateUser updates an existing user
// @Summary      Update user
// @Description  Update an existing user's information
// @Tags         users
// @Accept       json
// @Produce      json
// @Param        userID path string true "User ID"
// @Param        user body UpdateUserRequest true "Updated user information"
// @Success      200 {object} middleware.SuccessResponse{data=UserResponse} "User updated successfully"
// @Failure      400 {object} middleware.ErrorResponse "Bad request"
// @Failure      404 {object} middleware.ErrorResponse "User not found"
// @Failure      500 {object} middleware.ErrorResponse "Internal server error"
// @Router       /users/{userID} [put]
func (u *UserHandler) UpdateUser(w http.ResponseWriter, req *http.Request) {
	ctx := req.Context()
	var request UpdateUserRequest

	userID := chi.URLParam(req, "userID")

	if userID == "" {
		requestID := req.Context().Value(chimiddleware.RequestIDKey)
		var requestIDStr string
		if requestID != nil {
			requestIDStr = requestID.(string)
		}
		appErr := apperrors.NewRequiredFieldError("userID").
			WithOperation("UpdateUser").
			WithRequestID(requestIDStr)
		u.handleAppError(w, req, appErr)
		return
	}

	// Validate UUID format
	if _, err := uuid.FromString(userID); err != nil {
		requestID := req.Context().Value(chimiddleware.RequestIDKey)
		var requestIDStr string
		if requestID != nil {
			requestIDStr = requestID.(string)
		}
		appErr := apperrors.NewAppError(apperrors.ErrCodeInvalidUserID, "Invalid user ID format. User ID must be a valid UUID.").
			WithDetails(map[string]interface{}{"userID": userID}).
			WithOperation("UpdateUser").
			WithRequestID(requestIDStr)
		u.handleAppError(w, req, appErr)
		return
	}

	if err := json.NewDecoder(req.Body).Decode(&request); err != nil {
		requestID := req.Context().Value(chimiddleware.RequestIDKey)
		var requestIDStr string
		if requestID != nil {
			requestIDStr = requestID.(string)
		}
		appErr := apperrors.NewAppError(apperrors.ErrCodeInvalidRequest, "Invalid request format. Please check your request body.").
			WithOperation("UpdateUser").
			WithRequestID(requestIDStr).
			WithTechnicalError(err)
		u.handleAppError(w, req, appErr)
		return
	}

	// Fetch existing user first to merge with partial update
	existingUser, err := u.userService.GetUserByID(ctx, userID)
	if err != nil {
		// Check if it's already an AppError
		if appErr, ok := err.(*apperrors.AppError); ok {
			requestID := req.Context().Value(chimiddleware.RequestIDKey)
			var requestIDStr string
			if requestID != nil {
				requestIDStr = requestID.(string)
			}
			appErr = appErr.WithRequestID(requestIDStr)
			u.logger.Error(ctx, "failed to get existing user for update",
				zap.String("error_code", string(appErr.Code)),
				zap.String("message", appErr.Message),
				zap.Error(appErr.TechnicalError))
			u.handleAppError(w, req, appErr)
		} else {
			// Fallback for unexpected errors
			u.logger.Error(ctx, "failed to get existing user for update", zap.Error(err))
			requestID := req.Context().Value(chimiddleware.RequestIDKey)
			var requestIDStr string
			if requestID != nil {
				requestIDStr = requestID.(string)
			}
			appErr := apperrors.NewInternalServerError("GetUserByID", err).
				WithRequestID(requestIDStr)
			u.handleAppError(w, req, appErr)
		}
		return
	}

	// Merge request with existing user data
	updateUserDTO := toUpdateUserDTO(uuid.Must(uuid.FromString(userID)), request, existingUser)
	fetchedUser, err := u.userService.UpdateUser(ctx, updateUserDTO)
	if err != nil {
		// Check if it's already an AppError
		if appErr, ok := err.(*apperrors.AppError); ok {
			requestID := req.Context().Value(chimiddleware.RequestIDKey)
			var requestIDStr string
			if requestID != nil {
				requestIDStr = requestID.(string)
			}
			appErr = appErr.WithRequestID(requestIDStr)
			u.logger.Error(ctx, "failed to update user",
				zap.String("error_code", string(appErr.Code)),
				zap.String("message", appErr.Message),
				zap.Error(appErr.TechnicalError))
			u.handleAppError(w, req, appErr)
		} else {
			// Fallback for unexpected errors
			u.logger.Error(ctx, "failed to update user", zap.Error(err))
			requestID := req.Context().Value(chimiddleware.RequestIDKey)
			var requestIDStr string
			if requestID != nil {
				requestIDStr = requestID.(string)
			}
			appErr := apperrors.NewInternalServerError("UpdateUser", err).
				WithRequestID(requestIDStr)
			u.handleAppError(w, req, appErr)
		}
		return
	}

	response := toUserResponse(fetchedUser)
	middleware.WriteJSONResponse(w, http.StatusOK, "User updated successfully", response)
}

// UpdateUserKYCStatus updates a user's KYC status
// @Summary      Update user KYC status
// @Description  Update the KYC (Know Your Customer) status of a user
// @Tags         users
// @Accept       json
// @Produce      json
// @Param        kyc body UpdateUserKYCStatusRequest true "KYC status update"
// @Success      200 {object} middleware.SuccessResponse{data=UserResponse} "KYC status updated successfully"
// @Failure      400 {object} middleware.ErrorResponse "Bad request"
// @Failure      404 {object} middleware.ErrorResponse "User not found"
// @Failure      500 {object} middleware.ErrorResponse "Internal server error"
// @Router       /users/kyc-status [put]
func (u *UserHandler) UpdateUserKYCStatus(w http.ResponseWriter, req *http.Request) {
	ctx := req.Context()
	var request UpdateUserKYCStatusRequest

	if err := json.NewDecoder(req.Body).Decode(&request); err != nil {
		requestID := req.Context().Value(chimiddleware.RequestIDKey)
		var requestIDStr string
		if requestID != nil {
			requestIDStr = requestID.(string)
		}
		appErr := apperrors.NewAppError(apperrors.ErrCodeInvalidRequest, "Invalid request format. Please check your request body.").
			WithOperation("UpdateUserKYCStatus").
			WithRequestID(requestIDStr).
			WithTechnicalError(err)
		u.handleAppError(w, req, appErr)
		return
	}

	// Validate KYC status
	validKYCStatuses := []string{"pending", "approved", "rejected"}
	isValidStatus := false
	for _, status := range validKYCStatuses {
		if string(request.KYCStatus) == status {
			isValidStatus = true
			break
		}
	}
	if !isValidStatus {
		requestID := req.Context().Value(chimiddleware.RequestIDKey)
		var requestIDStr string
		if requestID != nil {
			requestIDStr = requestID.(string)
		}
		appErr := apperrors.NewAppError(apperrors.ErrCodeInvalidEnumValue, "Invalid KYC status. Allowed values are: pending, approved, rejected.").
			WithDetails(map[string]interface{}{"status": request.KYCStatus}).
			WithOperation("UpdateUserKYCStatus").
			WithRequestID(requestIDStr)
		u.handleAppError(w, req, appErr)
		return
	}

	fetchedUser, err := u.userService.UpdateUserKYCStatus(ctx, request.ID.String(), constants.KYCStatus(request.KYCStatus))
	if err != nil {
		// Check if it's already an AppError
		if appErr, ok := err.(*apperrors.AppError); ok {
			requestID := req.Context().Value(chimiddleware.RequestIDKey)
			var requestIDStr string
			if requestID != nil {
				requestIDStr = requestID.(string)
			}
			appErr = appErr.WithRequestID(requestIDStr)
			u.logger.Error(ctx, "failed to update user kyc status",
				zap.String("error_code", string(appErr.Code)),
				zap.String("message", appErr.Message),
				zap.Error(appErr.TechnicalError))
			u.handleAppError(w, req, appErr)
		} else {
			// Fallback for unexpected errors
			u.logger.Error(ctx, "failed to update user kyc status", zap.Error(err))
			requestID := req.Context().Value(chimiddleware.RequestIDKey)
			var requestIDStr string
			if requestID != nil {
				requestIDStr = requestID.(string)
			}
			appErr := apperrors.NewInternalServerError("UpdateUserKYCStatus", err).
				WithRequestID(requestIDStr)
			u.handleAppError(w, req, appErr)
		}
		return
	}

	response := toUserResponse(fetchedUser)
	middleware.WriteJSONResponse(w, http.StatusOK, "User kyc status updated successfully", response)
}

// handleAppError handles AppError responses with proper formatting
func (u *UserHandler) handleAppError(w http.ResponseWriter, req *http.Request, appErr *apperrors.AppError) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(appErr.HTTPStatus)

	response := map[string]interface{}{
		"status":     appErr.HTTPStatus,
		"error_code": string(appErr.Code),
		"message":    appErr.Message,
		"timestamp":  appErr.Timestamp.Format("2006-01-02T15:04:05.000000000Z"),
		"path":       req.URL.Path,
		"method":     req.Method,
	}

	if appErr.Details != nil {
		response["details"] = appErr.Details
	}

	if appErr.RequestID != "" {
		response["request_id"] = appErr.RequestID
	}

	if appErr.Operation != "" {
		response["operation"] = appErr.Operation
	}

	json.NewEncoder(w).Encode(response)
}

func NewUserHandler(userService user.Service, logger logger.Logger) Handler {
	return &UserHandler{
		userService: userService,
		logger:      logger,
	}
}
