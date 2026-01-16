package metrics

import (
	"context"
	"fmt"
	"net/http"
	"runtime"
	"sync"
	"time"

	"github.com/md-shadhin-mia/gomed-shared/logger"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// MetricType represents the type of metric
type MetricType string

const (
	CounterMetric   MetricType = "counter"
	GaugeMetric     MetricType = "gauge"
	HistogramMetric MetricType = "histogram"
	SummaryMetric   MetricType = "summary"
)

// MetricsCollector manages application metrics
type MetricsCollector struct {
	registry *prometheus.Registry
	logger   *logger.Logger

	// Predefined metrics
	httpRequestsTotal    *prometheus.CounterVec
	httpRequestDuration  *prometheus.HistogramVec
	httpResponseSize     *prometheus.HistogramVec
	databaseQueriesTotal *prometheus.CounterVec
	cacheHitsTotal       *prometheus.CounterVec
	cacheMissesTotal     *prometheus.CounterVec
	errorCount           *prometheus.CounterVec
	activeGoroutines     prometheus.GaugeFunc
}

// Counter represents a Prometheus counter
type Counter struct {
	*prometheus.CounterVec
}

// Gauge represents a Prometheus gauge
type Gauge struct {
	*prometheus.GaugeVec
}

// Histogram represents a Prometheus histogram
type Histogram struct {
	*prometheus.HistogramVec
}

// Summary represents a Prometheus summary
type Summary struct {
	*prometheus.SummaryVec
}

// NewMetricsCollector creates a new metrics collector
func NewMetricsCollector(log *logger.Logger) *MetricsCollector {
	if log == nil {
		var err error
		log, err = logger.NewLogger("info", "json", "stdout")
		if err != nil {
			log = &logger.Logger{}
		}
	}

	registry := prometheus.NewRegistry()

	mc := &MetricsCollector{
		registry: registry,
		logger:   log,
	}

	// Register predefined metrics
	mc.registerPredefinedMetrics()

	return mc
}

// registerPredefinedMetrics registers commonly used metrics
func (mc *MetricsCollector) registerPredefinedMetrics() {
	// HTTP request counters
	mc.httpRequestsTotal = promauto.With(mc.registry).NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total number of HTTP requests",
		},
		[]string{"method", "endpoint", "status_code"},
	)

	// HTTP request duration histogram
	mc.httpRequestDuration = promauto.With(mc.registry).NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "HTTP request duration in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"method", "endpoint", "status_code"},
	)

	// HTTP response size histogram
	mc.httpResponseSize = promauto.With(mc.registry).NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_response_size_bytes",
			Help:    "HTTP response size in bytes",
			Buckets: prometheus.ExponentialBuckets(100, 10, 8), // 100 bytes to 10MB
		},
		[]string{"method", "endpoint", "status_code"},
	)

	// Database query counters
	mc.databaseQueriesTotal = promauto.With(mc.registry).NewCounterVec(
		prometheus.CounterOpts{
			Name: "database_queries_total",
			Help: "Total number of database queries",
		},
		[]string{"operation", "table", "status"},
	)

	// Cache hit/miss counters
	mc.cacheHitsTotal = promauto.With(mc.registry).NewCounterVec(
		prometheus.CounterOpts{
			Name: "cache_hits_total",
			Help: "Total number of cache hits",
		},
		[]string{"cache_name", "key"},
	)

	mc.cacheMissesTotal = promauto.With(mc.registry).NewCounterVec(
		prometheus.CounterOpts{
			Name: "cache_misses_total",
			Help: "Total number of cache misses",
		},
		[]string{"cache_name", "key"},
	)

	// Error counters
	mc.errorCount = promauto.With(mc.registry).NewCounterVec(
		prometheus.CounterOpts{
			Name: "errors_total",
			Help: "Total number of errors",
		},
		[]string{"service", "error_type", "severity"},
	)

	// Active goroutines gauge
	mc.activeGoroutines = promauto.With(mc.registry).NewGaugeFunc(
		prometheus.GaugeOpts{
			Name: "go_goroutines_active",
			Help: "Number of active goroutines",
		},
		func() float64 {
			return float64(getGoroutineCount())
		},
	)
}

// StartServer starts the metrics server on the specified port
func (mc *MetricsCollector) StartServer(port int) error {
	addr := fmt.Sprintf(":%d", port)
	
	// Create HTTP handler for metrics
	metricsHandler := promhttp.HandlerFor(mc.registry, promhttp.HandlerOpts{
		EnableOpenMetrics: true,
	})

	// Create HTTP server
	server := &http.Server{
		Addr:         addr,
		Handler:      metricsHandler,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	mc.logger.Info("Starting metrics server", logger.Field{Key: "address", Value: addr})

	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			mc.logger.Error("Metrics server error", logger.Field{Key: "error", Value: err})
		}
	}()

	return nil
}

// StopServer stops the metrics server gracefully
func (mc *MetricsCollector) StopServer(server *http.Server) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	mc.logger.Info("Stopping metrics server")
	return server.Shutdown(ctx)
}

// IncrementCounter increments a counter metric
func (mc *MetricsCollector) IncrementCounter(name string, labels map[string]string) {
	counter := promauto.With(mc.registry).NewCounterVec(
		prometheus.CounterOpts{
			Name: name,
			Help: fmt.Sprintf("Counter for %s", name),
		},
		getLabelNames(labels),
	)

	counter.With(labels).Inc()
}

// SetGauge sets a gauge metric to a specific value
func (mc *MetricsCollector) SetGauge(name string, value float64, labels map[string]string) {
	gauge := promauto.With(mc.registry).NewGaugeVec(
		prometheus.GaugeOpts{
			Name: name,
			Help: fmt.Sprintf("Gauge for %s", name),
		},
		getLabelNames(labels),
	)

	gauge.With(labels).Set(value)
}

// ObserveHistogram observes a value for a histogram metric
func (mc *MetricsCollector) ObserveHistogram(name string, value float64, labels map[string]string) {
	histogram := promauto.With(mc.registry).NewHistogramVec(
		prometheus.HistogramOpts{
			Name: name,
			Help: fmt.Sprintf("Histogram for %s", name),
		},
		getLabelNames(labels),
	)

	histogram.With(labels).Observe(value)
}

// ObserveSummary observes a value for a summary metric
func (mc *MetricsCollector) ObserveSummary(name string, value float64, labels map[string]string) {
	summary := promauto.With(mc.registry).NewSummaryVec(
		prometheus.SummaryOpts{
			Name: name,
			Help: fmt.Sprintf("Summary for %s", name),
		},
		getLabelNames(labels),
	)

	summary.With(labels).Observe(value)
}

// RecordHTTPRequest records metrics for an HTTP request
func (mc *MetricsCollector) RecordHTTPRequest(method, endpoint string, statusCode int, duration time.Duration, responseSize int) {
	labels := prometheus.Labels{
		"method":      method,
		"endpoint":    endpoint,
		"status_code": fmt.Sprintf("%d", statusCode),
	}

	mc.httpRequestsTotal.With(labels).Inc()
	mc.httpRequestDuration.With(labels).Observe(duration.Seconds())
	mc.httpResponseSize.With(labels).Observe(float64(responseSize))
}

// RecordDatabaseQuery records metrics for a database query
func (mc *MetricsCollector) RecordDatabaseQuery(operation, table string, success bool) {
	status := "success"
	if !success {
		status = "error"
	}

	labels := prometheus.Labels{
		"operation": operation,
		"table":     table,
		"status":    status,
	}

	mc.databaseQueriesTotal.With(labels).Inc()
}

// RecordCacheHit records a cache hit
func (mc *MetricsCollector) RecordCacheHit(cacheName, key string) {
	labels := prometheus.Labels{
		"cache_name": cacheName,
		"key":        key,
	}

	mc.cacheHitsTotal.With(labels).Inc()
}

// RecordCacheMiss records a cache miss
func (mc *MetricsCollector) RecordCacheMiss(cacheName, key string) {
	labels := prometheus.Labels{
		"cache_name": cacheName,
		"key":        key,
	}

	mc.cacheMissesTotal.With(labels).Inc()
}

// RecordError records an error metric
func (mc *MetricsCollector) RecordError(service, errorType, severity string) {
	labels := prometheus.Labels{
		"service":     service,
		"error_type":  errorType,
		"severity":    severity,
	}

	mc.errorCount.With(labels).Inc()
}

// CreateCounter creates a new counter metric
func (mc *MetricsCollector) CreateCounter(name, help string, labelNames []string) *Counter {
	counterVec := promauto.With(mc.registry).NewCounterVec(
		prometheus.CounterOpts{
			Name: name,
			Help: help,
		},
		labelNames,
	)

	return &Counter{counterVec}
}

// CreateGauge creates a new gauge metric
func (mc *MetricsCollector) CreateGauge(name, help string, labelNames []string) *Gauge {
	gaugeVec := promauto.With(mc.registry).NewGaugeVec(
		prometheus.GaugeOpts{
			Name: name,
			Help: help,
		},
		labelNames,
	)

	return &Gauge{gaugeVec}
}

// CreateHistogram creates a new histogram metric
func (mc *MetricsCollector) CreateHistogram(name, help string, labelNames []string, buckets []float64) *Histogram {
	histVec := promauto.With(mc.registry).NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    name,
			Help:    help,
			Buckets: buckets,
		},
		labelNames,
	)

	return &Histogram{histVec}
}

// CreateSummary creates a new summary metric
func (mc *MetricsCollector) CreateSummary(name, help string, labelNames []string) *Summary {
	sumVec := promauto.With(mc.registry).NewSummaryVec(
		prometheus.SummaryOpts{
			Name: name,
			Help: help,
		},
		labelNames,
	)

	return &Summary{sumVec}
}

// getLabelNames extracts label names from a map of labels
func getLabelNames(labels map[string]string) []string {
	names := make([]string, 0, len(labels))
	for name := range labels {
		names = append(names, name)
	}
	return names
}

// getGoroutineCount returns the current number of goroutines
func getGoroutineCount() int {
	return runtimeNumGoroutine()
}

// runtimeNumGoroutine is a wrapper for runtime.NumGoroutine to allow for testing
var runtimeNumGoroutine = func() int {
	return runtime.NumGoroutine()
}

// HealthChecker provides health check functionality
type HealthChecker struct {
	checks   map[string]HealthCheckFunc
	mutex    sync.RWMutex
	logger   *logger.Logger
}

// HealthStatus represents the status of a health check
type HealthStatus string

const (
	Healthy   HealthStatus = "healthy"
	Unhealthy HealthStatus = "unhealthy"
	Unknown   HealthStatus = "unknown"
)

// HealthCheckResult represents the result of a health check
type HealthCheckResult struct {
	Name      string       `json:"name"`
	Status    HealthStatus `json:"status"`
	Details   interface{}  `json:"details,omitempty"`
	Timestamp time.Time    `json:"timestamp"`
}

// HealthCheckFunc is a function that performs a health check
type HealthCheckFunc func() (interface{}, error)

// NewHealthChecker creates a new health checker
func NewHealthChecker(log *logger.Logger) *HealthChecker {
	if log == nil {
		var err error
		log, err = logger.NewLogger("info", "json", "stdout")
		if err != nil {
			log = &logger.Logger{}
		}
	}

	return &HealthChecker{
		checks: make(map[string]HealthCheckFunc),
		logger: log,
	}
}

// AddCheck adds a health check function
func (hc *HealthChecker) AddCheck(name string, checkFunc HealthCheckFunc) {
	hc.mutex.Lock()
	defer hc.mutex.Unlock()

	hc.checks[name] = checkFunc
	hc.logger.Info("Health check added", logger.Field{Key: "name", Value: name})
}

// RemoveCheck removes a health check
func (hc *HealthChecker) RemoveCheck(name string) {
	hc.mutex.Lock()
	defer hc.mutex.Unlock()

	delete(hc.checks, name)
	hc.logger.Info("Health check removed", logger.Field{Key: "name", Value: name})
}

// Check performs all registered health checks
func (hc *HealthChecker) Check() []HealthCheckResult {
	hc.mutex.RLock()
	defer hc.mutex.RUnlock()

	var results []HealthCheckResult

	for name, checkFunc := range hc.checks {
		details, err := checkFunc()
		status := Healthy
		if err != nil {
			status = Unhealthy
		}

		result := HealthCheckResult{
			Name:      name,
			Status:    status,
			Details:   details,
			Timestamp: time.Now(),
		}

		results = append(results, result)
	}

	return results
}

// CheckSingle performs a specific health check
func (hc *HealthChecker) CheckSingle(name string) (*HealthCheckResult, error) {
	hc.mutex.RLock()
	defer hc.mutex.RUnlock()

	checkFunc, exists := hc.checks[name]
	if !exists {
		return nil, fmt.Errorf("health check '%s' not found", name)
	}

	details, err := checkFunc()
	status := Healthy
	if err != nil {
		status = Unhealthy
	}

	result := &HealthCheckResult{
		Name:      name,
		Status:    status,
		Details:   details,
		Timestamp: time.Now(),
	}

	return result, nil
}

// ReadyCheck checks if the service is ready to serve traffic
func (hc *HealthChecker) ReadyCheck() bool {
	results := hc.Check()
	for _, result := range results {
		if result.Status == Unhealthy {
			return false
		}
	}
	return true
}

// LiveCheck checks if the service is alive
func (hc *HealthChecker) LiveCheck() bool {
	// For liveness, we just check that the health checker itself is working
	// In a real implementation, this might check more critical aspects
	return true
}

// MetricsMiddleware provides middleware for collecting HTTP metrics
func MetricsMiddleware(collector *MetricsCollector) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			
			// Wrap the response writer to capture status code and response size
			wrapped := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}
			
			next.ServeHTTP(wrapped, r)
			
			duration := time.Since(start)
			
			// Record metrics
			collector.RecordHTTPRequest(
				r.Method,
				r.URL.Path,
				wrapped.statusCode,
				duration,
				wrapped.size,
			)
		})
	}
}

// responseWriter wraps http.ResponseWriter to capture status code and size
type responseWriter struct {
	http.ResponseWriter
	statusCode int
	size       int
	wroteHeader bool
}

func (rw *responseWriter) WriteHeader(code int) {
	if !rw.wroteHeader {
		rw.statusCode = code
		rw.wroteHeader = true
		rw.ResponseWriter.WriteHeader(code)
	}
}

func (rw *responseWriter) Write(b []byte) (int, error) {
	if !rw.wroteHeader {
		rw.WriteHeader(http.StatusOK)
	}
	size, err := rw.ResponseWriter.Write(b)
	rw.size += size
	return size, err
}

// GetMetricsHandler returns an HTTP handler for serving metrics
func (mc *MetricsCollector) GetMetricsHandler() http.Handler {
	return promhttp.HandlerFor(mc.registry, promhttp.HandlerOpts{
		EnableOpenMetrics: true,
	})
}