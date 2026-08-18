// Package exchange provides a client for fetching spot rates from external APIs.
package exchange

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/go-resty/resty/v2"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.uber.org/zap"

	"usdt-rate/internal/metrics"
)

// SpotData represents parsed spot rates from the exchange.
type SpotData struct {
	Bids []float64 // Prices from bids (sorted descending by Binance)
	Asks []float64 // Prices from asks (sorted ascending by Binance)
}

// binanceDepthResponse represents the raw JSON response from Binance /api/v3/depth endpoint.
type binanceDepthResponse struct {
	LastUpdateID int64      `json:"lastUpdateId"`
	Bids         [][]string `json:"bids"` // [["price", "qty"], ...]
	Asks         [][]string `json:"asks"` // [["price", "qty"], ...]
}

// Client defines the interface for exchange operations.
type Client interface {
	GetSpotRates(ctx context.Context) (*SpotData, error)
}

// GrinexClient handles communication with the Grinex exchange API.
type GrinexClient struct {
	httpClient *resty.Client
	baseURL    string
	symbol     string
	limit      int
	logger     *zap.Logger
}

// NewGrinexClient creates a new GrinexClient instance.
func NewGrinexClient(baseURL string, timeout time.Duration, symbol string, limit int, logger *zap.Logger) *GrinexClient {
	if symbol == "" {
		symbol = "BTCUSDT"
	}
	if limit <= 0 {
		limit = 20
	}

	// Wrap the default HTTP transport with otelhttp so every outgoing
	// request to the exchange API is automatically traced via OpenTelemetry.
	httpClient := &http.Client{
		Transport: otelhttp.NewTransport(http.DefaultTransport),
		Timeout:   timeout,
	}

	// Initialize resty client with the instrumented http.Client.
	// We also attach middlewares to collect Prometheus metrics and log requests.
	restyClient := resty.NewWithClient(httpClient).
		SetHeader("Accept", "application/json").
		OnBeforeRequest(func(_ *resty.Client, req *resty.Request) error {
			logger.Debug("Sending request to exchange",
				zap.String("url", req.URL),
				zap.String("method", req.Method),
			)
			return nil
		}).
		OnAfterResponse(func(_ *resty.Client, resp *resty.Response) error {
			// resty automatically tracks request duration
			duration := resp.Time().Seconds()
			status := "success"

			if resp.IsError() {
				status = "error"
				logger.Error("Exchange API returned error status",
					zap.Int("status_code", resp.StatusCode()),
					zap.String("body", resp.String()),
					zap.Duration("duration", resp.Time()),
				)
			} else {
				logger.Debug("Exchange API request successful",
					zap.Int("status_code", resp.StatusCode()),
					zap.Duration("duration", resp.Time()),
				)
			}

			// Record metric in Prometheus registry
			metrics.ExchangeRequestDuration.WithLabelValues(status).Observe(duration)
			return nil
		})

	return &GrinexClient{
		httpClient: restyClient,
		baseURL:    baseURL,
		symbol:     symbol,
		limit:      limit,
		logger:     logger,
	}
}

// GetSpotRates fetches spot rates from Binance /api/v3/depth endpoint.
func (c *GrinexClient) GetSpotRates(ctx context.Context) (*SpotData, error) {
	var raw binanceDepthResponse

	c.logger.Debug("Fetching spot rates from exchange",
		zap.String("symbol", c.symbol),
		zap.Int("limit", c.limit),
	)

	resp, err := c.httpClient.R().
		SetContext(ctx).
		SetQueryParams(map[string]string{
			"symbol": c.symbol,
			"limit":  strconv.Itoa(c.limit),
		}).
		SetResult(&raw).
		Get(c.baseURL + "/api/v3/depth")

	if err != nil {
		c.logger.Error("Failed to execute HTTP request to exchange", zap.Error(err))
		return nil, fmt.Errorf("failed to fetch from exchange: %w", err)
	}

	if resp.StatusCode() != http.StatusOK {
		c.logger.Error("Exchange returned non-200 status code",
			zap.Int("status_code", resp.StatusCode()),
			zap.String("response_body", resp.String()),
		)
		return nil, fmt.Errorf("exchange returned status %d: %s",
			resp.StatusCode(), resp.String())
	}

	if len(raw.Bids) == 0 || len(raw.Asks) == 0 {
		c.logger.Warn("Exchange returned empty bids or asks",
			zap.Int("bids_count", len(raw.Bids)),
			zap.Int("asks_count", len(raw.Asks)),
		)
		return nil, fmt.Errorf("exchange returned empty bids/asks")
	}

	// Parse string prices into float64.
	bids := make([]float64, 0, len(raw.Bids))
	for i, level := range raw.Bids {
		if len(level) < 1 {
			c.logger.Error("Invalid bid level: missing price", zap.Int("level_index", i))
			return nil, fmt.Errorf("invalid bid level %d: missing price", i)
		}
		price, err := strconv.ParseFloat(level[0], 64)
		if err != nil {
			c.logger.Error("Failed to parse bid price",
				zap.Int("level_index", i),
				zap.String("raw_price", level[0]),
				zap.Error(err),
			)
			return nil, fmt.Errorf("failed to parse bid price %q: %w", level[0], err)
		}
		bids = append(bids, price)
	}

	asks := make([]float64, 0, len(raw.Asks))
	for i, level := range raw.Asks {
		if len(level) < 1 {
			c.logger.Error("Invalid ask level: missing price", zap.Int("level_index", i))
			return nil, fmt.Errorf("invalid ask level %d: missing price", i)
		}
		price, err := strconv.ParseFloat(level[0], 64)
		if err != nil {
			c.logger.Error("Failed to parse ask price",
				zap.Int("level_index", i),
				zap.String("raw_price", level[0]),
				zap.Error(err),
			)
			return nil, fmt.Errorf("failed to parse ask price %q: %w", level[0], err)
		}
		asks = append(asks, price)
	}

	c.logger.Info("Successfully fetched and parsed spot rates",
		zap.Int("bids_count", len(bids)),
		zap.Int("asks_count", len(asks)),
		zap.Float64("best_bid", bids[0]),
		zap.Float64("best_ask", asks[0]),
	)

	return &SpotData{
		Bids: bids,
		Asks: asks,
	}, nil
}
