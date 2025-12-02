# Keycloak Configuration Migration Guide

## Overview

The Keycloak configuration has been updated to support separate clients for different user types:
- **wallet-users**: For regular users
- **wallet-admin**: For admin, maker, and checker roles

## New Environment Variables

Update your `.env` file with the following new variables:

```env
# Keycloak Base URL (supports both spellings)
KEYCLOAK_BASEURL=http://localhost:8090
# OR
KEYCLOACK_BASEURL=http://localhost:8090  # Typo variant also supported

# Keycloak Realm
KEYCLOAK_REALM=wallet-realm

# Wallet Users Client (for regular users)
KEYCLOAK_USERS_CLIENT_ID=wallet-users
KEYCLOAK_USERS_CLIENT_SECRET=wallet-users-secret

# Wallet Admin Client (for admin/maker/checker roles)
KEYCLOAK_ADMIN_CLIENT_ID=wallet-admin
KEYCLOAK_ADMIN_CLIENT_SECRET=wallet-admin-secret

# Keycloak Admin API Credentials
KEYCLOAK_ADMIN_USERNAME=admin
KEYCLOAK_ADMIN_PASSWORD=admin123
```

## Changes Made

### 1. Configuration Structure (`config/env.go`)

**New Fields:**
- `KeycloakBaseURL` - Base URL (supports `KEYCLOAK_BASEURL` and `KEYCLOACK_BASEURL`)
- `KeycloakUsersClientID` - wallet-users client ID
- `KeycloakUsersClientSecret` - wallet-users client secret
- `KeycloakAdminClientID` - wallet-admin client ID
- `KeycloakAdminClientSecret` - wallet-admin client secret

**Legacy Support:**
- Old `KEYCLOAK_URL` still works (maps to `KeycloakBaseURL`)
- Old `KEYCLOAK_CLIENT_ID` still works (maps to `KeycloakUsersClientID`)

**Helper Methods:**
- `GetKeycloakURL()` - Returns normalized Keycloak URL
- `GetKeycloakUsersClientID()` - Returns wallet-users client ID (defaults to "wallet-users")
- `GetKeycloakAdminClientID()` - Returns wallet-admin client ID (defaults to "wallet-admin")
- `normalizeKeycloakConfig()` - Normalizes config on load

### 2. KeycloakManager (`platform/keycloak/keycloak.go`)

**Updates:**
- Now stores both `usersClientID` and `adminClientID`
- Token validation accepts tokens from either client
- Audience validation checks for both wallet-users and wallet-admin
- Uses `GetKeycloakURL()` for all URL construction

**New TokenClaims Methods:**
- `GetClientID()` - Returns the client ID from token audience
- `IsAdminClient()` - Returns true if token is from wallet-admin
- `IsUsersClient()` - Returns true if token is from wallet-users

### 3. KeycloakAdminClient (`platform/keycloak/admin.go`)

**Updates:**
- Uses `GetKeycloakURL()` instead of direct `KeycloakURL` field
- All admin API calls now use the normalized URL

### 4. Authentication Middleware (`internal/handlers/middleware/auth.go`)

**Updates:**
- `RequireRole()` now enforces client requirements:
  - **admin, maker, checker roles**: Require `wallet-admin` client token
  - **Regular user access**: Can use `wallet-users` client token
- Enhanced error messages indicating which client is required

## Client Usage

### wallet-users Client
- **Purpose**: Regular user authentication
- **Use Cases**: 
  - User registration/login
  - Basic user operations
  - Public-facing API endpoints

### wallet-admin Client
- **Purpose**: Administrative and privileged operations
- **Use Cases**:
  - Admin operations (user management, system configuration)
  - Maker operations (transaction creation, approval workflows)
  - Checker operations (transaction review, verification)

## Token Validation Flow

1. **Token Received**: JWT token in `Authorization: Bearer <token>` header
2. **Client Detection**: Token audience checked against wallet-users and wallet-admin
3. **Role Validation**: 
   - If role requires admin/maker/checker → token must be from wallet-admin
   - Otherwise → token can be from wallet-users
4. **Access Granted**: If all checks pass, request proceeds

## Migration Steps

### 1. Update .env File

Replace old Keycloak variables with new ones:

```bash
# Old (still works but deprecated)
KEYCLOAK_URL=http://localhost:8090
KEYCLOAK_CLIENT_ID=wallet-service
KEYCLOAK_CLIENT_SECRET=wallet-service-secret

# New (recommended)
KEYCLOAK_BASEURL=http://localhost:8090
KEYCLOAK_USERS_CLIENT_ID=wallet-users
KEYCLOAK_USERS_CLIENT_SECRET=wallet-users-secret
KEYCLOAK_ADMIN_CLIENT_ID=wallet-admin
KEYCLOAK_ADMIN_CLIENT_SECRET=wallet-admin-secret
```

### 2. Configure Keycloak Clients

In Keycloak, create two clients:

**wallet-users Client:**
- Client ID: `wallet-users`
- Client Protocol: `openid-connect`
- Access Type: `confidential` (or `public` if no secret)
- Valid Redirect URIs: Your application URLs
- Web Origins: Your application domains

**wallet-admin Client:**
- Client ID: `wallet-admin`
- Client Protocol: `openid-connect`
- Access Type: `confidential`
- Valid Redirect URIs: Your admin application URLs
- Web Origins: Your admin application domains
- Service Accounts Enabled: `true` (if using service account)

### 3. Assign Roles

In Keycloak realm:
- Create roles: `admin`, `maker`, `checker`
- Assign roles to users who need admin access
- Regular users don't need these roles

### 4. Test Configuration

```bash
# Test wallet-users client token
curl -X POST "http://localhost:8090/realms/wallet-realm/protocol/openid-connect/token" \
  -H "Content-Type: application/x-www-form-urlencoded" \
  -d "username=regularuser" \
  -d "password=password" \
  -d "grant_type=password" \
  -d "client_id=wallet-users" \
  -d "client_secret=wallet-users-secret"

# Test wallet-admin client token
curl -X POST "http://localhost:8090/realms/wallet-realm/protocol/openid-connect/token" \
  -H "Content-Type: application/x-www-form-urlencoded" \
  -d "username=adminuser" \
  -d "password=password" \
  -d "grant_type=password" \
  -d "client_id=wallet-admin" \
  -d "client_secret=wallet-admin-secret"
```

## Backward Compatibility

The implementation maintains backward compatibility:
- Old `KEYCLOAK_URL` variable still works
- Old `KEYCLOAK_CLIENT_ID` maps to `wallet-users` client
- If new variables not set, defaults are used:
  - `wallet-users` for users client
  - `wallet-admin` for admin client

## Example .env Configuration

See `config/example.env.keycloak` for a complete example.

## Troubleshooting

### Issue: "keycloak URL is required"
**Solution**: Set `KEYCLOAK_BASEURL` or `KEYCLOACK_BASEURL` in .env

### Issue: "invalid audience" error
**Solution**: 
- Verify token is issued for either `wallet-users` or `wallet-admin`
- Check `KEYCLOAK_USERS_CLIENT_ID` and `KEYCLOAK_ADMIN_CLIENT_ID` match Keycloak

### Issue: "Role requires wallet-admin client token"
**Solution**: 
- Admin/maker/checker roles require tokens from `wallet-admin` client
- Use the correct client when requesting tokens

## Related Files

- `config/env.go` - Configuration structure and loading
- `platform/keycloak/keycloak.go` - Token validation
- `platform/keycloak/admin.go` - Admin API client
- `internal/handlers/middleware/auth.go` - Authentication middleware
- `config/example.env.keycloak` - Example configuration



