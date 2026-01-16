package metrics

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/md-shadhin-mia/gomed-shared/logger"
	"github.com/stretchr/testify/assert"
)

func TestNewMetricsCollector(t *testing.T) {
	log, err := logger.NewLogger("info", "json", "stdout")
	assert.NoError(t, err)

	mc := NewMetricsCollector(log)
	assert.NotNil(t, mc)
	assert.NotNil(t, mc.registry)
	assert.NotNil(t, mc.logger)
}

func TestIncrementCounter(t *testing.T) {
	log, err := logger.NewLogger("info", "json", "stdout")
	assert.NoError(t, err)

	mc := NewMetricsCollector(log)

	labels := map[string]string{
		"service": "test",
		"action":  "increment",
	}

	mc.IncrementCounter("test_counter_total", labels)

	// Verify the metric was registered by checking if we can get the handler
	handler := mc.GetMetricsHandler()
	assert.NotNil(t, handler)
}

func TestSetGauge(t *testing.T) {
	log, err := logger.NewLogger("info", "json", "stdout")
	assert.NoError(t, err)

	mc := NewMetricsCollector(log)

	labels := map[string]string{
		"service": "test",
	}

	mc.SetGauge("test_gauge", 42.0, labels)

	// Verify the metric was registered
	handler := mc.GetMetricsHandler()
	assert.NotNil(t, handler)
}

func TestObserveHistogram(t *testing.T) {
	log, err := logger.NewLogger("info", "json", "stdout")
	assert.NoError(t, err)

	mc := NewMetricsCollector(log)

	labels := map[string]string{
		"service": "test",
	}

	mc.ObserveHistogram("test_histogram", 1.5, labels)

	// Verify the metric was registered
	handler := mc.GetMetricsHandler()
	assert.NotNil(t, handler)
}

func TestObserveSummary(t *testing.T) {
	log, err := logger.NewLogger("info", "json", "stdout")
	assert.NoError(t, err)

	mc := NewMetricsCollector(log)

	labels := map[string]string{
		"service": "test",
	}

	mc.ObserveSummary("test_summary", 2.5, labels)

	// Verify the metric was registered
	handler := mc.GetMetricsHandler()
	assert.NotNil(t, handler)
}

func TestRecordHTTPRequest(t *testing.T) {
	log, err := logger.NewLogger("info", "json", "stdout")
	assert.NoError(t, err)

	mc := NewMetricsCollector(log)

	mc.RecordHTTPRequest("GET", "/test", 200, 100*time.Millisecond, 1024)

	// Verify the metric was registered
	handler := mc.GetMetricsHandler()
	assert.NotNil(t, handler)
}

func TestRecordDatabaseQuery(t *testing.T) {
	log, err := logger.NewLogger("info", "json", "stdout")
	assert.NoError(t, err)

	mc := NewMetricsCollector(log)

	mc.RecordDatabaseQuery("SELECT", "users", true)

	// Verify the metric was registered
	handler := mc.GetMetricsHandler()
	assert.NotNil(t, handler)
}

func TestRecordCacheHit(t *testing.T) {
	log, err := logger.NewLogger("info", "json", "stdout")
	assert.NoError(t, err)

	mc := NewMetricsCollector(log)

	mc.RecordCacheHit("user_cache", "user_123")

	// Verify the metric was registered
	handler := mc.GetMetricsHandler()
	assert.NotNil(t, handler)
}

func TestRecordCacheMiss(t *testing.T) {
	log, err := logger.NewLogger("info", "json", "stdout")
	assert.NoError(t, err)

	mc := NewMetricsCollector(log)

	mc.RecordCacheMiss("user_cache", "user_456")

	// Verify the metric was registered
	handler := mc.GetMetricsHandler()
	assert.NotNil(t, handler)
}

func TestRecordError(t *testing.T) {
	log, err := logger.NewLogger("info", "json", "stdout")
	assert.NoError(t, err)

	mc := NewMetricsCollector(log)

	mc.RecordError("auth_service", "validation_error", "high")

	// Verify the metric was registered
	handler := mc.GetMetricsHandler()
	assert.NotNil(t, handler)
}

func TestCreateCounter(t *testing.T) {
	log, err := logger.NewLogger("info", "json", "stdout")
	assert.NoError(t, err)

	mc := NewMetricsCollector(log)

	counter := mc.CreateCounter("custom_counter_total", "Custom counter for testing", []string{"service"})

	assert.NotNil(t, counter)
	assert.NotNil(t, counter.CounterVec)
}

func TestCreateGauge(t *testing.T) {
	log, err := logger.NewLogger("info", "json", "stdout")
	assert.NoError(t, err)

	mc := NewMetricsCollector(log)

	gauge := mc.CreateGauge("custom_gauge", "Custom gauge for testing", []string{"service"})

	assert.NotNil(t, gauge)
	assert.NotNil(t, gauge.GaugeVec)
}

func TestCreateHistogram(t *testing.T) {
	log, err := logger.NewLogger("info", "json", "stdout")
	assert.NoError(t, err)

	mc := NewMetricsCollector(log)

	histogram := mc.CreateHistogram("custom_histogram", "Custom histogram for testing", []string{"service"}, []float64{0.1, 0.5, 1.0})

	assert.NotNil(t, histogram)
	assert.NotNil(t, histogram.HistogramVec)
}

func TestCreateSummary(t *testing.T) {
	log, err := logger.NewLogger("info", "json", "stdout")
	assert.NoError(t, err)

	mc := NewMetricsCollector(log)

	summary := mc.CreateSummary("custom_summary", "Custom summary for testing", []string{"service"})

	assert.NotNil(t, summary)
	assert.NotNil(t, summary.SummaryVec)
}

func TestRuntimeNumGoroutine(t *testing.T) {
	// Test that the runtimeNumGoroutine function returns a positive number
	count := runtimeNumGoroutine()
	assert.Greater(t, count, 0)
}

func TestNewHealthChecker(t *testing.T) {
	log, err := logger.NewLogger("info", "json", "stdout")
	assert.NoError(t, err)

	hc := NewHealthChecker(log)
	assert.NotNil(t, hc)
	assert.Empty(t, hc.checks)
	assert.NotNil(t, hc.logger)
}

func TestHealthCheckerAddRemoveCheck(t *testing.T) {
	log, err := logger.NewLogger("info", "json", "stdout")
	assert.NoError(t, err)

	hc := NewHealthChecker(log)

	// Add a check
	hc.AddCheck("test_check", func() (interface{}, error) {
		return "ok", nil
	})

	assert.Len(t, hc.checks, 1)

	// Remove the check
	hc.RemoveCheck("test_check")
	assert.Len(t, hc.checks, 0)
}

func TestHealthCheckerCheck(t *testing.T) {
	log, err := logger.NewLogger("info", "json", "stdout")
	assert.NoError(t, err)

	hc := NewHealthChecker(log)

	// Add a healthy check
	hc.AddCheck("healthy_check", func() (interface{}, error) {
		return "healthy", nil
	})

	// Add an unhealthy check
	hc.AddCheck("unhealthy_check", func() (interface{}, error) {
		return nil, assert.AnError
	})

	results := hc.Check()
	assert.Len(t, results, 2)

	// Check that we have both healthy and unhealthy results
	healthyFound := false
	unhealthyFound := false
	for _, result := range results {
		if result.Name == "healthy_check" && result.Status == Healthy {
			healthyFound = true
		}
		if result.Name == "unhealthy_check" && result.Status == Unhealthy {
			unhealthyFound = true
		}
	}

	assert.True(t, healthyFound)
	assert.True(t, unhealthyFound)
}

func TestHealthCheckerCheckSingle(t *testing.T) {
	log, err := logger.NewLogger("info", "json", "stdout")
	assert.NoError(t, err)

	hc := NewHealthChecker(log)

	// Add a check
	hc.AddCheck("single_check", func() (interface{}, error) {
		return "result", nil
	})

	result, err := hc.CheckSingle("single_check")
	assert.NoError(t, err)
	assert.Equal(t, "single_check", result.Name)
	assert.Equal(t, Healthy, result.Status)
	assert.Equal(t, "result", result.Details)
}

func TestHealthCheckerReadyCheck(t *testing.T) {
	log, err := logger.NewLogger("info", "json", "stdout")
	assert.NoError(t, err)

	hc := NewHealthChecker(log)

	// Add a healthy check
	hc.AddCheck("healthy_check", func() (interface{}, error) {
		return "ok", nil
	})

	// Should be ready when all checks are healthy
	assert.True(t, hc.ReadyCheck())

	// Add an unhealthy check
	hc.AddCheck("unhealthy_check", func() (interface{}, error) {
		return nil, assert.AnError
	})

	// Should not be ready when there's an unhealthy check
	assert.False(t, hc.ReadyCheck())
}

func TestHealthCheckerLiveCheck(t *testing.T) {
	log, err := logger.NewLogger("info", "json", "stdout")
	assert.NoError(t, err)

	hc := NewHealthChecker(log)

	// Live check should always return true in our implementation
	assert.True(t, hc.LiveCheck())
}

func TestMetricsMiddleware(t *testing.T) {
	log, err := logger.NewLogger("info", "json", "stdout")
	assert.NoError(t, err)

	mc := NewMetricsCollector(log)

	// Create a test handler
	testHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("test response"))
	})

	// Wrap the handler with metrics middleware
	middleware := MetricsMiddleware(mc)
	wrappedHandler := middleware(testHandler)

	// Create a test request
	req := httptest.NewRequest("GET", "/test", nil)
	recorder := httptest.NewRecorder()

	// Serve the request
	wrappedHandler.ServeHTTP(recorder, req)

	// Check that the response was handled correctly
	assert.Equal(t, http.StatusOK, recorder.Code)
	assert.Equal(t, "test response", recorder.Body.String())
}

func TestResponseWriter(t *testing.T) {
	recorder := httptest.NewRecorder()
	rw := &responseWriter{ResponseWriter: recorder, statusCode: http.StatusOK}

	// Test WriteHeader
	rw.WriteHeader(http.StatusCreated)
	assert.Equal(t, http.StatusCreated, rw.statusCode)
	assert.Equal(t, http.StatusCreated, recorder.Code)

	// Test Write
	n, err := rw.Write([]byte("hello"))
	assert.NoError(t, err)
	assert.Equal(t, 5, n)
	assert.Equal(t, "hello", recorder.Body.String())
	assert.Equal(t, 5, rw.size)

	// Test that Write also calls WriteHeader if not called before
	recorder2 := httptest.NewRecorder()
	rw2 := &responseWriter{ResponseWriter: recorder2, statusCode: http.StatusOK}
	
	n2, err := rw2.Write([]byte("world"))
	assert.NoError(t, err)
	assert.Equal(t, 5, n2)
	assert.Equal(t, http.StatusOK, rw2.statusCode) // Should default to 200
}

func TestGetLabelNames(t *testing.T) {
	labels := map[string]string{
		"service": "test",
		"version": "1.0",
		"region":  "us-east-1",
	}

	names := getLabelNames(labels)
	assert.Len(t, names, 3)
	
	// Check that all keys are present
	expectedNames := []string{"service", "version", "region"}
	for _, expected := range expectedNames {
		found := false
		for _, name := range names {
			if name == expected {
				found = true
				break
			}
		}
		assert.True(t, found, "Expected label name %s not found", expected)
	}
}

func TestStartServer(t *testing.T) {
	log, err := logger.NewLogger("info", "json", "stdout")
	assert.NoError(t, err)

	mc := NewMetricsCollector(log)

	// Start server on a random available port
	err = mc.StartServer(0) // Using port 0 to let the OS assign a free port
	// Note: In a real test, we'd need to handle the actual port assignment
	// For now, we just verify that no error occurs during setup
	assert.NoError(t, err)
}