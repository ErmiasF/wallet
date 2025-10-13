package http

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"gitlab.com/microservices3192527/wallet/config"
	"gitlab.com/microservices3192527/wallet/platform/database"
	"gitlab.com/microservices3192527/wallet/platform/logger"
	"go.uber.org/zap"
)

// RouterConfig holds configuration for the HTTP router
type RouterConfig struct {
	EnableCORS      bool
	EnableLogging   bool
	EnableRecovery  bool
	EnableCompress  bool
	EnableTimeout   bool
	TimeoutDuration time.Duration
}

// DefaultRouterConfig returns default router configuration
func DefaultRouterConfig() *RouterConfig {
	return &RouterConfig{
		EnableCORS:      true,
		EnableLogging:   true,
		EnableRecovery:  true,
		EnableCompress:  true,
		EnableTimeout:   true,
		TimeoutDuration: 30 * time.Second,
	}
}

// Router wraps the Chi router with additional functionality
type Router struct {
	chi.Router
	config    *config.VaultConfig
	dbManager *database.DatabaseManager
	logger    logger.Logger
}

// NewRouter creates a new HTTP router with middleware
func NewRouter(cfg *config.VaultConfig, dbManager *database.DatabaseManager, log logger.Logger) *Router {
	return NewRouterWithConfig(cfg, dbManager, log, DefaultRouterConfig())
}

// NewRouterWithConfig creates a new HTTP router with custom configuration
func NewRouterWithConfig(cfg *config.VaultConfig, dbManager *database.DatabaseManager, log logger.Logger, routerConfig *RouterConfig) *Router {
	r := chi.NewRouter()

	// Add middleware
	if routerConfig.EnableRecovery {
		r.Use(middleware.Recoverer)
	}

	if routerConfig.EnableLogging {
		r.Use(LoggingMiddleware(log))
	}

	if routerConfig.EnableTimeout {
		r.Use(middleware.Timeout(routerConfig.TimeoutDuration))
	}

	if routerConfig.EnableCompress {
		r.Use(middleware.Compress(5))
	}

	if routerConfig.EnableCORS {
		r.Use(cors.Handler(cors.Options{
			AllowedOrigins:   []string{"*"},
			AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
			AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
			ExposedHeaders:   []string{"Link"},
			AllowCredentials: true,
			MaxAge:           300,
		}))
	}

	// Add request ID middleware
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)

	// Add custom middleware for context enrichment
	r.Use(ContextMiddleware(log))

	router := &Router{
		Router:    r,
		config:    cfg,
		dbManager: dbManager,
		logger:    log,
	}

	// Set up routes
	router.setupRoutes()

	return router
}

// setupRoutes configures all the application routes
func (r *Router) setupRoutes() {
	// Health check routes
	r.Router.Get("/health", r.healthHandler)
	r.Router.Get("/db/health", r.databaseHealthHandler)

	// API routes
	r.Router.Route("/api/v1", func(router chi.Router) {
		// Wallet routes
		router.Route("/wallets", func(router chi.Router) {
			router.Get("/", r.listWalletsHandler)
			router.Post("/", r.createWalletHandler)
			router.Get("/{walletID}", r.getWalletHandler)
			router.Put("/{walletID}", r.updateWalletHandler)
			router.Delete("/{walletID}", r.deleteWalletHandler)
		})

		// Transaction routes
		router.Route("/transactions", func(router chi.Router) {
			router.Get("/", r.listTransactionsHandler)
			router.Post("/", r.createTransactionHandler)
			router.Get("/{transactionID}", r.getTransactionHandler)
		})

		// Vault routes (if enabled)
		if r.config.IsVaultEnabled() {
			router.Route("/vault", func(router chi.Router) {
				router.Get("/secrets", r.listSecretsHandler)
				router.Get("/secrets/{path}", r.getSecretHandler)
			})
		}
	})

	// Root route
	r.Router.Get("/", r.rootHandler)
}

// LoggingMiddleware creates a logging middleware that integrates with our logger
func LoggingMiddleware(log logger.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()

			// Create a custom response writer to capture status code
			ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)

			// Process request
			next.ServeHTTP(ww, r)

			// Log the request
			duration := time.Since(start)

			// Add HTTP request information to context for logging
			ctx := r.Context()
			ctx = context.WithValue(ctx, "http_method", r.Method)
			ctx = context.WithValue(ctx, "http_url", r.URL.String())
			ctx = context.WithValue(ctx, "http_user_agent", r.UserAgent())
			ctx = context.WithValue(ctx, "http_remote_addr", r.RemoteAddr)
			ctx = context.WithValue(ctx, "http_status_code", ww.Status())
			ctx = context.WithValue(ctx, "http_response_size", int64(ww.BytesWritten()))
			ctx = context.WithValue(ctx, "request-start-time", start)

			// Log at different levels based on status code
			switch {
			case ww.Status() >= 500:
				log.Error(ctx, "HTTP request completed",
					zap.String("method", r.Method),
					zap.String("url", r.URL.String()),
					zap.Int("status", ww.Status()),
					zap.Duration("duration", duration),
					zap.String("user_agent", r.UserAgent()),
					zap.String("remote_addr", r.RemoteAddr),
					zap.Int64("bytes_written", int64(ww.BytesWritten())),
				)
			case ww.Status() >= 400:
				log.Warn(ctx, "HTTP request completed",
					zap.String("method", r.Method),
					zap.String("url", r.URL.String()),
					zap.Int("status", ww.Status()),
					zap.Duration("duration", duration),
					zap.String("user_agent", r.UserAgent()),
					zap.String("remote_addr", r.RemoteAddr),
					zap.Int64("bytes_written", int64(ww.BytesWritten())),
				)
			default:
				log.Info(ctx, "HTTP request completed",
					zap.String("method", r.Method),
					zap.String("url", r.URL.String()),
					zap.Int("status", ww.Status()),
					zap.Duration("duration", duration),
					zap.String("user_agent", r.UserAgent()),
					zap.String("remote_addr", r.RemoteAddr),
					zap.Int64("bytes_written", int64(ww.BytesWritten())),
				)
			}
		})
	}
}

// ContextMiddleware enriches the request context with additional information
func ContextMiddleware(log logger.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Add request start time to context
			ctx := context.WithValue(r.Context(), "request-start-time", time.Now())

			// Add request ID to context if available
			if requestID := r.Header.Get("X-Request-ID"); requestID != "" {
				ctx = context.WithValue(ctx, "request_id", requestID)
			}

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// JSONResponse sends a JSON response
func (r *Router) JSONResponse(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	if err := json.NewEncoder(w).Encode(data); err != nil {
		r.logger.Error(context.Background(), "failed to encode JSON response", zap.Error(err))
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}

// ErrorResponse sends an error response
func (r *Router) ErrorResponse(w http.ResponseWriter, statusCode int, message string, err error) {
	response := map[string]interface{}{
		"error":   true,
		"message": message,
		"code":    statusCode,
	}

	if err != nil {
		response["details"] = err.Error()
	}

	r.JSONResponse(w, statusCode, response)
}

// SuccessResponse sends a success response
func (r *Router) SuccessResponse(w http.ResponseWriter, data interface{}) {
	response := map[string]interface{}{
		"success": true,
		"data":    data,
	}

	r.JSONResponse(w, http.StatusOK, response)
}
