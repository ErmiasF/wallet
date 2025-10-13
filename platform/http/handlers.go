package http

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"
)

// HealthResponse represents the health check response
type HealthResponse struct {
	Status    string                 `json:"status"`
	Timestamp time.Time              `json:"timestamp"`
	Version   string                 `json:"version"`
	Uptime    string                 `json:"uptime"`
	Services  map[string]interface{} `json:"services"`
}

// DatabaseHealthResponse represents the database health check response
type DatabaseHealthResponse struct {
	Status     string                 `json:"status"`
	Timestamp  time.Time              `json:"timestamp"`
	PoolStats  map[string]interface{} `json:"pool_stats"`
	Connection string                 `json:"connection"`
}

// Wallet represents a wallet entity
type Wallet struct {
	ID          string    `json:"id"`
	UserID      string    `json:"user_id"`
	Name        string    `json:"name"`
	Balance     float64   `json:"balance"`
	Currency    string    `json:"currency"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Transaction represents a transaction entity
type Transaction struct {
	ID          string    `json:"id"`
	WalletID    string    `json:"wallet_id"`
	Type        string    `json:"type"` // "credit" or "debit"
	Amount      float64   `json:"amount"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
}

// CreateWalletRequest represents the request to create a wallet
type CreateWalletRequest struct {
	UserID   string  `json:"user_id" validate:"required"`
	Name     string  `json:"name" validate:"required"`
	Currency string  `json:"currency" validate:"required"`
	Balance  float64 `json:"balance"`
}

// CreateTransactionRequest represents the request to create a transaction
type CreateTransactionRequest struct {
	WalletID    string  `json:"wallet_id" validate:"required"`
	Type        string  `json:"type" validate:"required,oneof=credit debit"`
	Amount      float64 `json:"amount" validate:"required,gt=0"`
	Description string  `json:"description"`
}

// rootHandler handles the root endpoint
func (r *Router) rootHandler(w http.ResponseWriter, req *http.Request) {
	response := map[string]interface{}{
		"message":     "Wallet Microservice API",
		"version":     "1.0.0",
		"timestamp":   time.Now(),
		"vault_enabled": r.config.IsVaultEnabled(),
		"endpoints": map[string]string{
			"health":     "/health",
			"db_health":  "/db/health",
			"wallets":    "/api/v1/wallets",
			"transactions": "/api/v1/transactions",
		},
	}

	if r.config.IsVaultEnabled() {
		response["vault_secrets"] = "/api/v1/vault/secrets"
	}

	r.SuccessResponse(w, response)
}

// healthHandler handles the health check endpoint
func (r *Router) healthHandler(w http.ResponseWriter, req *http.Request) {
	ctx := req.Context()
	
	services := make(map[string]interface{})
	
	// Check database health
	if r.dbManager != nil {
		err := r.dbManager.HealthCheck(ctx)
		if err != nil {
			services["database"] = map[string]interface{}{
				"status": "unhealthy",
				"error":  err.Error(),
			}
		} else {
			services["database"] = map[string]interface{}{
				"status": "healthy",
			}
		}
	}

	// Check Vault health
	if r.config.IsVaultEnabled() {
		services["vault"] = map[string]interface{}{
			"status": "enabled",
			"address": r.config.VaultAddress,
		}
	} else {
		services["vault"] = map[string]interface{}{
			"status": "disabled",
		}
	}

	response := HealthResponse{
		Status:    "healthy",
		Timestamp: time.Now(),
		Version:   "1.0.0",
		Uptime:    "0s", // You could track actual uptime
		Services:  services,
	}

	r.JSONResponse(w, http.StatusOK, response)
}

// databaseHealthHandler handles the database health check endpoint
func (r *Router) databaseHealthHandler(w http.ResponseWriter, req *http.Request) {
	ctx := req.Context()

	if r.dbManager == nil {
		r.ErrorResponse(w, http.StatusServiceUnavailable, "Database manager not initialized", nil)
		return
	}

	err := r.dbManager.HealthCheck(ctx)
	if err != nil {
		r.ErrorResponse(w, http.StatusServiceUnavailable, "Database health check failed", err)
		return
	}

	stats := r.dbManager.GetPoolStats(ctx)
	
	response := DatabaseHealthResponse{
		Status:     "healthy",
		Timestamp:  time.Now(),
		PoolStats:  stats,
		Connection: fmt.Sprintf("postgres://%s:***@%s:%s/%s", 
			r.config.PostgresUser, 
			r.config.PostgresURI, 
			r.config.PostgresPort, 
			r.config.PostgresDB),
	}

	r.JSONResponse(w, http.StatusOK, response)
}

// listWalletsHandler handles listing wallets
func (r *Router) listWalletsHandler(w http.ResponseWriter, req *http.Request) {
	ctx := req.Context()
	
	// Parse query parameters
	userID := req.URL.Query().Get("user_id")
	limitStr := req.URL.Query().Get("limit")
	offsetStr := req.URL.Query().Get("offset")

	limit := 10 // default limit
	offset := 0 // default offset

	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
			limit = l
		}
	}

	if offsetStr != "" {
		if o, err := strconv.Atoi(offsetStr); err == nil && o >= 0 {
			offset = o
		}
	}

	// Mock data for demonstration
	wallets := []Wallet{
		{
			ID:        "wallet-1",
			UserID:    userID,
			Name:      "Main Wallet",
			Balance:   1000.50,
			Currency:  "USD",
			CreatedAt: time.Now().Add(-24 * time.Hour),
			UpdatedAt: time.Now(),
		},
		{
			ID:        "wallet-2",
			UserID:    userID,
			Name:      "Savings Wallet",
			Balance:   5000.00,
			Currency:  "USD",
			CreatedAt: time.Now().Add(-48 * time.Hour),
			UpdatedAt: time.Now().Add(-1 * time.Hour),
		},
	}

	response := map[string]interface{}{
		"wallets": wallets,
		"pagination": map[string]interface{}{
			"limit":  limit,
			"offset": offset,
			"total":  len(wallets),
		},
	}

	r.logger.Info(ctx, "wallets listed", 
		zap.String("user_id", userID),
		zap.Int("count", len(wallets)),
		zap.Int("limit", limit),
		zap.Int("offset", offset))

	r.SuccessResponse(w, response)
}

// createWalletHandler handles creating a new wallet
func (r *Router) createWalletHandler(w http.ResponseWriter, req *http.Request) {
	ctx := req.Context()

	var request CreateWalletRequest
	if err := json.NewDecoder(req.Body).Decode(&request); err != nil {
		r.ErrorResponse(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	// Basic validation
	if request.UserID == "" || request.Name == "" || request.Currency == "" {
		r.ErrorResponse(w, http.StatusBadRequest, "Missing required fields", nil)
		return
	}

	// Create wallet (mock implementation)
	wallet := Wallet{
		ID:        fmt.Sprintf("wallet-%d", time.Now().Unix()),
		UserID:    request.UserID,
		Name:      request.Name,
		Balance:   request.Balance,
		Currency:  request.Currency,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	r.logger.Info(ctx, "wallet created", 
		zap.String("wallet_id", wallet.ID),
		zap.String("user_id", wallet.UserID),
		zap.String("name", wallet.Name),
		zap.Float64("balance", wallet.Balance),
		zap.String("currency", wallet.Currency))

	r.JSONResponse(w, http.StatusCreated, map[string]interface{}{
		"success": true,
		"data":    wallet,
	})
}

// getWalletHandler handles getting a specific wallet
func (r *Router) getWalletHandler(w http.ResponseWriter, req *http.Request) {
	ctx := req.Context()
	walletID := chi.URLParam(req, "walletID")

	if walletID == "" {
		r.ErrorResponse(w, http.StatusBadRequest, "Wallet ID is required", nil)
		return
	}

	// Mock wallet data
	wallet := Wallet{
		ID:        walletID,
		UserID:    "user-123",
		Name:      "Main Wallet",
		Balance:   1000.50,
		Currency:  "USD",
		CreatedAt: time.Now().Add(-24 * time.Hour),
		UpdatedAt: time.Now(),
	}

	r.logger.Info(ctx, "wallet retrieved", 
		zap.String("wallet_id", walletID))

	r.SuccessResponse(w, wallet)
}

// updateWalletHandler handles updating a wallet
func (r *Router) updateWalletHandler(w http.ResponseWriter, req *http.Request) {
	ctx := req.Context()
	walletID := chi.URLParam(req, "walletID")

	if walletID == "" {
		r.ErrorResponse(w, http.StatusBadRequest, "Wallet ID is required", nil)
		return
	}

	var request CreateWalletRequest
	if err := json.NewDecoder(req.Body).Decode(&request); err != nil {
		r.ErrorResponse(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	// Update wallet (mock implementation)
	wallet := Wallet{
		ID:        walletID,
		UserID:    request.UserID,
		Name:      request.Name,
		Balance:   request.Balance,
		Currency:  request.Currency,
		CreatedAt: time.Now().Add(-24 * time.Hour),
		UpdatedAt: time.Now(),
	}

	r.logger.Info(ctx, "wallet updated", 
		zap.String("wallet_id", walletID),
		zap.String("name", wallet.Name),
		zap.Float64("balance", wallet.Balance))

	r.SuccessResponse(w, wallet)
}

// deleteWalletHandler handles deleting a wallet
func (r *Router) deleteWalletHandler(w http.ResponseWriter, req *http.Request) {
	ctx := req.Context()
	walletID := chi.URLParam(req, "walletID")

	if walletID == "" {
		r.ErrorResponse(w, http.StatusBadRequest, "Wallet ID is required", nil)
		return
	}

	r.logger.Info(ctx, "wallet deleted", 
		zap.String("wallet_id", walletID))

	r.JSONResponse(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"message": "Wallet deleted successfully",
	})
}

// listTransactionsHandler handles listing transactions
func (r *Router) listTransactionsHandler(w http.ResponseWriter, req *http.Request) {
	ctx := req.Context()
	
	walletID := req.URL.Query().Get("wallet_id")
	limitStr := req.URL.Query().Get("limit")
	offsetStr := req.URL.Query().Get("offset")

	limit := 10
	offset := 0

	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
			limit = l
		}
	}

	if offsetStr != "" {
		if o, err := strconv.Atoi(offsetStr); err == nil && o >= 0 {
			offset = o
		}
	}

	// Mock transaction data
	transactions := []Transaction{
		{
			ID:          "tx-1",
			WalletID:    walletID,
			Type:        "credit",
			Amount:      100.00,
			Description: "Initial deposit",
			CreatedAt:   time.Now().Add(-2 * time.Hour),
		},
		{
			ID:          "tx-2",
			WalletID:    walletID,
			Type:        "debit",
			Amount:      25.50,
			Description: "Purchase",
			CreatedAt:   time.Now().Add(-1 * time.Hour),
		},
	}

	response := map[string]interface{}{
		"transactions": transactions,
		"pagination": map[string]interface{}{
			"limit":  limit,
			"offset": offset,
			"total":  len(transactions),
		},
	}

	r.logger.Info(ctx, "transactions listed", 
		zap.String("wallet_id", walletID),
		zap.Int("count", len(transactions)))

	r.SuccessResponse(w, response)
}

// createTransactionHandler handles creating a new transaction
func (r *Router) createTransactionHandler(w http.ResponseWriter, req *http.Request) {
	ctx := req.Context()

	var request CreateTransactionRequest
	if err := json.NewDecoder(req.Body).Decode(&request); err != nil {
		r.ErrorResponse(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	// Basic validation
	if request.WalletID == "" || request.Type == "" || request.Amount <= 0 {
		r.ErrorResponse(w, http.StatusBadRequest, "Missing or invalid required fields", nil)
		return
	}

	// Create transaction (mock implementation)
	transaction := Transaction{
		ID:          fmt.Sprintf("tx-%d", time.Now().Unix()),
		WalletID:    request.WalletID,
		Type:        request.Type,
		Amount:      request.Amount,
		Description: request.Description,
		CreatedAt:   time.Now(),
	}

	r.logger.Info(ctx, "transaction created", 
		zap.String("transaction_id", transaction.ID),
		zap.String("wallet_id", transaction.WalletID),
		zap.String("type", transaction.Type),
		zap.Float64("amount", transaction.Amount))

	r.JSONResponse(w, http.StatusCreated, map[string]interface{}{
		"success": true,
		"data":    transaction,
	})
}

// getTransactionHandler handles getting a specific transaction
func (r *Router) getTransactionHandler(w http.ResponseWriter, req *http.Request) {
	ctx := req.Context()
	transactionID := chi.URLParam(req, "transactionID")

	if transactionID == "" {
		r.ErrorResponse(w, http.StatusBadRequest, "Transaction ID is required", nil)
		return
	}

	// Mock transaction data
	transaction := Transaction{
		ID:          transactionID,
		WalletID:    "wallet-1",
		Type:        "credit",
		Amount:      100.00,
		Description: "Initial deposit",
		CreatedAt:   time.Now().Add(-2 * time.Hour),
	}

	r.logger.Info(ctx, "transaction retrieved", 
		zap.String("transaction_id", transactionID))

	r.SuccessResponse(w, transaction)
}

// listSecretsHandler handles listing Vault secrets
func (r *Router) listSecretsHandler(w http.ResponseWriter, req *http.Request) {
	ctx := req.Context()

	if !r.config.IsVaultEnabled() {
		r.ErrorResponse(w, http.StatusServiceUnavailable, "Vault is not enabled", nil)
		return
	}

	secrets, err := r.config.ListSecrets(ctx, "secret/data/wallet/")
	if err != nil {
		r.ErrorResponse(w, http.StatusInternalServerError, "Failed to list secrets", err)
		return
	}

	response := map[string]interface{}{
		"secrets": secrets,
		"count":   len(secrets),
	}

	r.logger.Info(ctx, "secrets listed from vault", 
		zap.Int("count", len(secrets)))

	r.SuccessResponse(w, response)
}

// getSecretHandler handles getting a specific secret from Vault
func (r *Router) getSecretHandler(w http.ResponseWriter, req *http.Request) {
	ctx := req.Context()
	path := chi.URLParam(req, "path")

	if path == "" {
		r.ErrorResponse(w, http.StatusBadRequest, "Secret path is required", nil)
		return
	}

	if !r.config.IsVaultEnabled() {
		r.ErrorResponse(w, http.StatusServiceUnavailable, "Vault is not enabled", nil)
		return
	}

	secret, err := r.config.GetSecret(ctx, fmt.Sprintf("secret/data/wallet/%s", path))
	if err != nil {
		r.ErrorResponse(w, http.StatusNotFound, "Secret not found", err)
		return
	}

	// Don't log the actual secret content for security
	r.logger.Info(ctx, "secret retrieved from vault", 
		zap.String("path", path))

	r.SuccessResponse(w, secret)
}
