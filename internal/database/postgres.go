// Package database provides PostgreSQL connection, migrations and repositories.
package database

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/golang-migrate/migrate/v4"
	// Import pgx driver for golang-migrate
	_ "github.com/golang-migrate/migrate/v4/database/pgx"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
)

// Postgres struct manages PostgreSQL connection pool and migrations.
type Postgres struct {
	pool   *pgxpool.Pool
	logger *zap.Logger
}

// NewPostgres initializes PostgreSQL connection and applies migrations.
func NewPostgres(dsn, migrationPath string, logger *zap.Logger) (*Postgres, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	config, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to parse database config: %w", err)
	}

	config.MaxConns = 10
	config.MinConns = 2
	config.MaxConnLifetime = time.Hour
	config.MaxConnIdleTime = 30 * time.Minute

	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, fmt.Errorf("failed to create connection pool: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	logger.Info("✅ Successfully connected to PostgreSQL")

	if err := runMigrations(dsn, migrationPath, logger); err != nil {
		pool.Close()
		return nil, fmt.Errorf("failed to run migrations: %w", err)
	}

	return &Postgres{pool: pool, logger: logger}, nil
}

func runMigrations(dsn, migrationPath string, logger *zap.Logger) error {
	logger.Info("🔄 Running migrations", zap.String("path", migrationPath))

	migrationDSN := strings.Replace(dsn, "postgres://", "pgx://", 1)
	m, err := migrate.New(
		fmt.Sprintf("file://%s", migrationPath),
		migrationDSN,
	)
	if err != nil {
		return fmt.Errorf("failed to create migrate instance: %w", err)
	}
	defer func() { _, _ = m.Close() }()

	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		return fmt.Errorf("failed to apply migrations: %w", err)
	}

	logger.Info("✅ Migrations applied successfully")
	return nil
}

// Close closes the PostgreSQL connection pool.
func (p *Postgres) Close() {
	p.logger.Info("⏳ Closing database connection pool...")
	p.pool.Close()
	p.logger.Info("✅ Database connection closed")
}

// Pool returns underlying pgxpool instance.
func (p *Postgres) Pool() *pgxpool.Pool {
	return p.pool
}
