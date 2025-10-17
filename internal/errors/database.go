package errors

import (
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"
)

// DatabaseErrorParser handles parsing of PostgreSQL errors
type DatabaseErrorParser struct{}

// NewDatabaseErrorParser creates a new database error parser
func NewDatabaseErrorParser() *DatabaseErrorParser {
	return &DatabaseErrorParser{}
}

// ParseError parses a database error and returns an appropriate AppError
func (p *DatabaseErrorParser) ParseError(operation string, err error) *AppError {
	if err == nil {
		return nil
	}

	// Handle pgx errors
	if pgErr, ok := err.(*pgconn.PgError); ok {
		return p.parsePgError(operation, pgErr)
	}

	// Handle connection errors
	if strings.Contains(err.Error(), "connection") {
		return NewAppError(ErrCodeDatabaseConnection, "Database connection failed. Please try again later.").
			WithTechnicalError(err).
			WithOperation(operation)
	}

	// Handle timeout errors
	if strings.Contains(err.Error(), "timeout") {
		return NewAppError(ErrCodeQueryTimeout, "Database query timed out. Please try again later.").
			WithTechnicalError(err).
			WithOperation(operation)
	}

	// Default database error
	return NewDatabaseError(operation, err)
}

// parsePgError parses PostgreSQL specific errors
func (p *DatabaseErrorParser) parsePgError(operation string, pgErr *pgconn.PgError) *AppError {
	switch pgErr.Code {
	case "23505": // unique_violation
		return p.parseUniqueViolation(operation, pgErr)
	case "23503": // foreign_key_violation
		return NewAppError(ErrCodeConstraintViolation, "Referenced record does not exist.").
			WithTechnicalError(pgErr).
			WithOperation(operation).
			WithDetails(map[string]interface{}{
				"constraint": pgErr.ConstraintName,
				"table":      pgErr.TableName,
			})
	case "23502": // not_null_violation
		return NewAppError(ErrCodeRequiredField, fmt.Sprintf("Required field '%s' cannot be null.", pgErr.ColumnName)).
			WithTechnicalError(pgErr).
			WithOperation(operation).
			WithDetails(map[string]interface{}{
				"field":      pgErr.ColumnName,
				"table":      pgErr.TableName,
				"constraint": pgErr.ConstraintName,
			})
	case "23514": // check_violation
		return NewAppError(ErrCodeInvalidEnumValue, fmt.Sprintf("Invalid value for field '%s'.", pgErr.ColumnName)).
			WithTechnicalError(pgErr).
			WithOperation(operation).
			WithDetails(map[string]interface{}{
				"field":      pgErr.ColumnName,
				"table":      pgErr.TableName,
				"constraint": pgErr.ConstraintName,
			})
	case "08006": // connection_failure
		return NewAppError(ErrCodeDatabaseConnection, "Database connection failed. Please try again later.").
			WithTechnicalError(pgErr).
			WithOperation(operation)
	case "40001": // serialization_failure
		return NewAppError(ErrCodeTransactionFailed, "Transaction failed due to concurrent modification. Please try again.").
			WithTechnicalError(pgErr).
			WithOperation(operation)
	case "40P01": // deadlock_detected
		return NewAppError(ErrCodeTransactionFailed, "Transaction failed due to deadlock. Please try again.").
			WithTechnicalError(pgErr).
			WithOperation(operation)
	default:
		return NewDatabaseError(operation, pgErr)
	}
}

// parseUniqueViolation parses unique constraint violations
func (p *DatabaseErrorParser) parseUniqueViolation(operation string, pgErr *pgconn.PgError) *AppError {
	// Extract field name from constraint name or column name
	field := p.extractFieldFromConstraint(pgErr.ConstraintName, pgErr.ColumnName)
	value := p.extractValueFromMessage(pgErr.Message)

	switch {
	case strings.Contains(pgErr.ConstraintName, "username") || strings.Contains(pgErr.ColumnName, "username"):
		return NewUsernameExistsError(value).
			WithTechnicalError(pgErr).
			WithOperation(operation)
	case strings.Contains(pgErr.ConstraintName, "email") || strings.Contains(pgErr.ColumnName, "email"):
		return NewEmailExistsError(value).
			WithTechnicalError(pgErr).
			WithOperation(operation)
	case strings.Contains(pgErr.ConstraintName, "phone") || strings.Contains(pgErr.ColumnName, "phone"):
		return NewPhoneExistsError(value).
			WithTechnicalError(pgErr).
			WithOperation(operation)
	default:
		return NewAppError(ErrCodeConstraintViolation, fmt.Sprintf("Value '%s' for field '%s' already exists.", value, field)).
			WithTechnicalError(pgErr).
			WithOperation(operation).
			WithDetails(map[string]interface{}{
				"field":      field,
				"value":      value,
				"constraint": pgErr.ConstraintName,
			})
	}
}

// extractFieldFromConstraint extracts field name from constraint name
func (p *DatabaseErrorParser) extractFieldFromConstraint(constraintName, columnName string) string {
	if columnName != "" {
		return columnName
	}

	// Try to extract field name from constraint name
	// Examples: users_username_key -> username, users_email_unique -> email
	parts := strings.Split(constraintName, "_")
	if len(parts) >= 2 {
		// Look for field name in the middle parts
		for i := 1; i < len(parts)-1; i++ {
			part := parts[i]
			if part == "username" || part == "email" || part == "phone" {
				return part
			}
		}
	}

	return "unknown"
}

// extractValueFromMessage extracts the duplicate value from error message
func (p *DatabaseErrorParser) extractValueFromMessage(message string) string {
	// PostgreSQL error message format: "duplicate key value violates unique constraint "constraint_name" DETAIL: Key (field)=(value) already exists."
	// We need to extract the value from the DETAIL part

	// Look for the pattern: Key (field)=(value) already exists
	start := strings.Index(message, "Key (")
	if start == -1 {
		return "unknown"
	}

	// Find the closing parenthesis and equals sign
	keyStart := start + 5 // Skip "Key ("
	keyEnd := strings.Index(message[keyStart:], ")=")
	if keyEnd == -1 {
		return "unknown"
	}

	valueStart := keyStart + keyEnd + 2 // Skip ")="
	valueEnd := strings.Index(message[valueStart:], ") already exists")
	if valueEnd == -1 {
		return "unknown"
	}

	return message[valueStart : valueStart+valueEnd]
}
