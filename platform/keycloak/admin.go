package keycloak

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"gitlab.com/microservices3192527/wallet/config"
	"gitlab.com/microservices3192527/wallet/platform/logger"
	"go.uber.org/zap"
)

// KeycloakAdminClient provides admin operations for Keycloak
type KeycloakAdminClient struct {
	config      *config.VaultConfig
	logger      logger.Logger
	httpClient  *http.Client
	adminToken  string
	tokenExpiry time.Time
	tokenMutex  sync.Mutex
}

// UserRepresentation represents a Keycloak user
type UserRepresentation struct {
	ID            string                     `json:"id,omitempty"`
	Username      string                     `json:"username,omitempty"`
	Email         string                     `json:"email,omitempty"`
	EmailVerified bool                       `json:"emailVerified,omitempty"`
	FirstName     string                     `json:"firstName,omitempty"`
	LastName      string                     `json:"lastName,omitempty"`
	Enabled       bool                       `json:"enabled,omitempty"`
	Attributes    map[string][]string        `json:"attributes,omitempty"`
	Credentials   []CredentialRepresentation `json:"credentials,omitempty"`
	RealmRoles    []string                   `json:"realmRoles,omitempty"`
}

// CredentialRepresentation represents user credentials
type CredentialRepresentation struct {
	Type      string `json:"type,omitempty"`
	Value     string `json:"value,omitempty"`
	Temporary bool   `json:"temporary,omitempty"`
}

// RoleRepresentation represents a Keycloak role
type RoleRepresentation struct {
	ID          string `json:"id,omitempty"`
	Name        string `json:"name,omitempty"`
	Description string `json:"description,omitempty"`
	Composite   bool   `json:"composite,omitempty"`
}

// NewKeycloakAdminClient creates a new Keycloak admin client
func NewKeycloakAdminClient(cfg *config.VaultConfig, log logger.Logger) (*KeycloakAdminClient, error) {
	if cfg.KeycloakAdminUser == "" || cfg.KeycloakAdminPass == "" {
		return nil, fmt.Errorf("keycloak admin credentials are required")
	}

	return &KeycloakAdminClient{
		config: cfg,
		logger: log,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}, nil
}

// getAdminToken retrieves or refreshes the admin access token
func (c *KeycloakAdminClient) getAdminToken(ctx context.Context) (string, error) {
	c.tokenMutex.Lock()
	defer c.tokenMutex.Unlock()

	// Check if token is still valid (with 1 minute buffer)
	if c.adminToken != "" && time.Now().Before(c.tokenExpiry.Add(-1*time.Minute)) {
		return c.adminToken, nil
	}

	// Get new token
	keycloakURL := c.config.GetKeycloakURL()
	tokenURL := fmt.Sprintf("%s/realms/master/protocol/openid-connect/token", keycloakURL)

	data := url.Values{}
	data.Set("grant_type", "password")
	data.Set("client_id", "admin-cli")
	data.Set("username", c.config.KeycloakAdminUser)
	data.Set("password", c.config.KeycloakAdminPass)

	req, err := http.NewRequestWithContext(ctx, "POST", tokenURL, strings.NewReader(data.Encode()))
	if err != nil {
		return "", fmt.Errorf("failed to create token request: %w", err)
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to get admin token: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("failed to get admin token: status %d, body: %s", resp.StatusCode, string(body))
	}

	var tokenResponse struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&tokenResponse); err != nil {
		return "", fmt.Errorf("failed to decode token response: %w", err)
	}

	c.adminToken = tokenResponse.AccessToken
	c.tokenExpiry = time.Now().Add(time.Duration(tokenResponse.ExpiresIn) * time.Second)

	c.logger.Info(ctx, "admin token obtained successfully")
	return c.adminToken, nil
}

// makeRequest makes an authenticated request to Keycloak Admin API
func (c *KeycloakAdminClient) makeRequest(ctx context.Context, method, endpoint string, body interface{}) (*http.Response, error) {
	token, err := c.getAdminToken(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get admin token: %w", err)
	}

	keycloakURL := c.config.GetKeycloakURL()
	url := fmt.Sprintf("%s/admin/realms/%s%s", keycloakURL, c.config.KeycloakRealm, endpoint)

	var reqBody io.Reader
	if body != nil {
		jsonData, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal request body: %w", err)
		}
		reqBody = bytes.NewBuffer(jsonData)
	}

	req, err := http.NewRequestWithContext(ctx, method, url, reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", token))
	req.Header.Set("Content-Type", "application/json")

	return c.httpClient.Do(req)
}

// CreateUser creates a new user in Keycloak
func (c *KeycloakAdminClient) CreateUser(ctx context.Context, user UserRepresentation) (string, error) {
	resp, err := c.makeRequest(ctx, "POST", "/users", user)
	if err != nil {
		return "", fmt.Errorf("failed to create user: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("failed to create user: status %d, body: %s", resp.StatusCode, string(body))
	}

	// Extract user ID from Location header
	location := resp.Header.Get("Location")
	if location == "" {
		return "", fmt.Errorf("location header not found in response")
	}

	// Extract ID from location (format: .../users/{id})
	parts := strings.Split(location, "/")
	if len(parts) == 0 {
		return "", fmt.Errorf("invalid location header format")
	}

	userID := parts[len(parts)-1]
	c.logger.Info(ctx, "user created in Keycloak", zap.String("user_id", userID), zap.String("username", user.Username))

	return userID, nil
}

// GetUser retrieves a user by ID
func (c *KeycloakAdminClient) GetUser(ctx context.Context, userID string) (*UserRepresentation, error) {
	resp, err := c.makeRequest(ctx, "GET", fmt.Sprintf("/users/%s", userID), nil)
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("failed to get user: status %d, body: %s", resp.StatusCode, string(body))
	}

	var user UserRepresentation
	if err := json.NewDecoder(resp.Body).Decode(&user); err != nil {
		return nil, fmt.Errorf("failed to decode user: %w", err)
	}

	return &user, nil
}

// GetUserByUsername retrieves a user by username
func (c *KeycloakAdminClient) GetUserByUsername(ctx context.Context, username string) (*UserRepresentation, error) {
	resp, err := c.makeRequest(ctx, "GET", fmt.Sprintf("/users?username=%s&exact=true", username), nil)
	if err != nil {
		return nil, fmt.Errorf("failed to get user by username: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("failed to get user by username: status %d, body: %s", resp.StatusCode, string(body))
	}

	var users []UserRepresentation
	if err := json.NewDecoder(resp.Body).Decode(&users); err != nil {
		return nil, fmt.Errorf("failed to decode users: %w", err)
	}

	if len(users) == 0 {
		return nil, fmt.Errorf("user not found: %s", username)
	}

	return &users[0], nil
}

// UpdateUser updates an existing user
func (c *KeycloakAdminClient) UpdateUser(ctx context.Context, userID string, user UserRepresentation) error {
	resp, err := c.makeRequest(ctx, "PUT", fmt.Sprintf("/users/%s", userID), user)
	if err != nil {
		return fmt.Errorf("failed to update user: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("failed to update user: status %d, body: %s", resp.StatusCode, string(body))
	}

	c.logger.Info(ctx, "user updated in Keycloak", zap.String("user_id", userID))
	return nil
}

// DeleteUser deletes a user
func (c *KeycloakAdminClient) DeleteUser(ctx context.Context, userID string) error {
	resp, err := c.makeRequest(ctx, "DELETE", fmt.Sprintf("/users/%s", userID), nil)
	if err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("failed to delete user: status %d, body: %s", resp.StatusCode, string(body))
	}

	c.logger.Info(ctx, "user deleted from Keycloak", zap.String("user_id", userID))
	return nil
}

// AssignRealmRole assigns a realm role to a user
func (c *KeycloakAdminClient) AssignRealmRole(ctx context.Context, userID string, roleName string) error {
	// First, get the role
	role, err := c.GetRealmRole(ctx, roleName)
	if err != nil {
		return fmt.Errorf("failed to get role: %w", err)
	}

	// Assign the role
	roles := []RoleRepresentation{*role}
	resp, err := c.makeRequest(ctx, "POST", fmt.Sprintf("/users/%s/role-mappings/realm", userID), roles)
	if err != nil {
		return fmt.Errorf("failed to assign role: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("failed to assign role: status %d, body: %s", resp.StatusCode, string(body))
	}

	c.logger.Info(ctx, "realm role assigned to user", zap.String("user_id", userID), zap.String("role", roleName))
	return nil
}

// GetRealmRole retrieves a realm role by name
func (c *KeycloakAdminClient) GetRealmRole(ctx context.Context, roleName string) (*RoleRepresentation, error) {
	resp, err := c.makeRequest(ctx, "GET", fmt.Sprintf("/roles/%s", roleName), nil)
	if err != nil {
		return nil, fmt.Errorf("failed to get role: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("failed to get role: status %d, body: %s", resp.StatusCode, string(body))
	}

	var role RoleRepresentation
	if err := json.NewDecoder(resp.Body).Decode(&role); err != nil {
		return nil, fmt.Errorf("failed to decode role: %w", err)
	}

	return &role, nil
}

// CreateRealmRole creates a new realm role
func (c *KeycloakAdminClient) CreateRealmRole(ctx context.Context, role RoleRepresentation) error {
	resp, err := c.makeRequest(ctx, "POST", "/roles", role)
	if err != nil {
		return fmt.Errorf("failed to create role: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("failed to create role: status %d, body: %s", resp.StatusCode, string(body))
	}

	c.logger.Info(ctx, "realm role created", zap.String("role", role.Name))
	return nil
}

// SetUserPassword sets a user's password
func (c *KeycloakAdminClient) SetUserPassword(ctx context.Context, userID string, password string, temporary bool) error {
	credential := CredentialRepresentation{
		Type:      "password",
		Value:     password,
		Temporary: temporary,
	}

	resp, err := c.makeRequest(ctx, "PUT", fmt.Sprintf("/users/%s/reset-password", userID), credential)
	if err != nil {
		return fmt.Errorf("failed to set password: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("failed to set password: status %d, body: %s", resp.StatusCode, string(body))
	}

	c.logger.Info(ctx, "password set for user", zap.String("user_id", userID))
	return nil
}
