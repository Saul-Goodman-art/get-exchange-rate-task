// Package app wires application dependencies and manages the service lifecycle.
package app

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.24.0"
	"go.uber.org/zap"

	"usdt-rate/internal/calculator"
	"usdt-rate/internal/config"
	"usdt-rate/internal/database"
	"usdt-rate/internal/exchange"
	"usdt-rate/internal/services"
	grpcserver "usdt-rate/internal/transport/grpc"
)

type healthChecker interface {
	Ping(ctx context.Context) error
}

// Run initializes all application dependencies, starts the gRPC and HTTP servers
func Run(cfg *config.Config, logger *zap.Logger) {
	logger.Info("🚀 Initializing application...")

	//  OpenTelemetry tracer provider
	tp, err := initTracer(cfg, logger)
	if err != nil {
		logger.Warn("⚠️  Failed to initialize tracer (tracing disabled)", zap.Error(err))
	} else {
		defer func() {
			shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			if err := tp.Shutdown(shutdownCtx); err != nil {
				logger.Warn("⚠️  Tracer shutdown error", zap.Error(err))
			}
		}()
		logger.Info("✅ OpenTelemetry tracer initialized")
	}

	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(
		propagation.TraceContext{},
		propagation.Baggage{},
	))

	//  Database connection + migrations
	db, err := database.NewPostgres(cfg.GetDSN(), cfg.MigrationPath, logger)
	if err != nil {
		logger.Fatal("❌ Failed to initialize database", zap.Error(err))
	}
	defer db.Close()

	ratesRepo := database.NewRatesRepository(db, logger)

	exchangeClient := exchange.NewGrinexClient(
		cfg.ExchangeURL,
		cfg.ExchangeTimeout,
		cfg.ExchangeSymbol,
		cfg.ExchangeLimit,
		logger,
	)

	calc := calculator.NewDefaultCalculator(logger)

	// Business logic service
	calcCfg := services.CalcConfig{
		BidN: cfg.CalcBidN,
		BidM: cfg.CalcBidM,
		AskN: cfg.CalcAskN,
	}
	ratesService := services.NewRatesService(exchangeClient, ratesRepo, calc, calcCfg, logger)

	grpcSrv := grpcserver.NewServer(cfg.GRPCPort, ratesService, ratesRepo, logger)

	httpSrv := initHTTPServer(cfg, ratesRepo, logger)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Run servers in background goroutines
	errChan := make(chan error, 2)
	go func() {
		errChan <- grpcSrv.Start()
	}()
	go func() {
		logger.Info("📊 HTTP server (metrics/health) is listening", zap.String("port", cfg.HTTPPort))
		if err := httpSrv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errChan <- fmt.Errorf("HTTP server error: %w", err)
		}
	}()

	// Block until signal or server error
	select {
	case <-ctx.Done():
		logger.Info("⚠️  Received termination signal. Initiating graceful shutdown...")
	case err := <-errChan:
		if err != nil {
			logger.Error("❌ Server error", zap.Error(err))
		}
	}

	// Graceful shutdown phase
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	grpcSrv.GracefulStop()

	if err := httpSrv.Shutdown(shutdownCtx); err != nil {
		logger.Warn("⚠️  HTTP server shutdown error", zap.Error(err))
	} else {
		logger.Info("✅ HTTP server stopped")
	}

	logger.Info("👋 Application shutdown complete.")
}

// initHTTPServer creates an HTTP server exposing Prometheus metrics and health checks.
func initHTTPServer(cfg *config.Config, checker healthChecker, logger *zap.Logger) *http.Server {
	mux := http.NewServeMux()

	mux.Handle("/metrics", promhttp.Handler())

	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		if err := checker.Ping(r.Context()); err != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte("unhealthy: " + err.Error()))
			logger.Warn("Healthcheck failed", zap.Error(err))
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	return &http.Server{
		Addr:         cfg.HTTPPort,
		Handler:      mux,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  15 * time.Second,
	}
}

// initTracer creates and registers a global OpenTelemetry TracerProvider.
func initTracer(cfg *config.Config, logger *zap.Logger) (*sdktrace.TracerProvider, error) {
	exporter, err := otlptracegrpc.New(
		context.Background(),
		otlptracegrpc.WithEndpoint(cfg.OtelEndpoint),
		otlptracegrpc.WithInsecure(),
	)
	if err != nil {
		return nil, fmt.Errorf("create OTLP exporter: %w", err)
	}

	res, err := resource.New(
		context.Background(),
		resource.WithAttributes(
			semconv.ServiceName("usdt-rate"),
			semconv.ServiceVersion("1.0.0"),
		),
	)
	if err != nil {
		return nil, fmt.Errorf("create resource: %w", err)
	}

	tp := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exporter),
		sdktrace.WithResource(res),
	)
	otel.SetTracerProvider(tp)
	logger.Info("OpenTelemetry tracer configured", zap.String("endpoint", cfg.OtelEndpoint))
	return tp, nil
}
