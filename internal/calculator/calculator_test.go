package calculator

import (
	"context"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/codes"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.uber.org/zap"
)

var testSpanRecorder *tracetest.SpanRecorder

func TestMain(m *testing.M) {
	testSpanRecorder = tracetest.NewSpanRecorder()

	tp := sdktrace.NewTracerProvider(
		sdktrace.WithSpanProcessor(testSpanRecorder),
		sdktrace.WithSampler(sdktrace.AlwaysSample()),
	)
	otel.SetTracerProvider(tp)

	code := m.Run()

	_ = tp.Shutdown(context.Background())
	os.Exit(code)
}

func newTestCalculator() *DefaultCalculator {
	return NewDefaultCalculator(zap.NewNop())
}

func TestDefaultCalculator_CalculateTopN(t *testing.T) {
	calc := newTestCalculator()
	ctx := context.Background()

	tests := []struct {
		name     string
		data     []float64
		n        int
		expected float64
	}{
		{
			name:     "empty slice returns 0",
			data:     []float64{},
			n:        0,
			expected: 0,
		},
		{
			name:     "nil slice returns 0",
			data:     nil,
			n:        0,
			expected: 0,
		},
		{
			name:     "valid index 0 (first element)",
			data:     []float64{1.05, 1.04, 1.03, 1.02, 1.01},
			n:        0,
			expected: 1.05,
		},
		{
			name:     "valid index 2 (middle element)",
			data:     []float64{1.05, 1.04, 1.03, 1.02, 1.01},
			n:        2,
			expected: 1.03,
		},
		{
			name:     "valid last index",
			data:     []float64{1.05, 1.04, 1.03, 1.02, 1.01},
			n:        4,
			expected: 1.01,
		},
		{
			name:     "index out of bounds (too large)",
			data:     []float64{1.05, 1.04, 1.03},
			n:        10,
			expected: 0,
		},
		{
			name:     "index out of bounds (negative)",
			data:     []float64{1.05, 1.04, 1.03},
			n:        -1,
			expected: 0,
		},
		{
			name:     "single element slice, valid index",
			data:     []float64{42.5},
			n:        0,
			expected: 42.5,
		},
		{
			name:     "single element slice, index out of bounds",
			data:     []float64{42.5},
			n:        1,
			expected: 0,
		},
		{
			name:     "slice with zero values",
			data:     []float64{0.0, 0.0, 0.0},
			n:        1,
			expected: 0.0,
		},
		{
			name:     "slice with negative values",
			data:     []float64{-1.5, -2.5, -3.5},
			n:        2,
			expected: -3.5,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := calc.CalculateTopN(ctx, tt.data, tt.n)

			assert.InDelta(
				t,
				tt.expected,
				result,
				1e-9,
				"CalculateTopN returned unexpected value",
			)
		})
	}
}

func TestDefaultCalculator_CalculateAvgNM(t *testing.T) {
	calc := newTestCalculator()
	ctx := context.Background()

	tests := []struct {
		name     string
		data     []float64
		n        int
		m        int
		expected float64
	}{
		{
			name:     "empty slice returns 0",
			data:     []float64{},
			n:        0,
			m:        5,
			expected: 0,
		},
		{
			name:     "nil slice returns 0",
			data:     nil,
			n:        0,
			m:        5,
			expected: 0,
		},
		{
			name:     "full range [0;4] of 5 elements",
			data:     []float64{1.0, 2.0, 3.0, 4.0, 5.0},
			n:        0,
			m:        4,
			expected: 3.0, // (1+2+3+4+5)/5 = 3.0
		},
		{
			name:     "partial range [1;3]",
			data:     []float64{1.0, 2.0, 3.0, 4.0, 5.0},
			n:        1,
			m:        3,
			expected: 3.0, // (2+3+4)/3 = 3.0
		},
		{
			name:     "N equals M (single element range)",
			data:     []float64{1.0, 2.0, 3.0, 4.0, 5.0},
			n:        2,
			m:        2,
			expected: 3.0, // 3/1 = 3.0
		},
		{
			name:     "N > M (auto-swap: [3;1] becomes [1;3])",
			data:     []float64{1.0, 2.0, 3.0, 4.0, 5.0},
			n:        3,
			m:        1,
			expected: 3.0, // (2+3+4)/3 = 3.0
		},
		{
			name:     "N negative returns 0",
			data:     []float64{1.0, 2.0, 3.0},
			n:        -1,
			m:        2,
			expected: 0,
		},
		{
			name:     "M negative returns 0",
			data:     []float64{1.0, 2.0, 3.0},
			n:        0,
			m:        -1,
			expected: 0,
		},
		{
			name:     "N out of bounds returns 0",
			data:     []float64{1.0, 2.0, 3.0},
			n:        10,
			m:        2,
			expected: 0,
		},
		{
			name:     "M out of bounds returns 0",
			data:     []float64{1.0, 2.0, 3.0},
			n:        0,
			m:        10,
			expected: 0,
		},
		{
			name:     "range [0;0] first element only",
			data:     []float64{10.0, 20.0, 30.0},
			n:        0,
			m:        0,
			expected: 10.0,
		},
		{
			name:     "fractional average",
			data:     []float64{1.0, 2.0},
			n:        0,
			m:        1,
			expected: 1.5, // (1+2)/2 = 1.5
		},
		{
			name:     "slice with negative values",
			data:     []float64{-2.0, -4.0, -6.0},
			n:        0,
			m:        2,
			expected: -4.0, // (-2-4-6)/3 = -4.0
		},
		{
			name:     "slice with zero values",
			data:     []float64{0.0, 0.0, 0.0, 0.0},
			n:        0,
			m:        3,
			expected: 0.0,
		},
		{
			name:     "large values",
			data:     []float64{1000000.5, 2000000.5, 3000000.5},
			n:        0,
			m:        2,
			expected: 2000000.5,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := calc.CalculateAvgNM(ctx, tt.data, tt.n, tt.m)

			assert.InDelta(
				t,
				tt.expected,
				result,
				1e-9,
				"CalculateAvgNM returned unexpected value",
			)
		})
	}
}

func TestNewDefaultCalculator(t *testing.T) {
	calc := NewDefaultCalculator(zap.NewNop())

	require.NotNil(
		t,
		calc,
		"NewDefaultCalculator must return non-nil instance",
	)

	var _ Calculator = calc
}

func TestCalculateTopN_PanicProtection(t *testing.T) {
	calc := newTestCalculator()
	ctx := context.Background()

	assert.NotPanics(t, func() {
		calc.CalculateTopN(ctx, nil, 0)
	}, "must not panic on nil slice")

	assert.NotPanics(t, func() {
		calc.CalculateTopN(ctx, []float64{}, 1000000)
	}, "must not panic on huge N with empty slice")
}

func TestCalculateAvgNM_PanicProtection(t *testing.T) {
	calc := newTestCalculator()
	ctx := context.Background()

	assert.NotPanics(t, func() {
		calc.CalculateAvgNM(ctx, nil, 0, 10)
	}, "must not panic on nil slice")

	assert.NotPanics(t, func() {
		calc.CalculateAvgNM(ctx, []float64{}, 1000, 2000)
	}, "must not panic on huge indices with empty slice")

	assert.NotPanics(t, func() {
		calc.CalculateAvgNM(ctx, []float64{1, 2, 3}, -100, -50)
	}, "must not panic on negative indices")
}

// TestTracing_CalculateTopN_OutOfBounds
func TestTracing_CalculateTopN_OutOfBounds(t *testing.T) {
	testSpanRecorder.Reset()

	calc := newTestCalculator()

	calc.CalculateTopN(
		context.Background(),
		[]float64{1.0, 2.0},
		10,
	)

	spans := testSpanRecorder.Ended()
	require.Len(t, spans, 1, "should create exactly one span")

	span := spans[0]

	assert.Equal(t, "calculator.CalculateTopN", span.Name())
	assert.Equal(t, codes.Error, span.Status().Code, "span status should be Error")
	assert.Contains(t, span.Status().Description, "invalid index")
}

func TestTracing_CalculateTopN_EmptyData(t *testing.T) {
	testSpanRecorder.Reset()

	calc := newTestCalculator()

	calc.CalculateTopN(
		context.Background(),
		[]float64{},
		0,
	)

	spans := testSpanRecorder.Ended()
	require.Len(t, spans, 1, "should create exactly one span")

	span := spans[0]

	require.Len(t, span.Events(), 1, "should have exactly one event")
	assert.Equal(t, "calculator.empty_data", span.Events()[0].Name)
}

func TestTracing_CalculateTopN_Success(t *testing.T) {
	testSpanRecorder.Reset()

	calc := newTestCalculator()

	result := calc.CalculateTopN(
		context.Background(),
		[]float64{1.0, 2.0, 3.0},
		1,
	)

	assert.InDelta(t, 2.0, result, 1e-9)

	spans := testSpanRecorder.Ended()
	require.Len(t, spans, 1, "should create exactly one span")

	span := spans[0]

	assert.Equal(t, "calculator.CalculateTopN", span.Name())
	assert.Equal(
		t,
		codes.Unset,
		span.Status().Code,
		"successful span should have Unset status",
	)
}

func TestTracing_CalculateAvgNM_RangeSwapped(t *testing.T) {
	testSpanRecorder.Reset()

	calc := newTestCalculator()

	calc.CalculateAvgNM(
		context.Background(),
		[]float64{1.0, 2.0, 3.0, 4.0},
		3,
		1,
	)

	spans := testSpanRecorder.Ended()
	require.Len(t, spans, 1, "should create exactly one span")

	span := spans[0]

	foundSwapEvent := false
	for _, event := range span.Events() {
		if event.Name == "calculator.range_swapped" {
			foundSwapEvent = true
			break
		}
	}

	assert.True(
		t,
		foundSwapEvent,
		"should emit 'calculator.range_swapped' event when n > m",
	)

	assert.Equal(
		t,
		codes.Unset,
		span.Status().Code,
		"span status should not be Error for swapped range",
	)
}

func TestTracing_CalculateAvgNM_InvalidRange(t *testing.T) {
	testSpanRecorder.Reset()

	calc := newTestCalculator()

	calc.CalculateAvgNM(
		context.Background(),
		[]float64{1.0, 2.0},
		0,
		10,
	)

	spans := testSpanRecorder.Ended()
	require.Len(t, spans, 1, "should create exactly one span")

	span := spans[0]

	assert.Equal(t, "calculator.CalculateAvgNM", span.Name())
	assert.Equal(t, codes.Error, span.Status().Code, "span status should be Error")
	assert.Contains(t, span.Status().Description, "invalid range")
}

func TestTracing_CalculateAvgNM_EmptyData(t *testing.T) {
	testSpanRecorder.Reset()

	calc := newTestCalculator()

	calc.CalculateAvgNM(
		context.Background(),
		[]float64{},
		0,
		5,
	)

	spans := testSpanRecorder.Ended()
	require.Len(t, spans, 1, "should create exactly one span")

	span := spans[0]

	require.Len(t, span.Events(), 1, "should have exactly one event")
	assert.Equal(t, "calculator.empty_data", span.Events()[0].Name)
}

func TestTracing_CalculateAvgNM_Success(t *testing.T) {
	testSpanRecorder.Reset()

	calc := newTestCalculator()

	result := calc.CalculateAvgNM(
		context.Background(),
		[]float64{1.0, 2.0, 3.0, 4.0, 5.0},
		0,
		4,
	)

	assert.InDelta(t, 3.0, result, 1e-9)

	spans := testSpanRecorder.Ended()
	require.Len(t, spans, 1, "should create exactly one span")

	span := spans[0]

	assert.Equal(t, "calculator.CalculateAvgNM", span.Name())
	assert.Equal(
		t,
		codes.Unset,
		span.Status().Code,
		"successful span should have Unset status",
	)
}

func TestTracing_ContextPropagation(t *testing.T) {
	testSpanRecorder.Reset()

	tracer := otel.Tracer("test-parent")

	ctx, parentSpan := tracer.Start(
		context.Background(),
		"parent.operation",
	)
	defer parentSpan.End()

	calc := newTestCalculator()

	calc.CalculateTopN(
		ctx,
		[]float64{1.0, 2.0},
		0,
	)

	spans := testSpanRecorder.Ended()

	require.Len(t, spans, 1, "should create exactly one child span")

	childSpan := spans[0]

	require.True(
		t,
		parentSpan.SpanContext().IsValid(),
		"parent span context should be valid",
	)
	require.True(
		t,
		childSpan.SpanContext().IsValid(),
		"child span context should be valid",
	)

	assert.Equal(
		t,
		parentSpan.SpanContext().TraceID(),
		childSpan.SpanContext().TraceID(),
		"child span should have same trace ID as parent",
	)

	assert.Equal(
		t,
		parentSpan.SpanContext().SpanID(),
		childSpan.Parent().SpanID(),
		"child span should have parent's span ID as its parent",
	)
}
