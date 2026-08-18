package exchange

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func newTestClient(baseURL string, timeout time.Duration) *GrinexClient {
	return NewGrinexClient(
		baseURL,
		timeout,
		ExchangeSymbol,
		20,
		zap.NewNop(),
	)
}

func TestGrinexClient_GetSpotRates_Success(t *testing.T) {
	mockResponse := `{
		"lastUpdateId": 98478396371,
		"bids": [["63476.08000000", "7.94353000"], ["63476.07000000", "0.01"]],
		"asks": [["63476.09000000", "1.11490000"], ["63476.10000000", "0.02"]]
	}`

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Verify request parameters
		assert.Equal(t, "/api/v3/depth", r.URL.Path)
		assert.Equal(t, ExchangeSymbol, r.URL.Query().Get("symbol"))
		assert.Equal(t, "20", r.URL.Query().Get("limit"))

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(mockResponse))
	}))
	defer server.Close()

	client := newTestClient(server.URL, 5*time.Second)

	spotData, err := client.GetSpotRates(context.Background())

	require.NoError(t, err)
	require.NotNil(t, spotData)

	assert.Len(t, spotData.Bids, 2)
	assert.Len(t, spotData.Asks, 2)

	assert.InDelta(t, 63476.08, spotData.Bids[0], 1e-9)
	assert.InDelta(t, 63476.07, spotData.Bids[1], 1e-9)

	assert.InDelta(t, 63476.09, spotData.Asks[0], 1e-9)
	assert.InDelta(t, 63476.10, spotData.Asks[1], 1e-9)
}

func TestGrinexClient_GetSpotRates_HTTPError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError) // 500
	}))
	defer server.Close()

	client := newTestClient(server.URL, 5*time.Second)

	spotData, err := client.GetSpotRates(context.Background())

	require.Error(t, err)
	assert.Nil(t, spotData)
	assert.Contains(t, err.Error(), "exchange returned status 500")
}

func TestGrinexClient_GetSpotRates_EmptyBidsAsks(t *testing.T) {
	mockResponse := `{"lastUpdateId": 1, "bids": [], "asks": []}`

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(mockResponse))
	}))
	defer server.Close()

	client := newTestClient(server.URL, 5*time.Second)

	spotData, err := client.GetSpotRates(context.Background())

	require.Error(t, err)
	assert.Nil(t, spotData)
	assert.Contains(t, err.Error(), "empty bids/asks")
}

func TestGrinexClient_GetSpotRates_InvalidPriceFormat(t *testing.T) {

	mockResponse := `{
		"lastUpdateId": 1,
		"bids": [["not_a_number", "1.0"]],
		"asks": [["63476.09", "1.0"]]
	}`

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(mockResponse))
	}))
	defer server.Close()

	client := newTestClient(server.URL, 5*time.Second)

	spotData, err := client.GetSpotRates(context.Background())

	require.Error(t, err)
	assert.Nil(t, spotData)
	assert.Contains(t, err.Error(), "failed to parse bid price")
}

func TestGrinexClient_GetSpotRates_MissingPriceField(t *testing.T) {
	// Empty inner array [] instead of ["price", "qty"]
	// NOTE: Must include lastUpdateId to ensure proper JSON parsing by resty
	mockResponse := `{
		"lastUpdateId": 1,
		"bids": [[]],
		"asks": [["63476.09", "1.0"]]
	}`

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(mockResponse))
	}))
	defer server.Close()

	client := newTestClient(server.URL, 5*time.Second)

	spotData, err := client.GetSpotRates(context.Background())

	require.Error(t, err)
	assert.Nil(t, spotData)
	assert.Contains(t, err.Error(), "missing price")
}

func TestGrinexClient_GetSpotRates_Timeout(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(2 * time.Second)

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	// Set very short timeout (100ms)
	client := newTestClient(server.URL, 100*time.Millisecond)

	start := time.Now()
	spotData, err := client.GetSpotRates(context.Background())
	duration := time.Since(start)

	require.Error(t, err)
	assert.Nil(t, spotData)

	// Ensure it failed quickly due to timeout, not waiting the full 2 seconds
	assert.Less(t, duration, 1*time.Second)
}

func TestGrinexClient_GetSpotRates_ContextCanceled(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(2 * time.Second)

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client := newTestClient(server.URL, 5*time.Second)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	spotData, err := client.GetSpotRates(ctx)

	require.Error(t, err)
	assert.Nil(t, spotData)
}
