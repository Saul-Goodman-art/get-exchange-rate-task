// Package calculator provides bid/ask calculation helpers.
package calculator

import (
	"context"
	"fmt"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
	"go.uber.org/zap"

	"usdt-rate/internal/metrics"
)

// Calculator defines interface for rate calculations.
type Calculator interface {
	CalculateTopN(ctx context.Context, data []float64, n int) float64
	CalculateAvgNM(ctx context.Context, data []float64, n, m int) float64
}

// DefaultCalculator provides default implementation of Calculator.
type DefaultCalculator struct {
	logger *zap.Logger
}

// NewDefaultCalculator creates a new DefaultCalculator instance.
func NewDefaultCalculator(logger *zap.Logger) *DefaultCalculator {
	return &DefaultCalculator{logger: logger}
}

var calculatorTracer = otel.Tracer("usdt-rate-calculator")

// CalculateTopN computes the average of the top N values.
func (c *DefaultCalculator) CalculateTopN(ctx context.Context, data []float64, n int) float64 {
	_, span := calculatorTracer.Start(
		ctx,
		"calculator.CalculateTopN",
		trace.WithSpanKind(trace.SpanKindInternal),
	)
	defer span.End()

	span.SetAttributes(
		attribute.String("calculator.method", "topN"),
		attribute.Int("calculator.data.length", len(data)),
		attribute.Int("calculator.n", n),
	)

	if len(data) == 0 {
		span.AddEvent("calculator.empty_data")
		span.SetAttributes(attribute.Float64("calculator.result", 0))
		metrics.CalculatorErrorsTotal.WithLabelValues("topN").Inc()
		c.logger.Warn("CalculateTopN: empty data")
		return 0
	}

	if n < 0 || n >= len(data) {
		err := fmt.Errorf("topN index out of bounds: n=%d, len=%d", n, len(data))
		span.RecordError(err)
		span.SetStatus(codes.Error, "invalid index")
		span.SetAttributes(attribute.Float64("calculator.result", 0))
		metrics.CalculatorErrorsTotal.WithLabelValues("topN").Inc()
		c.logger.Error("CalculateTopN: index out of bounds",
			zap.Int("n", n),
			zap.Int("len", len(data)),
		)
		return 0
	}

	result := data[n]
	span.SetAttributes(attribute.Float64("calculator.result", result))
	return result
}

// CalculateAvgNM computes the average of values between N and M.
func (c *DefaultCalculator) CalculateAvgNM(ctx context.Context, data []float64, n, m int) float64 {
	_, span := calculatorTracer.Start(
		ctx,
		"calculator.CalculateAvgNM",
		trace.WithSpanKind(trace.SpanKindInternal),
	)
	defer span.End()

	span.SetAttributes(
		attribute.String("calculator.method", "avgNM"),
		attribute.Int("calculator.data.length", len(data)),
		attribute.Int("calculator.n", n),
		attribute.Int("calculator.m", m),
	)

	if len(data) == 0 {
		span.AddEvent("calculator.empty_data")
		span.SetAttributes(attribute.Float64("calculator.result", 0))
		metrics.CalculatorErrorsTotal.WithLabelValues("avgNM").Inc()
		c.logger.Warn("CalculateAvgNM: empty data")
		return 0
	}

	if n < 0 || m < 0 || n >= len(data) || m >= len(data) {
		err := fmt.Errorf("avgNM index out of bounds: n=%d, m=%d, len=%d", n, m, len(data))
		span.RecordError(err)
		span.SetStatus(codes.Error, "invalid range")
		span.SetAttributes(attribute.Float64("calculator.result", 0))
		metrics.CalculatorErrorsTotal.WithLabelValues("avgNM").Inc()
		c.logger.Error("CalculateAvgNM: index out of bounds",
			zap.Int("n", n),
			zap.Int("m", m),
			zap.Int("len", len(data)),
		)
		return 0
	}

	if n > m {
		n, m = m, n
		span.AddEvent("calculator.range_swapped")
	}

	sum := 0.0
	count := 0
	for i := n; i <= m; i++ {
		sum += data[i]
		count++
	}

	if count == 0 {
		span.SetAttributes(attribute.Float64("calculator.result", 0))
		metrics.CalculatorErrorsTotal.WithLabelValues("avgNM").Inc()
		return 0
	}

	result := sum / float64(count)
	span.SetAttributes(
		attribute.Int("calculator.count", count),
		attribute.Float64("calculator.result", result),
	)

	return result
}
