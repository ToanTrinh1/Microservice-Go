package grpc

import (
	"context"
	"fmt"
	"net"
	"time"

	"github.com/gunk2/go-base/pkg/logger"
	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/keepalive"
	"google.golang.org/grpc/reflection"
)

type Server struct {
	grpcServer   *grpc.Server
	healthServer *health.Server
	listener     net.Listener
	port         int
	logger       *logger.LoggerZap
}

type ServerOption func(*serverConfig)

type serverConfig struct {
	maxRecvMsgSize     int
	maxSendMsgSize     int
	maxConcurrentStreams uint32
	enableReflection   bool
	enableOTel         bool
	unaryInterceptors  []grpc.UnaryServerInterceptor
	streamInterceptors []grpc.StreamServerInterceptor
}

func defaultServerConfig() *serverConfig {
	return &serverConfig{
		maxRecvMsgSize:     4 * 1024 * 1024,  // 4MB
		maxSendMsgSize:     4 * 1024 * 1024,  // 4MB
		maxConcurrentStreams: 100,
		enableReflection:   true,
		enableOTel:         true,
	}
}

func WithMaxRecvMsgSize(size int) ServerOption {
	return func(c *serverConfig) {
		c.maxRecvMsgSize = size
	}
}

func WithMaxSendMsgSize(size int) ServerOption {
	return func(c *serverConfig) {
		c.maxSendMsgSize = size
	}
}

func WithMaxConcurrentStreams(n uint32) ServerOption {
	return func(c *serverConfig) {
		c.maxConcurrentStreams = n
	}
}

func WithReflection(enable bool) ServerOption {
	return func(c *serverConfig) {
		c.enableReflection = enable
	}
}

func WithOTel(enable bool) ServerOption {
	return func(c *serverConfig) {
		c.enableOTel = enable
	}
}

func WithUnaryInterceptor(interceptor grpc.UnaryServerInterceptor) ServerOption {
	return func(c *serverConfig) {
		c.unaryInterceptors = append(c.unaryInterceptors, interceptor)
	}
}

func WithStreamInterceptor(interceptor grpc.StreamServerInterceptor) ServerOption {
	return func(c *serverConfig) {
		c.streamInterceptors = append(c.streamInterceptors, interceptor)
	}
}

func NewServer(port int, log *logger.LoggerZap, opts ...ServerOption) (*Server, error) {
	cfg := defaultServerConfig()
	for _, opt := range opts {
		opt(cfg)
	}

	grpcOpts := []grpc.ServerOption{
		grpc.MaxRecvMsgSize(cfg.maxRecvMsgSize),
		grpc.MaxSendMsgSize(cfg.maxSendMsgSize),
		grpc.MaxConcurrentStreams(cfg.maxConcurrentStreams),
		grpc.KeepaliveParams(keepalive.ServerParameters{
			MaxConnectionIdle:     15 * time.Minute,
			MaxConnectionAge:      30 * time.Minute,
			MaxConnectionAgeGrace: 5 * time.Minute,
			Time:                  5 * time.Minute,
			Timeout:               1 * time.Minute,
		}),
		grpc.KeepaliveEnforcementPolicy(keepalive.EnforcementPolicy{
			MinTime:             1 * time.Minute,
			PermitWithoutStream: true,
		}),
	}

	var unaryInterceptors []grpc.UnaryServerInterceptor
	var streamInterceptors []grpc.StreamServerInterceptor

	if cfg.enableOTel {
		grpcOpts = append(grpcOpts, grpc.StatsHandler(otelgrpc.NewServerHandler()))
	}

	unaryInterceptors = append(unaryInterceptors, LoggingUnaryInterceptor(log))
	unaryInterceptors = append(unaryInterceptors, RecoveryUnaryInterceptor(log))
	unaryInterceptors = append(unaryInterceptors, cfg.unaryInterceptors...)

	streamInterceptors = append(streamInterceptors, LoggingStreamInterceptor(log))
	streamInterceptors = append(streamInterceptors, RecoveryStreamInterceptor(log))
	streamInterceptors = append(streamInterceptors, cfg.streamInterceptors...)

	grpcOpts = append(grpcOpts, grpc.ChainUnaryInterceptor(unaryInterceptors...))
	grpcOpts = append(grpcOpts, grpc.ChainStreamInterceptor(streamInterceptors...))

	grpcServer := grpc.NewServer(grpcOpts...)

	healthServer := health.NewServer()
	healthpb.RegisterHealthServer(grpcServer, healthServer)

	if cfg.enableReflection {
		reflection.Register(grpcServer)
	}

	return &Server{
		grpcServer:   grpcServer,
		healthServer: healthServer,
		port:         port,
		logger:       log,
	}, nil
}

func (s *Server) GRPCServer() *grpc.Server {
	return s.grpcServer
}

func (s *Server) SetServingStatus(service string, status healthpb.HealthCheckResponse_ServingStatus) {
	s.healthServer.SetServingStatus(service, status)
}

func (s *Server) Start() error {
	addr := fmt.Sprintf(":%d", s.port)
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("failed to listen on %s: %w", addr, err)
	}
	s.listener = listener

	s.logger.Info("Starting gRPC server",
		zap.Int("port", s.port),
	)

	s.healthServer.SetServingStatus("", healthpb.HealthCheckResponse_SERVING)

	return s.grpcServer.Serve(listener)
}

func (s *Server) Shutdown(ctx context.Context) error {
	s.logger.Info("Shutting down gRPC server...")

	s.healthServer.SetServingStatus("", healthpb.HealthCheckResponse_NOT_SERVING)

	stopped := make(chan struct{})
	go func() {
		s.grpcServer.GracefulStop()
		close(stopped)
	}()

	select {
	case <-ctx.Done():
		s.grpcServer.Stop()
		return ctx.Err()
	case <-stopped:
		return nil
	}
}
