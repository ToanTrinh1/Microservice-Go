package initialize

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gunk2/go-base/pkg/logger"
	"github.com/gunk2/go-base/pkg/settings"
	"go.uber.org/zap"
)

type Server struct {
	httpServer      *http.Server
	shutdownTimeout time.Duration
	cleanupFuncs    []func(context.Context) error
	logger          *logger.LoggerZap
}

type ServerOption func(*Server)

func WithShutdownTimeout(d time.Duration) ServerOption {
	return func(s *Server) {
		s.shutdownTimeout = d
	}
}

func WithCleanupFunc(fn func(context.Context) error) ServerOption {
	return func(s *Server) {
		s.cleanupFuncs = append(s.cleanupFuncs, fn)
	}
}

func NewServer(router *gin.Engine, addr string, log *logger.LoggerZap, opts ...ServerOption) *Server {
	s := &Server{
		httpServer: &http.Server{
			Addr:         addr,
			Handler:      router,
			ReadTimeout:  15 * time.Second,
			WriteTimeout: 15 * time.Second,
			IdleTimeout:  60 * time.Second,
		},
		shutdownTimeout: 30 * time.Second,
		logger:          log,
	}

	for _, opt := range opts {
		opt(s)
	}

	return s
}

func (s *Server) Start() error {
	errChan := make(chan error, 1)

	go func() {
		s.logger.Info("Starting HTTP server",
			zap.String("addr", s.httpServer.Addr),
		)
		if err := s.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			errChan <- err
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	select {
	case err := <-errChan:
		return err
	case sig := <-quit:
		s.logger.Info("Received shutdown signal",
			zap.String("signal", sig.String()),
		)
	}

	return s.Shutdown()
}

func (s *Server) Shutdown() error {
	ctx, cancel := context.WithTimeout(context.Background(), s.shutdownTimeout)
	defer cancel()

	s.logger.Info("Initiating graceful shutdown...")

	if err := s.httpServer.Shutdown(ctx); err != nil {
		s.logger.Error("HTTP server shutdown error", zap.Error(err))
		return err
	}
	s.logger.Info("HTTP server stopped")

	for i, cleanup := range s.cleanupFuncs {
		if err := cleanup(ctx); err != nil {
			s.logger.Error("Cleanup function error",
				zap.Int("index", i),
				zap.Error(err),
			)
		}
	}

	s.logger.Info("Graceful shutdown completed")
	return nil
}

func RunWithGracefulShutdown(router *gin.Engine, cfg settings.ServerSetting, log *logger.LoggerZap, opts ...ServerOption) error {
	addr := ":8080"
	if cfg.Port > 0 {
		addr = fmt.Sprintf(":%d", cfg.Port)
	}

	server := NewServer(router, addr, log, opts...)
	return server.Start()
}
