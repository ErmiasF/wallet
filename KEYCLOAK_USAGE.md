# Keycloak Configuration Usage Guide

## Overview

This document explains how the Keycloak environment variables from your `.env` file are used throughout the application.

## Environment Variables

Your `.env` file should contain these Keycloak variables:

```env
KEYCLOAK_URL=http://localhost:8090
KEYCLOAK_REALM=wallet-realm
KEYCLOAK_CLIENT_ID=wallet-service
KEYCLOAK_CLIENT_SECRET=wallet-service-secret
KEYCLOAK_ADMIN_USERNAME=admin
KEYCLOAK_ADMIN_PASSWORD=admin123
```

## How Values Are Loaded

### 1. Configuration Loading Flow

```
.env file → Viper → VaultConfig struct → KeycloakManager/KeycloakAdminClient
```

**Step 1: Viper reads `.env` file**
- Location: `config/env.go:277-301`
- Viper automatically reads `.env` from project root
- Variables are bound using `viper.BindEnv()`

**Step 2: Values mapped to VaultConfig struct**
- Location: `config/env.go:37-43`
- Each environment variable maps to a struct field using `mapstructure` tags

**Step 3: Used during application initialization**
- Location: `initiator/initiator.go:74-85`
- KeycloakManager and KeycloakAdminClient are created with the config

## How Each Value Is Used

### 1. `KEYCLOAK_URL`
**Purpose**: Base URL of your Keycloak server

**Used in**:
- `platform/keycloak/keycloak.go:98` - JWKS endpoint URL construction
  ```go
  jwksURL := fmt.Sprintf("%s/realms/%s/protocol/openid-connect/certs", 
      km.config.KeycloakURL, km.config.KeycloakRealm)
  ```
- `platform/keycloak/keycloak.go:224` - Token issuer validation
  ```go
  expectedIssuer := fmt.Sprintf("%s/realms/%s", 
      km.config.KeycloakURL, km.config.KeycloakRealm)
  ```
- `platform/keycloak/admin.go:85` - Admin token endpoint
  ```go
  tokenURL := fmt.Sprintf("%s/realms/master/protocol/openid-connect/token", 
      c.config.KeycloakURL)
  ```
- `platform/keycloak/admin.go:134` - Admin API endpoint
  ```go
  url := fmt.Sprintf("%s/admin/realms/%s%s", 
      c.config.KeycloakURL, c.config.KeycloakRealm, endpoint)
  ```

**Example**: `http://localhost:8090` or `https://keycloak.example.com`

---

### 2. `KEYCLOAK_REALM`
**Purpose**: The Keycloak realm name where your application is configured

**Used in**:
- JWKS endpoint: `{KEYCLOAK_URL}/realms/{KEYCLOAK_REALM}/protocol/openid-connect/certs`
- Token issuer validation: `{KEYCLOAK_URL}/realms/{KEYCLOAK_REALM}`
- Admin API operations: All admin client requests target this realm

**Example**: `wallet-realm` or `production-realm`

---

### 3. `KEYCLOAK_CLIENT_ID`
**Purpose**: The client ID configured in Keycloak for your wallet service

**Used in**:
- `platform/keycloak/keycloak.go:230-240` - Token audience validation
  ```go
  if km.config.KeycloakClientID != "" {
      // Validates that token was issued for this client
      for _, aud := range claims.Audience {
          if aud == km.config.KeycloakClientID {
              audienceValid = true
              break
          }
      }
  }
  ```

**Example**: `wallet-service` or `wallet-backend`

---

### 4. `KEYCLOAK_CLIENT_SECRET`
**Purpose**: Client secret for confidential client authentication (if using client credentials flow)

**Currently**: Loaded but not actively used in the current implementation
**Future use**: Can be used for:
- Service-to-service authentication
- Client credentials grant type
- Token exchange operations

**Example**: `abc123def456ghi789`

---

### 5. `KEYCLOAK_ADMIN_USERNAME`
**Purpose**: Admin username for Keycloak Admin API access

**Used in**:
- `platform/keycloak/admin.go:90` - Admin token request
  ```go
  data.Set("username", c.config.KeycloakAdminUser)
  ```

**Example**: `admin` or `keycloak-admin`

---

### 6. `KEYCLOAK_ADMIN_PASSWORD`
**Purpose**: Admin password for Keycloak Admin API access

**Used in**:
- `platform/keycloak/admin.go:91` - Admin token request
  ```go
  data.Set("password", c.config.KeycloakAdminPass)
  ```

**Example**: `admin123` or a secure password

## Application Flow

### Initialization Sequence

```go
// 1. Load config from .env
cfg, err := config.LoadVault(appLogger)
// cfg now contains all Keycloak values from .env

// 2. Initialize KeycloakManager (for token validation)
keycloakManager, err := keycloak.NewKeycloakManager(cfg, appLogger)
// Uses: KEYCLOAK_URL, KEYCLOAK_REALM, KEYCLOAK_CLIENT_ID
// Fetches public keys from JWKS endpoint

// 3. Initialize KeycloakAdminClient (for user management)
keycloakAdminClient, err := keycloak.NewKeycloakAdminClient(cfg, appLogger)
// Uses: KEYCLOAK_URL, KEYCLOAK_REALM, KEYCLOAK_ADMIN_USERNAME, KEYCLOAK_ADMIN_PASSWORD
// Gets admin token for API operations
```

### Runtime Usage

#### Token Validation (Every Protected Request)
```go
// Middleware extracts token from Authorization header
tokenString := "Bearer eyJhbGc..."

// Validates using KeycloakManager
claims, err := keycloakManager.ValidateToken(ctx, tokenString)
// Uses: KEYCLOAK_URL, KEYCLOAK_REALM, KEYCLOAK_CLIENT_ID
// Validates: signature, expiration, issuer, audience
```

#### Admin Operations (User Management)
```go
// Create user in Keycloak
userID, err := keycloakAdminClient.CreateUser(ctx, user)
// Uses: KEYCLOAK_URL, KEYCLOAK_REALM, KEYCLOAK_ADMIN_USERNAME, KEYCLOAK_ADMIN_PASSWORD
```

## Verification Steps

### 1. Check Configuration Loading

Add logging to see if values are loaded:

```go
// In initiator/initiator.go after config.LoadVault()
appLogger.Info(ctx, "Keycloak configuration loaded",
    zap.String("url", cfg.KeycloakURL),
    zap.String("realm", cfg.KeycloakRealm),
    zap.String("client_id", cfg.KeycloakClientID),
    zap.Bool("admin_configured", cfg.KeycloakAdminUser != ""),
)
```

### 2. Test Keycloak Connection

```bash
# Test JWKS endpoint (used by KeycloakManager)
curl http://localhost:8090/realms/wallet-realm/protocol/openid-connect/certs

# Test admin token (used by KeycloakAdminClient)
curl -X POST "http://localhost:8090/realms/master/protocol/openid-connect/token" \
  -H "Content-Type: application/x-www-form-urlencoded" \
  -d "username=admin" \
  -d "password=admin123" \
  -d "grant_type=password" \
  -d "client_id=admin-cli"
```

### 3. Verify Application Startup

Check logs for:
```
✅ "Keycloak manager initialized successfully"
✅ "loaded Keycloak public keys" with key_count > 0
✅ "admin token obtained successfully" (if admin client initialized)
```

### 4. Test Token Validation

```bash
# Get a token from Keycloak
TOKEN=$(curl -X POST "http://localhost:8090/realms/wallet-realm/protocol/openid-connect/token" \
  -H "Content-Type: application/x-www-form-urlencoded" \
  -d "username=testuser" \
  -d "password=testpass" \
  -d "grant_type=password" \
  -d "client_id=wallet-service" \
  -d "client_secret=wallet-service-secret" | jq -r '.access_token')

# Test protected endpoint (when authentication is enabled)
curl -H "Authorization: Bearer $TOKEN" \
  http://localhost:8080/api/v1/users
```

## Common Issues & Solutions

### Issue 1: "keycloak URL is required"
**Cause**: `KEYCLOAK_URL` not set in `.env`
**Solution**: Add `KEYCLOAK_URL=http://localhost:8090` to `.env`

### Issue 2: "failed to load Keycloak public keys"
**Cause**: Keycloak server not running or wrong URL/realm
**Solution**: 
- Verify Keycloak is running: `curl http://localhost:8090/health`
- Check `KEYCLOAK_URL` and `KEYCLOAK_REALM` values
- Ensure realm exists in Keycloak

### Issue 3: "invalid issuer" error
**Cause**: `KEYCLOAK_REALM` doesn't match the realm that issued the token
**Solution**: Verify realm name matches exactly (case-sensitive)

### Issue 4: "invalid audience" error
**Cause**: Token was issued for different client
**Solution**: 
- Verify `KEYCLOAK_CLIENT_ID` matches the client in Keycloak
- Or set `KEYCLOAK_CLIENT_ID=""` to skip audience validation

### Issue 5: Admin client fails to initialize
**Cause**: Missing or incorrect admin credentials
**Solution**: 
- Verify `KEYCLOAK_ADMIN_USERNAME` and `KEYCLOAK_ADMIN_PASSWORD`
- Test admin login in Keycloak UI
- Note: Admin client is optional - app continues without it

## Next Steps

1. **Enable Authentication**: Move user routes from public to protected group in `initiator/route.go`
2. **Test Role-Based Access**: Use `RequireRole()` middleware on specific endpoints
3. **Sync Users**: Implement user creation in Keycloak when creating users in your app
4. **Monitor Logs**: Watch for Keycloak-related errors in application logs

## Example .env Configuration

```env
# Keycloak Configuration
KEYCLOAK_URL=http://localhost:8090
KEYCLOAK_REALM=wallet-realm
KEYCLOAK_CLIENT_ID=wallet-service
KEYCLOAK_CLIENT_SECRET=your-client-secret-here
KEYCLOAK_ADMIN_USERNAME=admin
KEYCLOAK_ADMIN_PASSWORD=admin123
```

## Related Files

- **Configuration**: `config/env.go` (lines 37-43, 296-301)
- **Token Validation**: `platform/keycloak/keycloak.go`
- **Admin Operations**: `platform/keycloak/admin.go`
- **Middleware**: `internal/handlers/middleware/auth.go`
- **Initialization**: `initiator/initiator.go` (lines 74-85)
- **Routes**: `initiator/route.go` (lines 56-77)



