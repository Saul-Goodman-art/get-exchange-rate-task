package database

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
	"go.uber.org/zap"

	"usdt-rate/internal/models"
)

func setupTestDB(t *testing.T) (*RatesRepository, func()) {
	t.Helper()

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	logger := zap.NewNop()

	pgContainer, err := postgres.Run(
		ctx,
		"postgres:16-alpine",
		postgres.WithDatabase("test_db"),
		postgres.WithUsername("test_user"),
		postgres.WithPassword("test_pass"),
		testcontainers.WithWaitStrategy(
			wait.ForListeningPort("5432/tcp").
				WithStartupTimeout(60*time.Second),
		),
	)
	require.NoError(t, err, "failed to start postgres container")

	dsn, err := pgContainer.ConnectionString(
		ctx,
		"sslmode=disable",
	)
	require.NoError(
		t,
		err,
		"failed to get postgres connection string",
	)

	t.Log("PostgreSQL test container started")

	db, err := NewPostgres(
		dsn,
		"../../migrations",
		logger,
	)
	require.NoError(
		t,
		err,
		"failed to connect to test database",
	)
	require.NotNil(t, db)

	repo := NewRatesRepository(db, logger)

	cleanup := func() {
		db.Close()

		terminateCtx, terminateCancel := context.WithTimeout(
			context.Background(),
			30*time.Second,
		)
		defer terminateCancel()

		if err := pgContainer.Terminate(terminateCtx); err != nil {
			t.Logf(
				"failed to terminate postgres container: %v",
				err,
			)
		}
	}

	return repo, cleanup
}

func TestRatesRepository_Save(t *testing.T) {
	repo, cleanup := setupTestDB(t)
	defer cleanup()

	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Millisecond)

	rate := &models.Rate{
		Ask:       1.10,
		Bid:       1.05,
		Timestamp: now,
	}

	id, err := repo.Save(ctx, rate)

	require.NoError(t, err)
	assert.Greater(
		t,
		id,
		int64(0),
		"ID should be auto-generated",
	)
	assert.Equal(
		t,
		id,
		rate.ID,
		"rate.ID should be populated after save",
	)
	assert.False(
		t,
		rate.CreatedAt.IsZero(),
		"CreatedAt should be populated by DB",
	)
}

func TestRatesRepository_GetLatest(t *testing.T) {
	repo, cleanup := setupTestDB(t)
	defer cleanup()

	ctx := context.Background()

	baseTime := time.Now().UTC().Truncate(time.Millisecond)

	rates := []*models.Rate{
		{
			Ask:       1.01,
			Bid:       1.00,
			Timestamp: baseTime.Add(-2 * time.Hour),
		},
		{
			Ask:       1.03,
			Bid:       1.02,
			Timestamp: baseTime.Add(-1 * time.Hour),
		},
		{
			Ask:       1.05,
			Bid:       1.04,
			Timestamp: baseTime,
		},
	}

	for _, rate := range rates {
		_, err := repo.Save(ctx, rate)
		require.NoError(t, err)
	}

	latest, err := repo.GetLatest(ctx)

	require.NoError(t, err)
	require.NotNil(t, latest)

	assert.InDelta(t, 1.05, latest.Ask, 1e-9)
	assert.InDelta(t, 1.04, latest.Bid, 1e-9)
	assert.WithinDuration(
		t,
		baseTime,
		latest.Timestamp,
		time.Second,
	)
}

func TestRatesRepository_GetLatest_EmptyTable(t *testing.T) {
	repo, cleanup := setupTestDB(t)
	defer cleanup()

	ctx := context.Background()

	latest, err := repo.GetLatest(ctx)

	assert.Error(
		t,
		err,
		"should return error when table is empty",
	)
	assert.Nil(t, latest)
}

func TestRatesRepository_Ping(t *testing.T) {
	repo, cleanup := setupTestDB(t)
	defer cleanup()

	ctx := context.Background()

	err := repo.Ping(ctx)
	assert.NoError(
		t,
		err,
		"Ping should succeed on healthy DB",
	)
}

func TestRatesRepository_SaveAndRetrieve_Integration(t *testing.T) {
	repo, cleanup := setupTestDB(t)
	defer cleanup()

	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Millisecond)

	original := &models.Rate{
		Ask:       1.123456789,
		Bid:       1.098765432,
		Timestamp: now,
	}

	id, err := repo.Save(ctx, original)
	require.NoError(t, err)

	retrieved, err := repo.GetLatest(ctx)
	require.NoError(t, err)
	require.NotNil(t, retrieved)

	assert.Equal(t, id, retrieved.ID)
	assert.InDelta(
		t,
		original.Ask,
		retrieved.Ask,
		1e-9,
	)
	assert.InDelta(
		t,
		original.Bid,
		retrieved.Bid,
		1e-9,
	)
	assert.WithinDuration(
		t,
		original.Timestamp,
		retrieved.Timestamp,
		time.Second,
	)
	assert.False(
		t,
		retrieved.CreatedAt.IsZero(),
	)
}
