// Package services implements core business logic for exchange rate processing.
package services

import (
	"context"
	"fmt"
	"time"

	"go.uber.org/zap"

	"usdt-rate/internal/calculator"
	"usdt-rate/internal/exchange"
	"usdt-rate/internal/models"
)

// RateRepository defines methods for accessing rate data.
type RateRepository interface {
	Save(ctx context.Context, rate *models.Rate) (int64, error)
}

// RatesService provides business logic for working with rate data.
type RatesService struct {
	exch       exchange.Client
	repo       RateRepository
	calculator calculator.Calculator
	config     CalcConfig
	logger     *zap.Logger
}

// CalcConfig defines configuration for rate calculations.
type CalcConfig struct {
	BidN int
	BidM int
	AskN int
}

// NewRatesService creates a new RatesService instance.
func NewRatesService(
	exch exchange.Client,
	repo RateRepository,
	calc calculator.Calculator,
	cfg CalcConfig,
	logger *zap.Logger,
) *RatesService {
	return &RatesService{
		exch:       exch,
		repo:       repo,
		calculator: calc,
		config:     cfg,
		logger:     logger,
	}
}

// GetRates retrieves the latest rate and performs calculations.
func (s *RatesService) GetRates(ctx context.Context) (*models.Rate, error) {
	s.logger.Debug("Fetching spot rates from exchange")

	spotData, err := s.exch.GetSpotRates(ctx)
	if err != nil {
		s.logger.Error("Failed to fetch rates from exchange", zap.Error(err))
		return nil, fmt.Errorf("failed to fetch from exchange: %w", err)
	}

	s.logger.Debug("Spot rates fetched successfully",
		zap.Int("bids_count", len(spotData.Bids)),
		zap.Int("asks_count", len(spotData.Asks)),
	)

	bid := s.calculator.CalculateAvgNM(
		ctx,
		spotData.Bids,
		s.config.BidN,
		s.config.BidM,
	)
	ask := s.calculator.CalculateTopN(
		ctx,
		spotData.Asks,
		s.config.AskN,
	)

	s.logger.Debug("Rates calculated",
		zap.Float64("calculated_bid", bid),
		zap.Float64("calculated_ask", ask),
		zap.Int("config.bid_n", s.config.BidN),
		zap.Int("config.bid_m", s.config.BidM),
		zap.Int("config.ask_n", s.config.AskN),
	)

	rate := &models.Rate{
		Ask:       ask,
		Bid:       bid,
		Timestamp: time.Now(),
	}

	if _, err := s.repo.Save(ctx, rate); err != nil {
		s.logger.Error("Failed to save rate to database",
			zap.Error(err),
			zap.Float64("ask", rate.Ask),
			zap.Float64("bid", rate.Bid),
		)
		return nil, fmt.Errorf("failed to save rate: %w", err)
	}

	s.logger.Info("Rates processed and saved successfully",
		zap.Float64("ask", rate.Ask),
		zap.Float64("bid", rate.Bid),
		zap.Time("timestamp", rate.Timestamp),
	)

	return rate, nil
}
