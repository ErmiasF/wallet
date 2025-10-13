package server

import (
	"context"
	"errors"
	"fmt"
	"gitlab.com/microservices3192527/wallet/config"
	"gitlab.com/microservices3192527/wallet/platform/logger"
	"go.uber.org/zap"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

type HttpServer struct {
	server *http.Server
}

func (s *HttpServer) Start(ctx context.Context, logger logger.Logger) {
	go func() {
		logger.Info(ctx, "server is on", zap.String("port", s.server.Addr))
		if err := s.server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Fatal(ctx, "failed to start server", zap.Error(err))
		}
	}()
}

func (s *HttpServer) Shutdown(ctx context.Context, logger logger.Logger) {
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	<-quit
	logger.Info(ctx, "shutting down server...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := s.server.Shutdown(shutdownCtx); err != nil {
		logger.Fatal(ctx, "failed to shutdown server", zap.Error(err))
	} else {
		logger.Info(ctx, "server gracefully stopped")
	}
}

func NewHttpServer(config *config.VaultConfig, handler http.Handler) *HttpServer {
	srv := &http.Server{
		Addr:    fmt.Sprintf(":%v", config.Port),
		Handler: handler,
	}

	return &HttpServer{server: srv}
}
