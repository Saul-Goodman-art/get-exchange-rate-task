package database

import (
	"context"
	"fmt"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/codes"
	"go.uber.org/zap"

	"usdt-rate/internal/models"
)

var tracer = otel.Tracer("usdt-rate-db")

// RatesRepository provides methods for storing and retrieving rate data.
type RatesRepository struct {
	db     *Postgres
	logger *zap.Logger
}

// NewRatesRepository creates a new RatesRepository instance.
func NewRatesRepository(db *Postgres, logger *zap.Logger) *RatesRepository {
	return &RatesRepository{db: db, logger: logger}
}

// Save stores a new rate entry in the database.
func (r *RatesRepository) Save(ctx context.Context, rate *models.Rate) (int64, error) {
	ctx, span := tracer.Start(ctx, "RatesRepository.Save")
	defer span.End()

	query := `
		INSERT INTO rates (ask, bid, timestamp)
		VALUES ($1, $2, $3)
		RETURNING id, created_at
	`

	var id int64
	var createdAt time.Time
	err := r.db.Pool().QueryRow(ctx, query,
		rate.Ask,
		rate.Bid,
		rate.Timestamp,
	).Scan(&id, &createdAt)

	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "failed to insert rate")
		r.logger.Error("Failed to save rate to database",
			zap.Error(err),
			zap.Float64("ask", rate.Ask),
			zap.Float64("bid", rate.Bid),
		)
		return 0, fmt.Errorf("failed to insert rate: %w", err)
	}

	rate.ID = id
	rate.CreatedAt = createdAt

	r.logger.Debug("Rate saved to database",
		zap.Int64("id", id),
		zap.Float64("ask", rate.Ask),
		zap.Float64("bid", rate.Bid),
	)

	return id, nil
}

// GetLatest retrieves the most recent rate entry.
func (r *RatesRepository) GetLatest(ctx context.Context) (*models.Rate, error) {
	ctx, span := tracer.Start(ctx, "RatesRepository.GetLatest")
	defer span.End()

	query := `
		SELECT id, ask, bid, timestamp, created_at
		FROM rates
		ORDER BY timestamp DESC
		LIMIT 1
	`

	rate := &models.Rate{}
	err := r.db.Pool().QueryRow(ctx, query).Scan(
		&rate.ID,
		&rate.Ask,
		&rate.Bid,
		&rate.Timestamp,
		&rate.CreatedAt,
	)

	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "failed to get latest rate")
		return nil, fmt.Errorf("failed to get latest rate: %w", err)
	}

	return rate, nil
}

// Ping checks database connectivity.
func (r *RatesRepository) Ping(ctx context.Context) error {
	_, span := tracer.Start(ctx, "RatesRepository.Ping")
	defer span.End()

	if err := r.db.Pool().Ping(ctx); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "database ping failed")
		return err
	}
	return nil
}
