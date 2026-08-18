package grpc

import (
	"context"
	"fmt"
	"net"
	"time"

	grpc_prometheus "github.com/grpc-ecosystem/go-grpc-prometheus"
	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"go.uber.org/zap"
	googlegrpc "google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	pb "usdt-rate/api/proto"
)

// Server wraps gRPC server and its configuration.
type Server struct {
	grpcServer *googlegrpc.Server
	handler    *Handler
	port       string
	logger     *zap.Logger
}

func unaryServerLoggerInterceptor(logger *zap.Logger) googlegrpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req interface{},
		info *googlegrpc.UnaryServerInfo,
		handler googlegrpc.UnaryHandler,
	) (interface{}, error) {
		start := time.Now()
		resp, err := handler(ctx, req)
		duration := time.Since(start)

		if err != nil {
			logger.Error("gRPC request failed",
				zap.String("method", info.FullMethod),
				zap.Duration("duration", duration),
				zap.Error(err),
			)
		} else {
			logger.Debug("gRPC request handled successfully",
				zap.String("method", info.FullMethod),
				zap.Duration("duration", duration),
			)
		}
		return resp, err
	}
}

// NewServer creates a new gRPC server instance.
func NewServer(
	port string,
	ratesService RatesService,
	ratesRepo RatesRepository,
	logger *zap.Logger,
) *Server {
	grpcServer := googlegrpc.NewServer(
		googlegrpc.ChainUnaryInterceptor(
			grpc_prometheus.UnaryServerInterceptor,
			unaryServerLoggerInterceptor(logger),
		),
		googlegrpc.StatsHandler(otelgrpc.NewServerHandler()),
	)

	handler := NewHandler(ratesService, ratesRepo)
	pb.RegisterRatesServiceServer(grpcServer, handler)
	reflection.Register(grpcServer)

	grpc_prometheus.EnableHandlingTimeHistogram()
	grpc_prometheus.Register(grpcServer)

	return &Server{
		grpcServer: grpcServer,
		handler:    handler,
		port:       port,
		logger:     logger,
	}
}

// Start starts the gRPC server and begins serving requests.
func (s *Server) Start() error {
	lis, err := net.Listen("tcp", s.port)
	if err != nil {
		return fmt.Errorf("failed to listen on port %s: %w", s.port, err)
	}
	s.logger.Info("🚀 gRPC server is listening", zap.String("port", s.port))
	return s.grpcServer.Serve(lis)
}

// GracefulStop gracefully stops the gRPC server.
func (s *Server) GracefulStop() {
	s.logger.Info("⏳ Stopping gRPC server gracefully...")
	s.grpcServer.GracefulStop()
	s.logger.Info("✅ gRPC server stopped.")
}
