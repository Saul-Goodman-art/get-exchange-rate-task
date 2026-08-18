// Package grpc implements the gRPC transport layer for the service.
package grpc

import (
	"context"
	"fmt"

	pb "usdt-rate/api/proto"
	"usdt-rate/internal/models"
)

// RatesService defines the business logic interface for rate operations.
type RatesService interface {
	GetRates(ctx context.Context) (*models.Rate, error)
}

// RatesRepository defines the database interface for health checking.
type RatesRepository interface {
	Ping(ctx context.Context) error
}

// Handler implements the gRPC service interface.
type Handler struct {
	pb.UnimplementedRatesServiceServer
	ratesService RatesService
	ratesRepo    RatesRepository
}

// NewHandler creates a new gRPC handler instance.
func NewHandler(ratesService RatesService, ratesRepo RatesRepository) *Handler {
	return &Handler{
		ratesService: ratesService,
		ratesRepo:    ratesRepo,
	}
}

// GetRates fetches current USDT rate via service layer and returns it to the client.
// Transport layer is responsible for converting domain model to protobuf response.
func (h *Handler) GetRates(ctx context.Context, _ *pb.GetRatesRequest) (*pb.GetRatesResponse, error) {
	rate, err := h.ratesService.GetRates(ctx)
	if err != nil {
		return nil, fmt.Errorf("handler.GetRates: %w", err)
	}

	return &pb.GetRatesResponse{
		Ask:       rate.Ask,
		Bid:       rate.Bid,
		Timestamp: rate.Timestamp.Unix(),
	}, nil
}

// HealthCheck returns the health status of the service.
func (h *Handler) HealthCheck(ctx context.Context, _ *pb.HealthCheckRequest) (*pb.HealthCheckResponse, error) {
	if err := h.ratesRepo.Ping(ctx); err != nil {
		return &pb.HealthCheckResponse{
			IsHealthy: false,
			Status:    fmt.Sprintf("Database error: %v", err),
		}, nil
	}
	return &pb.HealthCheckResponse{
		IsHealthy: true,
		Status:    "OK",
	}, nil
}
