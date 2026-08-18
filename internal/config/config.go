// Package config provides application configuration loading from environment variables and flags.
package config

import (
	"flag"
	"fmt"
	"time"

	"github.com/caarlos0/env/v6"
)

// Config holds application configuration loaded from flags and environment variables.
type Config struct {
	GRPCPort string `env:"GRPC_PORT" default:":50051"`
	HTTPPort string `env:"HTTP_PORT" default:":8080"` // Used for Healthcheck and Prometheus metrics

	DBHost     string `env:"DB_HOST" default:"localhost"`
	DBPort     string `env:"DB_PORT" default:"5432"`
	DBUser     string `env:"DB_USER" default:"postgres"`
	DBPassword string `env:"DB_PASSWORD" default:"postgres"`
	DBName     string `env:"DB_NAME" default:"usdt_rates"`
	DBSSLMode  string `env:"DB_SSLMODE" default:"disable"`

	// Exchange settings (Binance API)
	ExchangeURL     string        `env:"EXCHANGE_URL" default:"https://api.binance.com"`
	ExchangeTimeout time.Duration `env:"EXCHANGE_TIMEOUT" default:"5s"`
	ExchangeSymbol  string        `env:"EXCHANGE_SYMBOL" default:"BTCUSDT"`
	ExchangeLimit   int           `env:"EXCHANGE_LIMIT" default:"20"`

	// Calculator parameters for topN and avgNM
	// topN - value from specific N position
	// avgNM - average value from [N; M]
	CalcBidN int `env:"CALC_BID_N" default:"0"`
	CalcBidM int `env:"CALC_BID_M" default:"5"`
	CalcAskN int `env:"CALC_ASK_N" default:"0"`

	// Application settings
	MigrationPath string `env:"MIGRATION_PATH" default:"./migrations"`
	LogLevel      string `env:"LOG_LEVEL" default:"info"`

	// Telemetry settings (OpenTelemetry)
	OtelEndpoint string `env:"OTEL_ENDPOINT" default:"localhost:4317"`
}

// GetDSN returns PostgreSQL DSN string constructed from configuration fields.
func (c *Config) GetDSN() string {
	return fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=%s",
		c.DBUser, c.DBPassword, c.DBHost, c.DBPort, c.DBName, c.DBSSLMode)
}

// Load loads configuration from flags and environment variables.
func Load() (*Config, error) {
	cfg := &Config{}

	flag.StringVar(&cfg.GRPCPort, "grpc-port", ":50051", "gRPC server address and port")
	flag.StringVar(&cfg.HTTPPort, "http-port", ":8080", "HTTP server address and port (for healthcheck)")
	flag.StringVar(&cfg.DBHost, "db-host", "localhost", "PostgreSQL host")
	flag.StringVar(&cfg.DBPort, "db-port", "5432", "PostgreSQL port")
	flag.StringVar(&cfg.DBUser, "db-user", "postgres", "PostgreSQL user")
	flag.StringVar(&cfg.DBPassword, "db-password", "postgres", "PostgreSQL password")
	flag.StringVar(&cfg.DBName, "db-name", "usdt_rates", "PostgreSQL database name")
	flag.StringVar(&cfg.MigrationPath, "migration-path", "./migrations", "Path to database migrations folder")
	flag.StringVar(&cfg.LogLevel, "log-level", "info", "Logging level (debug, info, warn, error)")

	flag.StringVar(&cfg.ExchangeSymbol, "exchange-symbol", "BTCUSDT", "Trading pair symbol")
	flag.IntVar(&cfg.ExchangeLimit, "exchange-limit", 20, "Number of depth levels")
	flag.StringVar(&cfg.ExchangeURL, "exchange-url", "https://api.binance.com", "Exchange API base URL")
	flag.DurationVar(&cfg.ExchangeTimeout, "exchange-timeout", 5*time.Second, "Exchange request timeout")

	flag.Parse()

	if err := env.Parse(cfg); err != nil {
		return nil, fmt.Errorf("failed to parse environment variables: %w", err)
	}

	if err := validate(cfg); err != nil {
		return nil, fmt.Errorf("configuration validation failed: %w", err)
	}

	return cfg, nil
}

func validate(cfg *Config) error {
	if cfg.GRPCPort == "" {
		return fmt.Errorf("GRPC_PORT cannot be empty")
	}
	if cfg.HTTPPort == "" {
		return fmt.Errorf("HTTP_PORT cannot be empty")
	}
	if cfg.ExchangeURL == "" {
		return fmt.Errorf("EXCHANGE_URL is required")
	}
	if cfg.ExchangeTimeout <= 0 {
		return fmt.Errorf("EXCHANGE_TIMEOUT must be greater than 0")
	}

	// Validate calculator parameters
	if cfg.CalcBidN < 0 || cfg.CalcBidM < 0 || cfg.CalcAskN < 0 {
		return fmt.Errorf("calculator N and M values must be >= 0")
	}

	// For avgNM method, N must be strictly less than M
	if cfg.CalcBidN >= cfg.CalcBidM && cfg.CalcBidM > 0 {
		return fmt.Errorf("for avgNM method, N must be less than M (BidN: %d, BidM: %d)", cfg.CalcBidN, cfg.CalcBidM)
	}

	return nil
}
