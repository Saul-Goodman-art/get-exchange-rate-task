// Package metrics defines Prometheus metrics and safe registration logic for the application.
package metrics

import (
	"errors"

	"github.com/prometheus/client_golang/prometheus"
)

var (
	// ExchangeRequestDuration measures duration of exchange API requests.
	ExchangeRequestDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "usdt_rate_exchange_request_duration_seconds",
			Help:    "Duration of HTTP requests to the exchange API",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"status"},
	)

	// RatesFetchedTotal represents a single exchange rate entry.
	RatesFetchedTotal = prometheus.NewCounter(
		prometheus.CounterOpts{
			Name: "usdt_rate_fetched_total",
			Help: "Total number of rates successfully fetched from exchange",
		},
	)

	// RatesSavedTotal counts the total number of successfully saved rate records.
	RatesSavedTotal = prometheus.NewCounter(
		prometheus.CounterOpts{
			Name: "usdt_rate_saved_total",
			Help: "Total number of rates successfully saved to database",
		},
	)

	// CalculatorErrorsTotal counts the total number of calculation errors produced by the rate calculator.
	CalculatorErrorsTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "usdt_rate_calculator_errors_total",
			Help: "Total number of calculator errors",
		},
		[]string{"method"},
	)
)

func init() {
	collectors := []prometheus.Collector{
		ExchangeRequestDuration,
		RatesFetchedTotal,
		RatesSavedTotal,
		CalculatorErrorsTotal,
	}
	for _, c := range collectors {
		if err := prometheus.Register(c); err != nil {
			var alreadyRegistered prometheus.AlreadyRegisteredError
			if !errors.As(err, &alreadyRegistered) {
				// We intentionally ignore unexpected registration errors
				// to prevent panics during test runs or package re-initialization.
				continue
			}
		}
	}
}
