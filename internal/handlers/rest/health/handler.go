package health

import (
	"net/http"
	"time"

	"gitlab.com/microservices3192527/wallet/config"
	"gitlab.com/microservices3192527/wallet/internal/handlers/middleware"
	"gitlab.com/microservices3192527/wallet/platform/database"
	"gitlab.com/microservices3192527/wallet/platform/kafka"
	"gitlab.com/microservices3192527/wallet/platform/logger"
	"go.uber.org/zap"
)

type Handler interface {
	HealthCheck(w http.ResponseWriter, req *http.Request)
	DatabaseHealthCheck(w http.ResponseWriter, req *http.Request)
	KafkaHealthCheck(w http.ResponseWriter, req *http.Request)
	VaultHealthCheck(w http.ResponseWriter, req *http.Request)
	ComprehensiveHealthCheck(w http.ResponseWriter, req *http.Request)
}

type HealthHandler struct {
	db           *database.DatabaseManager
	kafkaManager *kafka.KafkaManager
	vaultConfig  *config.VaultConfig
	logger       logger.Logger
}

type HealthResponse struct {
	Status    string    `json:"status"`
	Timestamp time.Time `json:"timestamp"`
	Service   string    `json:"service"`
	Version   string    `json:"version"`
}

type DatabaseHealthResponse struct {
	Status    string    `json:"status"`
	Timestamp time.Time `json:"timestamp"`
	Service   string    `json:"service"`
	Database  string    `json:"database"`
	Details   string    `json:"details,omitempty"`
}

type KafkaHealthResponse struct {
	Status    string    `json:"status"`
	Timestamp time.Time `json:"timestamp"`
	Service   string    `json:"service"`
	Kafka     string    `json:"kafka"`
	Brokers   string    `json:"brokers"`
	Details   string    `json:"details,omitempty"`
}

type VaultHealthResponse struct {
	Status    string    `json:"status"`
	Timestamp time.Time `json:"timestamp"`
	Service   string    `json:"service"`
	Vault     string    `json:"vault"`
	Address   string    `json:"address"`
	Details   string    `json:"details,omitempty"`
}

type ComprehensiveHealthResponse struct {
	Status    string                 `json:"status"`
	Timestamp time.Time              `json:"timestamp"`
	Service   string                 `json:"service"`
	Version   string                 `json:"version"`
	Checks    map[string]interface{} `json:"checks"`
	Summary   HealthSummary          `json:"summary"`
}

type HealthSummary struct {
	Total     int `json:"total"`
	Healthy   int `json:"healthy"`
	Unhealthy int `json:"unhealthy"`
}

// HealthCheck performs a basic health check
// @Summary      Basic health check
// @Description  Check if the service is running and healthy
// @Tags         health
// @Accept       json
// @Produce      json
// @Success      200 {object} middleware.SuccessResponse{data=HealthResponse} "Service is healthy"
// @Router       /health [get]
func (h *HealthHandler) HealthCheck(w http.ResponseWriter, req *http.Request) {
	ctx := req.Context()

	response := HealthResponse{
		Status:    "healthy",
		Timestamp: time.Now().UTC(),
		Service:   "wallet-service",
		Version:   "1.0.0",
	}

	h.logger.Info(ctx, "health check requested",
		zap.String("status", response.Status),
		zap.String("service", response.Service),
		zap.String("version", response.Version))

	middleware.WriteJSONResponse(w, http.StatusOK, "Service is healthy", response)
}

// DatabaseHealthCheck implements Handler.
func (h *HealthHandler) DatabaseHealthCheck(w http.ResponseWriter, req *http.Request) {
	ctx := req.Context()

	// Check database connectivity
	err := h.db.HealthCheck(ctx)
	if err != nil {
		h.logger.Error(ctx, "database health check failed", zap.Error(err))

		response := DatabaseHealthResponse{
			Status:    "unhealthy",
			Timestamp: time.Now().UTC(),
			Service:   "wallet-service",
			Database:  "postgresql",
			Details:   err.Error(),
		}

		middleware.WriteJSONResponse(w, http.StatusServiceUnavailable, "Database is unhealthy", response)
		return
	}

	response := DatabaseHealthResponse{
		Status:    "healthy",
		Timestamp: time.Now().UTC(),
		Service:   "wallet-service",
		Database:  "postgresql",
	}

	h.logger.Info(ctx, "database health check passed",
		zap.String("status", response.Status),
		zap.String("database", response.Database))

	middleware.WriteJSONResponse(w, http.StatusOK, "Database is healthy", response)
}

// KafkaHealthCheck implements Handler.
func (h *HealthHandler) KafkaHealthCheck(w http.ResponseWriter, req *http.Request) {
	ctx := req.Context()

	// Check Kafka connectivity
	err := h.kafkaManager.HealthCheck(ctx)
	if err != nil {
		h.logger.Error(ctx, "kafka health check failed", zap.Error(err))

		response := KafkaHealthResponse{
			Status:    "unhealthy",
			Timestamp: time.Now().UTC(),
			Service:   "wallet-service",
			Kafka:     "kafka",
			Brokers:   h.vaultConfig.KafkaBrokers,
			Details:   err.Error(),
		}

		middleware.WriteJSONResponse(w, http.StatusServiceUnavailable, "Kafka is unhealthy", response)
		return
	}

	response := KafkaHealthResponse{
		Status:    "healthy",
		Timestamp: time.Now().UTC(),
		Service:   "wallet-service",
		Kafka:     "kafka",
		Brokers:   h.vaultConfig.KafkaBrokers,
	}

	h.logger.Info(ctx, "kafka health check passed",
		zap.String("status", response.Status),
		zap.String("brokers", response.Brokers))

	middleware.WriteJSONResponse(w, http.StatusOK, "Kafka is healthy", response)
}

// VaultHealthCheck implements Handler.
func (h *HealthHandler) VaultHealthCheck(w http.ResponseWriter, req *http.Request) {
	ctx := req.Context()

	// Check Vault connectivity and configuration
	if !h.vaultConfig.IsVaultEnabled() {
		h.logger.Error(ctx, "vault health check failed - vault not enabled or configured")

		response := VaultHealthResponse{
			Status:    "unhealthy",
			Timestamp: time.Now().UTC(),
			Service:   "wallet-service",
			Vault:     "vault",
			Address:   h.vaultConfig.VaultAddress,
			Details:   "Vault is not enabled or properly configured",
		}

		middleware.WriteJSONResponse(w, http.StatusServiceUnavailable, "Vault is unhealthy", response)
		return
	}

	// Try to read a test secret to verify connectivity
	_, err := h.vaultConfig.GetSecret(ctx, "secret/data/wallet/health-check")
	if err != nil {
		h.logger.Warn(ctx, "vault health check - could not read test secret", zap.Error(err))
		// This is not necessarily a failure, as the secret might not exist
	}

	response := VaultHealthResponse{
		Status:    "healthy",
		Timestamp: time.Now().UTC(),
		Service:   "wallet-service",
		Vault:     "vault",
		Address:   h.vaultConfig.VaultAddress,
	}

	h.logger.Info(ctx, "vault health check passed",
		zap.String("status", response.Status),
		zap.String("address", response.Address))

	middleware.WriteJSONResponse(w, http.StatusOK, "Vault is healthy", response)
}

// ComprehensiveHealthCheck performs a comprehensive health check
// @Summary      Comprehensive health check
// @Description  Check the health of all service dependencies including database, Kafka, and Vault
// @Tags         health
// @Accept       json
// @Produce      json
// @Success      200 {object} middleware.SuccessResponse{data=ComprehensiveHealthResponse} "All services are healthy"
// @Success      503 {object} middleware.SuccessResponse{data=ComprehensiveHealthResponse} "Some services are unhealthy"
// @Router       /health/comprehensive [get]
func (h *HealthHandler) ComprehensiveHealthCheck(w http.ResponseWriter, req *http.Request) {
	ctx := req.Context()

	checks := make(map[string]interface{})
	summary := HealthSummary{Total: 4, Healthy: 0, Unhealthy: 0}
	overallStatus := "healthy"

	// Check Database
	dbErr := h.db.HealthCheck(ctx)
	if dbErr != nil {
		checks["database"] = map[string]interface{}{
			"status": "unhealthy",
			"error":  dbErr.Error(),
		}
		summary.Unhealthy++
		overallStatus = "unhealthy"
	} else {
		checks["database"] = map[string]interface{}{
			"status": "healthy",
		}
		summary.Healthy++
	}

	// Check Kafka
	kafkaErr := h.kafkaManager.HealthCheck(ctx)
	if kafkaErr != nil {
		checks["kafka"] = map[string]interface{}{
			"status": "unhealthy",
			"error":  kafkaErr.Error(),
		}
		summary.Unhealthy++
		overallStatus = "unhealthy"
	} else {
		checks["kafka"] = map[string]interface{}{
			"status": "healthy",
		}
		summary.Healthy++
	}

	// Check Vault
	if !h.vaultConfig.IsVaultEnabled() {
		checks["vault"] = map[string]interface{}{
			"status": "unhealthy",
			"error":  "Vault is not enabled or properly configured",
		}
		summary.Unhealthy++
		overallStatus = "unhealthy"
	} else {
		checks["vault"] = map[string]interface{}{
			"status": "healthy",
		}
		summary.Healthy++
	}

	// Check Service (always healthy if we can respond)
	checks["service"] = map[string]interface{}{
		"status": "healthy",
	}
	summary.Healthy++

	response := ComprehensiveHealthResponse{
		Status:    overallStatus,
		Timestamp: time.Now().UTC(),
		Service:   "wallet-service",
		Version:   "1.0.0",
		Checks:    checks,
		Summary:   summary,
	}

	statusCode := http.StatusOK
	if overallStatus == "unhealthy" {
		statusCode = http.StatusServiceUnavailable
	}

	h.logger.Info(ctx, "comprehensive health check completed",
		zap.String("status", overallStatus),
		zap.Int("total", summary.Total),
		zap.Int("healthy", summary.Healthy),
		zap.Int("unhealthy", summary.Unhealthy))

	middleware.WriteJSONResponse(w, statusCode, "Comprehensive health check completed", response)
}

func NewHealthHandler(db *database.DatabaseManager, kafkaManager *kafka.KafkaManager, vaultConfig *config.VaultConfig, logger logger.Logger) Handler {
	return &HealthHandler{
		db:           db,
		kafkaManager: kafkaManager,
		vaultConfig:  vaultConfig,
		logger:       logger,
	}
}
