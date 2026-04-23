package main

import (
	"context"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/gunk2/go-base/internal/initialize"
	grpcserver "github.com/gunk2/go-base/internal/interfaces/grpc"
	"go.uber.org/zap"
)

func main() {
	cfg := initialize.LoadConfig()
	log := initialize.InitLogger(cfg.Logger)
	_ = initialize.InitPostgreSQLC(cfg.PostgreSQL, log)
	rdb := initialize.InitRedis(cfg.Redis, log)
	if strings.EqualFold(cfg.Redis.Mode, "sentinel") {
		rdb = initialize.InitRedisSentinel(cfg.Redis.Sentinel, log)
	}
	_ = initialize.InitJWT(cfg.JWT, rdb)

	otelShutdown := initialize.InitOTel(cfg.OTel, log)
	defer func() {
		if err := otelShutdown(context.Background()); err != nil {
			log.Error("OTel shutdown error", zap.Error(err))
		}
	}()

	port := cfg.GRPC.Port
	if port == 0 {
		port = 50051
	}

	server, err := grpcserver.NewServer(port, log,
		grpcserver.WithMaxRecvMsgSize(cfg.GRPC.MaxRecvMsgSize),
		grpcserver.WithMaxSendMsgSize(cfg.GRPC.MaxSendMsgSize),
		grpcserver.WithReflection(cfg.GRPC.EnableReflection),
	)
	if err != nil {
		log.Fatal("Failed to create gRPC server", zap.Error(err))
	}

	// Register your gRPC services here
	// Example: ticketpb.RegisterTicketServiceServer(server.GRPCServer(), ticketService)

	errChan := make(chan error, 1)
	go func() {
		if err := server.Start(); err != nil {
			errChan <- err
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	select {
	case err := <-errChan:
		log.Fatal("gRPC server error", zap.Error(err))
	case sig := <-quit:
		log.Info("Received shutdown signal", zap.String("signal", sig.String()))
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Error("gRPC server shutdown error", zap.Error(err))
	}

	log.Info("gRPC server stopped")
}
