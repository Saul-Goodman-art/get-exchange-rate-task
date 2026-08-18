package services

import (
	"context"
	"errors"
	"go.uber.org/zap/zapcore"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"go.uber.org/zap/zaptest/observer"
	"usdt-rate/internal/exchange"
	"usdt-rate/internal/models"
)

type mockExchangeClient struct {
	getSpotRatesFunc func(ctx context.Context) (*exchange.SpotData, error)
}

func (m *mockExchangeClient) GetSpotRates(ctx context.Context) (*exchange.SpotData, error) {
	if m.getSpotRatesFunc != nil {
		return m.getSpotRatesFunc(ctx)
	}
	return nil, errors.New("not implemented")
}

type mockRepository struct {
	saveFunc func(ctx context.Context, rate *models.Rate) (int64, error)
}

func (m *mockRepository) Save(ctx context.Context, rate *models.Rate) (int64, error) {
	if m.saveFunc != nil {
		return m.saveFunc(ctx, rate)
	}
	return 0, nil
}

type mockCalculator struct {
	topNFunc  func(ctx context.Context, data []float64, n int) float64
	avgNMFunc func(ctx context.Context, data []float64, n, m int) float64
}

func (mc *mockCalculator) CalculateTopN(ctx context.Context, data []float64, n int) float64 {
	if mc.topNFunc != nil {
		return mc.topNFunc(ctx, data, n)
	}
	return 0
}

func (mc *mockCalculator) CalculateAvgNM(ctx context.Context, data []float64, n, m int) float64 {
	if mc.avgNMFunc != nil {
		return mc.avgNMFunc(ctx, data, n, m)
	}
	return 0
}

func TestRatesService_GetRates_Success(t *testing.T) {

	exchangeClient := &mockExchangeClient{
		getSpotRatesFunc: func(ctx context.Context) (*exchange.SpotData, error) {
			return &exchange.SpotData{
				Bids: []float64{100.0, 99.0, 98.0},
				Asks: []float64{101.0, 102.0, 103.0},
			}, nil
		},
	}
	repo := &mockRepository{
		saveFunc: func(ctx context.Context, rate *models.Rate) (int64, error) {
			assert.InDelta(t, 101.0, rate.Ask, 1e-9, "Ask value should match calculator output")
			assert.InDelta(t, 99.0, rate.Bid, 1e-9, "Bid value should match calculator output")
			assert.False(t, rate.Timestamp.IsZero(), "Timestamp should be set")
			return 1, nil
		},
	}
	calc := &mockCalculator{
		topNFunc: func(ctx context.Context, data []float64, n int) float64 {
			return data[n]
		},
		avgNMFunc: func(ctx context.Context, data []float64, n, m int) float64 {
			return 99.0
		},
	}

	testLogger := zap.NewNop()

	service := NewRatesService(
		exchangeClient,
		repo,
		calc,
		CalcConfig{
			BidN: 0,
			BidM: 2,
			AskN: 0,
		},
		testLogger,
	)

	rateDTO, err := service.GetRates(context.Background())

	require.NoError(t, err)
	require.NotNil(t, rateDTO)
	assert.InDelta(t, 101.0, rateDTO.Ask, 1e-9)
	assert.InDelta(t, 99.0, rateDTO.Bid, 1e-9)
	assert.False(t, rateDTO.Timestamp.IsZero(), "Response timestamp must be set")
}

func TestRatesService_GetRates_ExchangeError(t *testing.T) {
	exchangeClient := &mockExchangeClient{
		getSpotRatesFunc: func(ctx context.Context) (*exchange.SpotData, error) {
			return nil, errors.New("exchange timeout")
		},
	}
	repo := &mockRepository{
		saveFunc: func(ctx context.Context, rate *models.Rate) (int64, error) {
			// This should never be called if the exchange fails
			t.Fatal("Repository.Save must not be called when exchange fetch fails")
			return 0, nil
		},
	}
	calc := &mockCalculator{}
	testLogger := zap.NewNop()

	service := NewRatesService(exchangeClient, repo, calc, CalcConfig{}, testLogger)

	rateDTO, err := service.GetRates(context.Background())

	require.Error(t, err, "Expected an error when exchange fails")
	assert.Nil(t, rateDTO, "DTO should be nil on error")
	assert.Contains(t, err.Error(), "failed to fetch from exchange")
	assert.Contains(t, err.Error(), "exchange timeout")
}

func TestRatesService_GetRates_SaveError(t *testing.T) {

	exchangeClient := &mockExchangeClient{
		getSpotRatesFunc: func(ctx context.Context) (*exchange.SpotData, error) {
			return &exchange.SpotData{
				Bids: []float64{100.0},
				Asks: []float64{101.0},
			}, nil
		},
	}
	repo := &mockRepository{
		saveFunc: func(ctx context.Context, rate *models.Rate) (int64, error) {
			return 0, errors.New("database connection lost")
		},
	}
	calc := &mockCalculator{
		topNFunc: func(ctx context.Context, data []float64, n int) float64 {
			return data[n]
		},
		avgNMFunc: func(ctx context.Context, data []float64, n, m int) float64 {
			return data[n]
		},
	}
	testLogger := zap.NewNop()

	service := NewRatesService(exchangeClient, repo, calc, CalcConfig{}, testLogger)

	rateDTO, err := service.GetRates(context.Background())

	require.Error(t, err, "Expected an error when DB save fails")
	assert.Nil(t, rateDTO, "DTO should be nil on error")
	assert.Contains(t, err.Error(), "failed to save rate")
	assert.Contains(t, err.Error(), "database connection lost")
}

func TestRatesService_GetRates_ContextCanceled(t *testing.T) {
	exchangeClient := &mockExchangeClient{
		getSpotRatesFunc: func(ctx context.Context) (*exchange.SpotData, error) {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			default:
				return nil, errors.New("unexpected error")
			}
		},
	}
	repo := &mockRepository{}
	calc := &mockCalculator{}
	testLogger := zap.NewNop()

	service := NewRatesService(exchangeClient, repo, calc, CalcConfig{}, testLogger)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	rateDTO, err := service.GetRates(ctx)

	require.Error(t, err, "Expected error on canceled context")
	assert.Nil(t, rateDTO)
	assert.Contains(t, err.Error(), "context canceled")
}

func TestRatesService_GetRates_WithRealLogger(t *testing.T) {

	exchangeClient := &mockExchangeClient{
		getSpotRatesFunc: func(ctx context.Context) (*exchange.SpotData, error) {
			return &exchange.SpotData{
				Bids: []float64{100.0, 99.0},
				Asks: []float64{101.0, 102.0},
			}, nil
		},
	}
	repo := &mockRepository{
		saveFunc: func(ctx context.Context, rate *models.Rate) (int64, error) {
			return 1, nil
		},
	}
	calc := &mockCalculator{
		topNFunc: func(ctx context.Context, data []float64, n int) float64 {
			return data[n]
		},
		avgNMFunc: func(ctx context.Context, data []float64, n, m int) float64 {
			return 99.5
		},
	}

	testLogger, err := zap.NewDevelopment()
	require.NoError(t, err, "Failed to create development logger")
	defer func() {
		_ = testLogger.Sync()
	}()

	service := NewRatesService(
		exchangeClient,
		repo,
		calc,
		CalcConfig{BidN: 0, BidM: 1, AskN: 0},
		testLogger,
	)

	require.NotPanics(t, func() {
		rateDTO, err := service.GetRates(context.Background())
		require.NoError(t, err)
		require.NotNil(t, rateDTO)
	}, "Service.GetRates must not panic with a real logger")
}

func TestRatesService_GetRates_LoggerReceivesErrorFields(t *testing.T) {
	observedLogger, observedLogs := newObservedLogger(zap.ErrorLevel)

	exchangeClient := &mockExchangeClient{
		getSpotRatesFunc: func(ctx context.Context) (*exchange.SpotData, error) {
			return nil, errors.New("simulated exchange failure")
		},
	}
	repo := &mockRepository{}
	calc := &mockCalculator{}

	service := NewRatesService(exchangeClient, repo, calc, CalcConfig{}, observedLogger)

	_, _ = service.GetRates(context.Background())

	logs := observedLogs.All()
	require.NotEmpty(t, logs, "Expected at least one log entry on error")
	foundErrorLog := false
	for _, entry := range logs {
		if entry.Level == zap.ErrorLevel {
			foundErrorLog = true
			assert.Contains(t, entry.Message, "Failed to fetch rates from exchange",
				"Error log should describe the failure")

			errorField := entry.ContextMap()["error"]
			assert.NotNil(t, errorField, "Error field should be present in log entry")
		}
	}
	assert.True(t, foundErrorLog, "Expected an ERROR level log entry")
}

func newObservedLogger(level zapcore.LevelEnabler) (*zap.Logger, *observer.ObservedLogs) {
	core, logs := observer.New(level)
	return zap.New(core), logs
}
