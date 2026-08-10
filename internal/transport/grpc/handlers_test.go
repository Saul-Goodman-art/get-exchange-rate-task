package grpc

import (
	"context"
	"errors"
	"testing"
	"time"
	"usdt-rate/internal/models"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	pb "usdt-rate/api/proto"
)

// --- Mocks ---

type mockRatesService struct {
	getRatesFunc func(ctx context.Context) (*models.Rate, error)
}

func (m *mockRatesService) GetRates(ctx context.Context) (*models.Rate, error) {
	if m.getRatesFunc != nil {
		return m.getRatesFunc(ctx)
	}
	return nil, errors.New("not implemented")
}

type mockRatesRepository struct {
	pingFunc func(ctx context.Context) error
}

func (m *mockRatesRepository) Ping(ctx context.Context) error {
	if m.pingFunc != nil {
		return m.pingFunc(ctx)
	}
	return nil
}

// --- Tests for GetRates ---

func TestHandler_GetRates_Success(t *testing.T) {
	// Arrange
	now := time.Now()
	service := &mockRatesService{
		getRatesFunc: func(ctx context.Context) (*models.Rate, error) {
			return &models.Rate{
				Ask:       63476.09,
				Bid:       63476.08,
				Timestamp: now,
			}, nil
		},
	}
	repo := &mockRatesRepository{}
	handler := NewHandler(service, repo)

	req := &pb.GetRatesRequest{}

	// Act
	resp, err := handler.GetRates(context.Background(), req)

	// Assert
	require.NoError(t, err)
	require.NotNil(t, resp)
	assert.InDelta(t, 63476.09, resp.Ask, 1e-9)
	assert.InDelta(t, 63476.08, resp.Bid, 1e-9)
	assert.Equal(t, now.Unix(), resp.Timestamp)
}

func TestHandler_GetRates_ServiceError(t *testing.T) {
	// Arrange
	service := &mockRatesService{
		getRatesFunc: func(ctx context.Context) (*models.Rate, error) {
			return nil, errors.New("exchange timeout")
		},
	}
	repo := &mockRatesRepository{}
	handler := NewHandler(service, repo)

	req := &pb.GetRatesRequest{}

	// Act
	resp, err := handler.GetRates(context.Background(), req)

	// Assert
	require.Error(t, err)
	assert.Nil(t, resp)
	assert.Contains(t, err.Error(), "handler.GetRates")
	assert.Contains(t, err.Error(), "exchange timeout")
}

func TestHandler_GetRates_ContextCanceled(t *testing.T) {
	// Arrange
	service := &mockRatesService{
		getRatesFunc: func(ctx context.Context) (*models.Rate, error) {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			default:
			}
			return nil, errors.New("unexpected")
		},
	}
	repo := &mockRatesRepository{}
	handler := NewHandler(service, repo)

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Cancel immediately

	req := &pb.GetRatesRequest{}

	// Act
	resp, err := handler.GetRates(ctx, req)

	// Assert
	require.Error(t, err)
	assert.Nil(t, resp)
	assert.Contains(t, err.Error(), "context canceled")
}

// --- Tests for HealthCheck ---

func TestHandler_HealthCheck_Healthy(t *testing.T) {
	// Arrange
	service := &mockRatesService{}
	repo := &mockRatesRepository{
		pingFunc: func(ctx context.Context) error {
			return nil // DB is healthy
		},
	}
	handler := NewHandler(service, repo)

	req := &pb.HealthCheckRequest{}

	// Act
	resp, err := handler.HealthCheck(context.Background(), req)

	// Assert
	require.NoError(t, err)
	require.NotNil(t, resp)
	assert.True(t, resp.IsHealthy)
	assert.Equal(t, "OK", resp.Status)
}

func TestHandler_HealthCheck_Unhealthy(t *testing.T) {
	// Arrange
	dbErr := errors.New("connection refused")
	service := &mockRatesService{}
	repo := &mockRatesRepository{
		pingFunc: func(ctx context.Context) error {
			return dbErr
		},
	}
	handler := NewHandler(service, repo)

	req := &pb.HealthCheckRequest{}

	// Act
	resp, err := handler.HealthCheck(context.Background(), req)

	// Assert
	require.NoError(t, err) // HealthCheck should not return gRPC error, just unhealthy status
	require.NotNil(t, resp)
	assert.False(t, resp.IsHealthy)
	assert.Contains(t, resp.Status, "Database error:")
	assert.Contains(t, resp.Status, "connection refused")
}
