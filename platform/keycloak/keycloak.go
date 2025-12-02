package keycloak

import (
	"context"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"gitlab.com/microservices3192527/wallet/config"
	"gitlab.com/microservices3192527/wallet/platform/logger"
	"go.uber.org/zap"
)

// KeycloakManager manages Keycloak integration for authentication and authorization
type KeycloakManager struct {
	config          *config.VaultConfig
	logger          logger.Logger
	publicKeys      map[string]*rsa.PublicKey
	publicKeysMutex sync.RWMutex
	httpClient      *http.Client
	usersClientID   string // wallet-users client
	adminClientID   string // wallet-admin client
}

// TokenClaims represents JWT token claims from Keycloak
type TokenClaims struct {
	jwt.RegisteredClaims
	RealmAccess       *RealmAccess    `json:"realm_access,omitempty"`
	ResourceAccess    *ResourceAccess `json:"resource_access,omitempty"`
	Email             string          `json:"email,omitempty"`
	EmailVerified     bool            `json:"email_verified,omitempty"`
	Name              string          `json:"name,omitempty"`
	PreferredUsername string          `json:"preferred_username,omitempty"`
	GivenName         string          `json:"given_name,omitempty"`
	FamilyName        string          `json:"family_name,omitempty"`
}

// RealmAccess represents realm-level roles
type RealmAccess struct {
	Roles []string `json:"roles,omitempty"`
}

// ResourceAccess represents resource-level roles
type ResourceAccess struct {
	Account map[string]interface{} `json:"account,omitempty"`
}

// JWKSResponse represents the JSON Web Key Set response from Keycloak
type JWKSResponse struct {
	Keys []JWK `json:"keys"`
}

// JWK represents a JSON Web Key
type JWK struct {
	Kid string `json:"kid"`
	Kty string `json:"kty"`
	Alg string `json:"alg"`
	Use string `json:"use"`
	N   string `json:"n"`
	E   string `json:"e"`
}

// NewKeycloakManager creates a new Keycloak manager
func NewKeycloakManager(cfg *config.VaultConfig, log logger.Logger) (*KeycloakManager, error) {
	keycloakURL := cfg.GetKeycloakURL()
	if keycloakURL == "" {
		return nil, fmt.Errorf("keycloak URL is required (set KEYCLOAK_BASEURL or KEYCLOAK_URL)")
	}
	if cfg.KeycloakRealm == "" {
		return nil, fmt.Errorf("keycloak realm is required")
	}

	usersClientID := cfg.GetKeycloakUsersClientID()
	adminClientID := cfg.GetKeycloakAdminClientID()

	km := &KeycloakManager{
		config:        cfg,
		logger:        log,
		publicKeys:    make(map[string]*rsa.PublicKey),
		usersClientID: usersClientID,
		adminClientID: adminClientID,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}

	// Load public keys on initialization
	ctx := context.Background()
	if err := km.loadPublicKeys(ctx); err != nil {
		log.Warn(ctx, "failed to load Keycloak public keys, will retry on first token validation", zap.Error(err))
	}

	log.Info(ctx, "Keycloak manager initialized",
		zap.String("url", keycloakURL),
		zap.String("realm", cfg.KeycloakRealm),
		zap.String("users_client", km.usersClientID),
		zap.String("admin_client", km.adminClientID),
	)

	return km, nil
}

// loadPublicKeys loads public keys from Keycloak's JWKS endpoint
func (km *KeycloakManager) loadPublicKeys(ctx context.Context) error {
	keycloakURL := km.config.GetKeycloakURL()
	jwksURL := fmt.Sprintf("%s/realms/%s/protocol/openid-connect/certs", keycloakURL, km.config.KeycloakRealm)

	km.logger.Info(ctx, "loading Keycloak public keys", zap.String("jwks_url", jwksURL))

	req, err := http.NewRequestWithContext(ctx, "GET", jwksURL, nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := km.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to fetch JWKS: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read response body: %w", err)
	}

	var jwks JWKSResponse
	if err := json.Unmarshal(body, &jwks); err != nil {
		return fmt.Errorf("failed to unmarshal JWKS: %w", err)
	}

	km.publicKeysMutex.Lock()
	defer km.publicKeysMutex.Unlock()

	km.publicKeys = make(map[string]*rsa.PublicKey)
	for _, key := range jwks.Keys {
		if key.Kty == "RSA" {
			publicKey, err := km.jwkToRSAPublicKey(key)
			if err != nil {
				km.logger.Warn(ctx, "failed to convert JWK to RSA public key", zap.String("kid", key.Kid), zap.Error(err))
				continue
			}
			km.publicKeys[key.Kid] = publicKey
		}
	}

	km.logger.Info(ctx, "loaded Keycloak public keys", zap.Int("key_count", len(km.publicKeys)))
	return nil
}

// jwkToRSAPublicKey converts a JWK to an RSA public key
func (km *KeycloakManager) jwkToRSAPublicKey(jwk JWK) (*rsa.PublicKey, error) {
	// Decode the modulus (N)
	nBytes, err := base64.RawURLEncoding.DecodeString(jwk.N)
	if err != nil {
		return nil, fmt.Errorf("failed to decode modulus: %w", err)
	}

	// Decode the exponent (E)
	eBytes, err := base64.RawURLEncoding.DecodeString(jwk.E)
	if err != nil {
		return nil, fmt.Errorf("failed to decode exponent: %w", err)
	}

	// Convert exponent bytes to int
	var eInt int
	for _, b := range eBytes {
		eInt = eInt<<8 | int(b)
	}

	// Create RSA public key
	publicKey := &rsa.PublicKey{
		N: new(big.Int).SetBytes(nBytes),
		E: eInt,
	}

	return publicKey, nil
}

// ValidateToken validates a JWT token from Keycloak
func (km *KeycloakManager) ValidateToken(ctx context.Context, tokenString string) (*TokenClaims, error) {
	// Parse the token without verification to get the kid
	token, err := jwt.ParseWithClaims(tokenString, &TokenClaims{}, func(token *jwt.Token) (interface{}, error) {
		// Verify the signing method
		if _, ok := token.Method.(*jwt.SigningMethodRSA); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}

		// Get the kid from the token header
		kid, ok := token.Header["kid"].(string)
		if !ok {
			return nil, fmt.Errorf("kid not found in token header")
		}

		// Get the public key for this kid
		km.publicKeysMutex.RLock()
		publicKey, exists := km.publicKeys[kid]
		km.publicKeysMutex.RUnlock()

		if !exists {
			// Try to reload public keys
			km.logger.Info(ctx, "public key not found, reloading JWKS", zap.String("kid", kid))
			if err := km.loadPublicKeys(ctx); err != nil {
				return nil, fmt.Errorf("failed to reload public keys: %w", err)
			}

			km.publicKeysMutex.RLock()
			publicKey, exists = km.publicKeys[kid]
			km.publicKeysMutex.RUnlock()

			if !exists {
				return nil, fmt.Errorf("public key not found for kid: %s", kid)
			}
		}

		return publicKey, nil
	})

	if err != nil {
		return nil, fmt.Errorf("failed to parse token: %w", err)
	}

	claims, ok := token.Claims.(*TokenClaims)
	if !ok || !token.Valid {
		return nil, fmt.Errorf("invalid token")
	}

	// Validate issuer
	keycloakURL := km.config.GetKeycloakURL()
	expectedIssuer := fmt.Sprintf("%s/realms/%s", keycloakURL, km.config.KeycloakRealm)
	if claims.Issuer != expectedIssuer {
		return nil, fmt.Errorf("invalid issuer: expected %s, got %s", expectedIssuer, claims.Issuer)
	}

	// Validate audience - token must be from either wallet-users or wallet-admin client
	audienceValid := false
	validClients := []string{km.usersClientID, km.adminClientID}
	for _, aud := range claims.Audience {
		for _, validClient := range validClients {
			if aud == validClient {
				audienceValid = true
				break
			}
		}
		if audienceValid {
			break
		}
	}
	if !audienceValid {
		return nil, fmt.Errorf("invalid audience: token must be issued for one of [%s, %s]", km.usersClientID, km.adminClientID)
	}

	return claims, nil
}

// ExtractTokenFromHeader extracts the JWT token from the Authorization header
func (km *KeycloakManager) ExtractTokenFromHeader(authHeader string) (string, error) {
	if authHeader == "" {
		return "", fmt.Errorf("authorization header is missing")
	}

	parts := strings.Split(authHeader, " ")
	if len(parts) != 2 || parts[0] != "Bearer" {
		return "", fmt.Errorf("invalid authorization header format")
	}

	return parts[1], nil
}

// HasRole checks if the token has a specific realm role
func (claims *TokenClaims) HasRole(role string) bool {
	if claims.RealmAccess == nil {
		return false
	}

	for _, r := range claims.RealmAccess.Roles {
		if r == role {
			return true
		}
	}

	return false
}

// HasAnyRole checks if the token has any of the specified roles
func (claims *TokenClaims) HasAnyRole(roles ...string) bool {
	for _, role := range roles {
		if claims.HasRole(role) {
			return true
		}
	}
	return false
}

// HasAllRoles checks if the token has all of the specified roles
func (claims *TokenClaims) HasAllRoles(roles ...string) bool {
	for _, role := range roles {
		if !claims.HasRole(role) {
			return false
		}
	}
	return true
}

// GetUserID returns the user ID from the token
func (claims *TokenClaims) GetUserID() string {
	return claims.Subject
}

// GetUsername returns the username from the token
func (claims *TokenClaims) GetUsername() string {
	if claims.PreferredUsername != "" {
		return claims.PreferredUsername
	}
	return claims.Name
}

// GetEmail returns the email from the token
func (claims *TokenClaims) GetEmail() string {
	return claims.Email
}

// GetClientID returns the client ID from the token audience
func (claims *TokenClaims) GetClientID() string {
	if len(claims.Audience) > 0 {
		return claims.Audience[0]
	}
	return ""
}

// IsAdminClient returns true if the token is from wallet-admin client
func (claims *TokenClaims) IsAdminClient() bool {
	for _, aud := range claims.Audience {
		if aud == "wallet-admin" {
			return true
		}
	}
	return false
}

// IsUsersClient returns true if the token is from wallet-users client
func (claims *TokenClaims) IsUsersClient() bool {
	for _, aud := range claims.Audience {
		if aud == "wallet-users" {
			return true
		}
	}
	return false
}
