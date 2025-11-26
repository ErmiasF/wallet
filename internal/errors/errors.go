package errors

import (
	"fmt"
	"net/http"
	"time"
)

// ErrorCode represents a structured error code
type ErrorCode string

// User-related error codes
const (
	// User validation errors
	ErrCodeUsernameExists      ErrorCode = "USER_001"
	ErrCodeEmailExists         ErrorCode = "USER_002"
	ErrCodePhoneExists         ErrorCode = "USER_003"
	ErrCodeInvalidEmail        ErrorCode = "USER_004"
	ErrCodeInvalidPhone        ErrorCode = "USER_005"
	ErrCodeRequiredField       ErrorCode = "USER_006"
	ErrCodeInvalidDateFormat   ErrorCode = "USER_007"
	ErrCodeInvalidEnumValue    ErrorCode = "USER_008"
	ErrCodeUserNotFound        ErrorCode = "USER_009"
	ErrCodeInvalidUserID       ErrorCode = "USER_010"

	// Database-related error codes
	ErrCodeDatabaseConnection  ErrorCode = "DB_001"
	ErrCodeConstraintViolation ErrorCode = "DB_002"
	ErrCodeTransactionFailed   ErrorCode = "DB_003"
	ErrCodeQueryTimeout        ErrorCode = "DB_004"
	ErrCodeDatabaseError       ErrorCode = "DB_005"

	// System-related error codes
	ErrCodeInternalServer      ErrorCode = "SYS_001"
	ErrCodeServiceUnavailable  ErrorCode = "SYS_002"
	ErrCodeInvalidRequest      ErrorCode = "SYS_003"
	
	// Authentication/Authorization error codes
	ErrCodeUnauthorized        ErrorCode = "AUTH_001"
	ErrCodeForbidden           ErrorCode = "AUTH_002"
)

// ErrorType represents the category of error
type ErrorType string

const (
	ErrorTypeValidation ErrorType = "validation"
	ErrorTypeConflict   ErrorType = "conflict"
	ErrorTypeNotFound   ErrorType = "not_found"
	ErrorTypeDatabase   ErrorType = "database"
	ErrorTypeSystem     ErrorType = "system"
	ErrorTypeAuth       ErrorType = "authentication"
)

// AppError represents a structured application error
type AppError struct {
	Code           ErrorCode              `json:"error_code"`
	Message        string                 `json:"message"`
	Details        map[string]interface{} `json:"details,omitempty"`
	HTTPStatus     int                    `json:"status"`
	Type           ErrorType              `json:"type"`
	RequestID      string                 `json:"request_id,omitempty"`
	Timestamp      time.Time              `json:"timestamp"`
	TechnicalError error                  `json:"-"` // Not serialized, for logging only
	Operation      string                 `json:"-"` // Not serialized, for logging only
	Service        string                 `json:"-"` // Not serialized, for logging only
}

// Error implements the error interface
func (e *AppError) Error() string {
	return e.Message
}

// WithDetails adds additional details to the error
func (e *AppError) WithDetails(details map[string]interface{}) *AppError {
	if e.Details == nil {
		e.Details = make(map[string]interface{})
	}
	for k, v := range details {
		e.Details[k] = v
	}
	return e
}

// WithRequestID adds request ID to the error
func (e *AppError) WithRequestID(requestID string) *AppError {
	e.RequestID = requestID
	return e
}

// WithTechnicalError adds technical error details for logging
func (e *AppError) WithTechnicalError(err error) *AppError {
	e.TechnicalError = err
	return e
}

// WithOperation adds operation context for logging
func (e *AppError) WithOperation(operation string) *AppError {
	e.Operation = operation
	return e
}

// WithService adds service context for logging
func (e *AppError) WithService(service string) *AppError {
	e.Service = service
	return e
}

// NewAppError creates a new application error
func NewAppError(code ErrorCode, message string) *AppError {
	errorDef := getErrorDefinition(code)
	return &AppError{
		Code:       code,
		Message:    message,
		HTTPStatus: errorDef.HTTPStatus,
		Type:       errorDef.Type,
		Timestamp:  time.Now().UTC(),
	}
}

// ErrorDefinition defines the structure of an error
type ErrorDefinition struct {
	HTTPStatus int
	Type       ErrorType
}

// getErrorDefinition returns the definition for an error code
func getErrorDefinition(code ErrorCode) ErrorDefinition {
	definitions := map[ErrorCode]ErrorDefinition{
		// User errors
		ErrCodeUsernameExists:    {HTTPStatus: http.StatusConflict, Type: ErrorTypeConflict},
		ErrCodeEmailExists:       {HTTPStatus: http.StatusConflict, Type: ErrorTypeConflict},
		ErrCodePhoneExists:       {HTTPStatus: http.StatusConflict, Type: ErrorTypeConflict},
		ErrCodeInvalidEmail:      {HTTPStatus: http.StatusBadRequest, Type: ErrorTypeValidation},
		ErrCodeInvalidPhone:      {HTTPStatus: http.StatusBadRequest, Type: ErrorTypeValidation},
		ErrCodeRequiredField:     {HTTPStatus: http.StatusBadRequest, Type: ErrorTypeValidation},
		ErrCodeInvalidDateFormat: {HTTPStatus: http.StatusBadRequest, Type: ErrorTypeValidation},
		ErrCodeInvalidEnumValue:  {HTTPStatus: http.StatusBadRequest, Type: ErrorTypeValidation},
		ErrCodeUserNotFound:      {HTTPStatus: http.StatusNotFound, Type: ErrorTypeNotFound},
		ErrCodeInvalidUserID:     {HTTPStatus: http.StatusBadRequest, Type: ErrorTypeValidation},

		// Database errors
		ErrCodeDatabaseConnection:  {HTTPStatus: http.StatusServiceUnavailable, Type: ErrorTypeDatabase},
		ErrCodeConstraintViolation: {HTTPStatus: http.StatusConflict, Type: ErrorTypeDatabase},
		ErrCodeTransactionFailed:   {HTTPStatus: http.StatusInternalServerError, Type: ErrorTypeDatabase},
		ErrCodeQueryTimeout:        {HTTPStatus: http.StatusServiceUnavailable, Type: ErrorTypeDatabase},
		ErrCodeDatabaseError:       {HTTPStatus: http.StatusInternalServerError, Type: ErrorTypeDatabase},

		// System errors
		ErrCodeInternalServer:     {HTTPStatus: http.StatusInternalServerError, Type: ErrorTypeSystem},
		ErrCodeServiceUnavailable: {HTTPStatus: http.StatusServiceUnavailable, Type: ErrorTypeSystem},
		ErrCodeInvalidRequest:     {HTTPStatus: http.StatusBadRequest, Type: ErrorTypeSystem},
		
		// Authentication/Authorization errors
		ErrCodeUnauthorized:       {HTTPStatus: http.StatusUnauthorized, Type: ErrorTypeAuth},
		ErrCodeForbidden:          {HTTPStatus: http.StatusForbidden, Type: ErrorTypeAuth},
	}

	if def, exists := definitions[code]; exists {
		return def
	}

	// Default to internal server error for unknown codes
	return ErrorDefinition{
		HTTPStatus: http.StatusInternalServerError,
		Type:       ErrorTypeSystem,
	}
}

// Predefined error constructors for common errors

// NewUsernameExistsError creates an error for duplicate username
func NewUsernameExistsError(username string) *AppError {
	return NewAppError(ErrCodeUsernameExists, fmt.Sprintf("Username '%s' is already taken. Please choose a different username.", username)).
		WithDetails(map[string]interface{}{
			"field": "username",
			"value": username,
		})
}

// NewEmailExistsError creates an error for duplicate email
func NewEmailExistsError(email string) *AppError {
	return NewAppError(ErrCodeEmailExists, fmt.Sprintf("Email '%s' is already registered. Please use a different email address.", email)).
		WithDetails(map[string]interface{}{
			"field": "email",
			"value": email,
		})
}

// NewPhoneExistsError creates an error for duplicate phone number
func NewPhoneExistsError(phone string) *AppError {
	return NewAppError(ErrCodePhoneExists, fmt.Sprintf("Phone number '%s' is already registered. Please use a different phone number.", phone)).
		WithDetails(map[string]interface{}{
			"field": "phone_number",
			"value": phone,
		})
}

// NewUserNotFoundError creates an error for user not found
func NewUserNotFoundError(userID string) *AppError {
	return NewAppError(ErrCodeUserNotFound, fmt.Sprintf("User with ID '%s' not found.", userID)).
		WithDetails(map[string]interface{}{
			"field": "user_id",
			"value": userID,
		})
}

// NewRequiredFieldError creates an error for missing required field
func NewRequiredFieldError(field string) *AppError {
	return NewAppError(ErrCodeRequiredField, fmt.Sprintf("Field '%s' is required.", field)).
		WithDetails(map[string]interface{}{
			"field": field,
		})
}

// NewInvalidEmailError creates an error for invalid email format
func NewInvalidEmailError(email string) *AppError {
	return NewAppError(ErrCodeInvalidEmail, fmt.Sprintf("Email '%s' has an invalid format.", email)).
		WithDetails(map[string]interface{}{
			"field": "email",
			"value": email,
		})
}

// NewInvalidPhoneError creates an error for invalid phone format
func NewInvalidPhoneError(phone string) *AppError {
	return NewAppError(ErrCodeInvalidPhone, fmt.Sprintf("Phone number '%s' has an invalid format.", phone)).
		WithDetails(map[string]interface{}{
			"field": "phone_number",
			"value": phone,
		})
}

// NewDatabaseError creates an error for database issues
func NewDatabaseError(operation string, err error) *AppError {
	return NewAppError(ErrCodeDatabaseError, "A database error occurred while processing your request.").
		WithTechnicalError(err).
		WithOperation(operation)
}

// NewInternalServerError creates an error for internal server issues
func NewInternalServerError(operation string, err error) *AppError {
	return NewAppError(ErrCodeInternalServer, "An unexpected error occurred. Please try again later.").
		WithTechnicalError(err).
		WithOperation(operation)
}

