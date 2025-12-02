package middleware

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5/middleware"
	"gitlab.com/microservices3192527/wallet/internal/errors"
	"gitlab.com/microservices3192527/wallet/platform/keycloak"
	"gitlab.com/microservices3192527/wallet/platform/logger"
	"go.uber.org/zap"
)

// ContextKey is a type for context keys
type ContextKey string

const (
	// UserClaimsKey is the context key for user claims
	UserClaimsKey ContextKey = "user_claims"
	// UserIDKey is the context key for user ID
	UserIDKey ContextKey = "user_id"
	// UserRolesKey is the context key for user roles
	UserRolesKey ContextKey = "user_roles"
)

// AuthMiddleware creates a middleware that validates JWT tokens from Keycloak
func AuthMiddleware(keycloakManager *keycloak.KeycloakManager, log logger.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := r.Context()

			// Extract token from Authorization header
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				requestID := middleware.GetReqID(ctx)
				appErr := errors.NewAppError(
					errors.ErrCodeUnauthorized,
					"Authorization header is required",
				).WithRequestID(requestID).WithOperation("AuthMiddleware")
				handleAuthError(w, r, appErr, log)
				return
			}

			// Extract token
			tokenString, err := keycloakManager.ExtractTokenFromHeader(authHeader)
			if err != nil {
				requestID := middleware.GetReqID(ctx)
				appErr := errors.NewAppError(
					errors.ErrCodeUnauthorized,
					"Invalid authorization header format",
				).WithRequestID(requestID).WithOperation("AuthMiddleware").WithTechnicalError(err)
				handleAuthError(w, r, appErr, log)
				return
			}

			// Validate token
			claims, err := keycloakManager.ValidateToken(ctx, tokenString)
			if err != nil {
				requestID := middleware.GetReqID(ctx)
				appErr := errors.NewAppError(
					errors.ErrCodeUnauthorized,
					"Invalid or expired token",
				).WithRequestID(requestID).WithOperation("AuthMiddleware").WithTechnicalError(err)
				handleAuthError(w, r, appErr, log)
				return
			}

			// Add claims to context
			ctx = context.WithValue(ctx, UserClaimsKey, claims)
			ctx = context.WithValue(ctx, UserIDKey, claims.GetUserID())

			// Extract roles
			var roles []string
			if claims.RealmAccess != nil {
				roles = claims.RealmAccess.Roles
			}
			ctx = context.WithValue(ctx, UserRolesKey, roles)

			// Continue with the next handler
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// RequireRole creates a middleware that requires a specific role
// For admin/maker/checker roles, token must be from wallet-admin client
// For regular user access, token can be from wallet-users client
func RequireRole(role string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := r.Context()

			// Get claims from context
			claims, ok := ctx.Value(UserClaimsKey).(*keycloak.TokenClaims)
			if !ok || claims == nil {
				requestID := middleware.GetReqID(ctx)
				appErr := errors.NewAppError(
					errors.ErrCodeForbidden,
					"User claims not found in context",
				).WithRequestID(requestID).WithOperation("RequireRole")
				handleAuthError(w, r, appErr, nil)
				return
			}

			// Admin, maker, and checker roles require wallet-admin client
			adminRoles := []string{"admin", "maker", "checker"}
			requiresAdminClient := false
			for _, adminRole := range adminRoles {
				if role == adminRole {
					requiresAdminClient = true
					break
				}
			}

			// Check if token is from correct client
			if requiresAdminClient && !claims.IsAdminClient() {
				requestID := middleware.GetReqID(ctx)
				appErr := errors.NewAppError(
					errors.ErrCodeForbidden,
					"Role '"+role+"' requires wallet-admin client token",
				).WithRequestID(requestID).WithOperation("RequireRole")
				handleAuthError(w, r, appErr, nil)
				return
			}

			// Check if user has the required role
			if !claims.HasRole(role) {
				requestID := middleware.GetReqID(ctx)
				appErr := errors.NewAppError(
					errors.ErrCodeForbidden,
					"Insufficient permissions. Required role: "+role,
				).WithRequestID(requestID).WithOperation("RequireRole")
				handleAuthError(w, r, appErr, nil)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// RequireAnyRole creates a middleware that requires any of the specified roles
func RequireAnyRole(roles ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := r.Context()

			// Get claims from context
			claims, ok := ctx.Value(UserClaimsKey).(*keycloak.TokenClaims)
			if !ok || claims == nil {
				requestID := middleware.GetReqID(ctx)
				appErr := errors.NewAppError(
					errors.ErrCodeForbidden,
					"User claims not found in context",
				).WithRequestID(requestID).WithOperation("RequireAnyRole")
				handleAuthError(w, r, appErr, nil)
				return
			}

			// Check if user has any of the required roles
			if !claims.HasAnyRole(roles...) {
				requestID := middleware.GetReqID(ctx)
				appErr := errors.NewAppError(
					errors.ErrCodeForbidden,
					"Insufficient permissions. Required one of the following roles: "+strings.Join(roles, ", "),
				).WithRequestID(requestID).WithOperation("RequireAnyRole")
				handleAuthError(w, r, appErr, nil)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// RequireAllRoles creates a middleware that requires all of the specified roles
func RequireAllRoles(roles ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := r.Context()

			// Get claims from context
			claims, ok := ctx.Value(UserClaimsKey).(*keycloak.TokenClaims)
			if !ok || claims == nil {
				requestID := middleware.GetReqID(ctx)
				appErr := errors.NewAppError(
					errors.ErrCodeForbidden,
					"User claims not found in context",
				).WithRequestID(requestID).WithOperation("RequireAllRoles")
				handleAuthError(w, r, appErr, nil)
				return
			}

			// Check if user has all of the required roles
			if !claims.HasAllRoles(roles...) {
				requestID := middleware.GetReqID(ctx)
				appErr := errors.NewAppError(
					errors.ErrCodeForbidden,
					"Insufficient permissions. Required all of the following roles: "+strings.Join(roles, ", "),
				).WithRequestID(requestID).WithOperation("RequireAllRoles")
				handleAuthError(w, r, appErr, nil)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// GetUserClaims retrieves user claims from context
func GetUserClaims(ctx context.Context) (*keycloak.TokenClaims, bool) {
	claims, ok := ctx.Value(UserClaimsKey).(*keycloak.TokenClaims)
	return claims, ok
}

// GetUserID retrieves user ID from context
func GetUserID(ctx context.Context) (string, bool) {
	userID, ok := ctx.Value(UserIDKey).(string)
	return userID, ok
}

// GetUserRoles retrieves user roles from context
func GetUserRoles(ctx context.Context) ([]string, bool) {
	roles, ok := ctx.Value(UserRolesKey).([]string)
	return roles, ok
}

// handleAuthError handles authentication/authorization errors
func handleAuthError(w http.ResponseWriter, r *http.Request, appErr *errors.AppError, log logger.Logger) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(appErr.HTTPStatus)

	response := map[string]interface{}{
		"status":     appErr.HTTPStatus,
		"error_code": string(appErr.Code),
		"message":    appErr.Message,
		"timestamp":  appErr.Timestamp.Format("2006-01-02T15:04:05.000000000Z"),
		"path":       r.URL.Path,
		"method":     r.Method,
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

	if log != nil && appErr.TechnicalError != nil {
		log.Error(r.Context(), "authentication error",
			zap.String("error_code", string(appErr.Code)),
			zap.String("message", appErr.Message),
			zap.Error(appErr.TechnicalError),
		)
	}

	json.NewEncoder(w).Encode(response)
}
