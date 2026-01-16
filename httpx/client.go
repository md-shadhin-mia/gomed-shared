package httpx

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/md-shadhin-mia/gomed-shared/errors"
	"github.com/md-shadhin-mia/gomed-shared/logger"
)

// HTTPClient represents an HTTP client with configurable options
type HTTPClient struct {
	client     *http.Client
	baseURL    string
	headers    map[string]string
	timeout    time.Duration
	retryCount int
}

// RequestOptions contains options for HTTP requests
type RequestOptions struct {
	Headers    map[string]string
	QueryParams map[string]string
	Timeout    time.Duration
	RetryCount int
}

// NewHTTPClient creates a new HTTP client with default settings
func NewHTTPClient(baseURL string, timeout time.Duration) *HTTPClient {
	if timeout == 0 {
		timeout = 30 * time.Second
	}

	return &HTTPClient{
		client: &http.Client{
			Timeout: timeout,
		},
		baseURL: baseURL,
		headers: make(map[string]string),
		timeout: timeout,
	}
}

// AddHeader adds a header to all requests made by this client
func (c *HTTPClient) AddHeader(key, value string) {
	c.headers[key] = value
}

// SetRetryCount sets the number of retries for failed requests
func (c *HTTPClient) SetRetryCount(count int) {
	c.retryCount = count
}

// Get performs an HTTP GET request
func (c *HTTPClient) Get(ctx context.Context, path string, opts *RequestOptions) (*http.Response, error) {
	return c.doRequest(ctx, http.MethodGet, path, nil, opts)
}

// Post performs an HTTP POST request
func (c *HTTPClient) Post(ctx context.Context, path string, body interface{}, opts *RequestOptions) (*http.Response, error) {
	return c.doRequest(ctx, http.MethodPost, path, body, opts)
}

// Put performs an HTTP PUT request
func (c *HTTPClient) Put(ctx context.Context, path string, body interface{}, opts *RequestOptions) (*http.Response, error) {
	return c.doRequest(ctx, http.MethodPut, path, body, opts)
}

// Patch performs an HTTP PATCH request
func (c *HTTPClient) Patch(ctx context.Context, path string, body interface{}, opts *RequestOptions) (*http.Response, error) {
	return c.doRequest(ctx, http.MethodPatch, path, body, opts)
}

// Delete performs an HTTP DELETE request
func (c *HTTPClient) Delete(ctx context.Context, path string, opts *RequestOptions) (*http.Response, error) {
	return c.doRequest(ctx, http.MethodDelete, path, nil, opts)
}

// doRequest performs the actual HTTP request
func (c *HTTPClient) doRequest(ctx context.Context, method, path string, body interface{}, opts *RequestOptions) (*http.Response, error) {
	// Build URL
	fullURL := c.baseURL + path
	
	// Add query parameters if provided
	if opts != nil && opts.QueryParams != nil && len(opts.QueryParams) > 0 {
		u, err := url.Parse(fullURL)
		if err != nil {
			return nil, errors.Wrap(err, errors.ErrBadRequest, "invalid URL")
		}
		
		q := u.Query()
		for k, v := range opts.QueryParams {
			q.Set(k, v)
		}
		u.RawQuery = q.Encode()
		fullURL = u.String()
	}

	// Prepare request body
	var reqBody io.Reader
	if body != nil {
		jsonData, err := json.Marshal(body)
		if err != nil {
			return nil, errors.Wrap(err, errors.ErrBadRequest, "failed to marshal request body")
		}
		reqBody = bytes.NewBuffer(jsonData)
	}

	// Create request
	req, err := http.NewRequestWithContext(ctx, method, fullURL, reqBody)
	if err != nil {
		return nil, errors.Wrap(err, errors.ErrBadRequest, "failed to create request")
	}

	// Set headers
	req.Header.Set("Content-Type", "application/json")
	
	// Add default headers
	for k, v := range c.headers {
		req.Header.Set(k, v)
	}
	
	// Add request-specific headers
	if opts != nil && opts.Headers != nil {
		for k, v := range opts.Headers {
			req.Header.Set(k, v)
		}
	}

	// Set timeout if specified in options
	client := c.client
	if opts != nil && opts.Timeout != 0 {
		client = &http.Client{
			Timeout: opts.Timeout,
		}
	}

	// Perform request with retry logic
	var resp *http.Response
	var lastErr error
	
	maxRetries := c.retryCount
	if opts != nil && opts.RetryCount > 0 {
		maxRetries = opts.RetryCount
	}

	for i := 0; i <= maxRetries; i++ {
		resp, lastErr = client.Do(req)
		if lastErr == nil {
			break
		}
		
		if i < maxRetries {
			// Wait before retrying (exponential backoff)
			time.Sleep(time.Duration(i+1) * time.Second)
		}
	}

	if lastErr != nil {
		return nil, errors.Wrap(lastErr, errors.ErrInternal, "request failed after retries")
	}

	return resp, nil
}

// DoJSON performs a request and automatically unmarshals the response into the provided struct
func (c *HTTPClient) DoJSON(ctx context.Context, method, path string, requestBody, responseBody interface{}, opts *RequestOptions) error {
	resp, err := c.doRequest(ctx, method, path, requestBody, opts)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	// Check status code
	if resp.StatusCode >= 400 {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return errors.New(
			errors.ErrorCode(fmt.Sprintf("ERR_HTTP_%d", resp.StatusCode)),
			fmt.Sprintf("HTTP request failed with status %d: %s", resp.StatusCode, string(bodyBytes)),
		)
	}

	// Decode response
	if responseBody != nil {
		if err := json.NewDecoder(resp.Body).Decode(responseBody); err != nil {
			return errors.Wrap(err, errors.ErrInternal, "failed to decode response")
		}
	}

	return nil
}

// GetJSON performs a GET request and unmarshals the response
func (c *HTTPClient) GetJSON(ctx context.Context, path string, responseBody interface{}, opts *RequestOptions) error {
	return c.DoJSON(ctx, http.MethodGet, path, nil, responseBody, opts)
}

// PostJSON performs a POST request and unmarshals the response
func (c *HTTPClient) PostJSON(ctx context.Context, path string, requestBody, responseBody interface{}, opts *RequestOptions) error {
	return c.DoJSON(ctx, http.MethodPost, path, requestBody, responseBody, opts)
}

// PutJSON performs a PUT request and unmarshals the response
func (c *HTTPClient) PutJSON(ctx context.Context, path string, requestBody, responseBody interface{}, opts *RequestOptions) error {
	return c.DoJSON(ctx, http.MethodPut, path, requestBody, responseBody, opts)
}

// PatchJSON performs a PATCH request and unmarshals the response
func (c *HTTPClient) PatchJSON(ctx context.Context, path string, requestBody, responseBody interface{}, opts *RequestOptions) error {
	return c.DoJSON(ctx, http.MethodPatch, path, requestBody, responseBody, opts)
}

// DeleteJSON performs a DELETE request and unmarshals the response
func (c *HTTPClient) DeleteJSON(ctx context.Context, path string, responseBody interface{}, opts *RequestOptions) error {
	return c.DoJSON(ctx, http.MethodDelete, path, nil, responseBody, opts)
}

// Middleware for common HTTP operations
type Middleware struct{}

// CORSMiddleware adds CORS headers to responses
func CORSMiddleware(allowedOrigins []string) gin.HandlerFunc {
	return func(c *gin.Context) {
		origin := c.Request.Header.Get("Origin")
		
		// Check if origin is allowed
		isAllowed := false
		if len(allowedOrigins) == 0 {
			isAllowed = true // Allow all if no origins specified
		} else {
			for _, allowedOrigin := range allowedOrigins {
				if origin == allowedOrigin || allowedOrigin == "*" {
					isAllowed = true
					break
				}
			}
		}
		
		if isAllowed {
			c.Header("Access-Control-Allow-Origin", origin)
		}
		
		c.Header("Access-Control-Allow-Credentials", "true")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Header("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, PATCH, DELETE")
		
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		
		c.Next()
	}
}

// RequestLoggingMiddleware logs incoming requests
func RequestLoggingMiddleware(logger *logger.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		
		// Process request
		c.Next()
		
		duration := time.Since(start)
		
		userID := c.GetString("user_id") // Assuming user ID is set in context by auth middleware
		
		logger.LogRequest(
			c.Request.Method,
			c.Request.URL.Path,
			c.Request.UserAgent(),
			c.Writer.Status(),
			duration,
			userID,
		)
	}
}

// RecoveryMiddleware recovers from panics and returns a 500 error
func RecoveryMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				logger.Error("Panic recovered", 
					logger.Field{Key: "error", Value: err},
					logger.Field{Key: "path", Value: c.Request.URL.Path},
					logger.Field{Key: "method", Value: c.Request.Method},
				)
				
				c.JSON(http.StatusInternalServerError, gin.H{
					"error":   errors.ErrInternal,
					"message": "Internal server error",
				})
				
				c.Abort()
			}
		}()
		
		c.Next()
	}
}

// RateLimitMiddleware provides basic rate limiting
func RateLimitMiddleware(maxRequests int, window time.Duration) gin.HandlerFunc {
	type RequestRecord struct {
		count    int
		lastTime time.Time
	}
	
	requests := make(map[string]*RequestRecord)
	
	return func(c *gin.Context) {
		ip := c.ClientIP()
		
		now := time.Now()
		
		record, exists := requests[ip]
		if !exists {
			record = &RequestRecord{
				count:    1,
				lastTime: now,
			}
			requests[ip] = record
			c.Next()
			return
		}
		
		// Reset counter if window has passed
		if now.Sub(record.lastTime) > window {
			record.count = 1
			record.lastTime = now
			c.Next()
			return
		}
		
		// Check if limit exceeded
		if record.count >= maxRequests {
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error":   errors.ErrRateLimit,
				"message": "Rate limit exceeded",
			})
			c.Abort()
			return
		}
		
		record.count++
		c.Next()
	}
}

// JSONMiddleware ensures JSON content type
func JSONMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		contentType := c.GetHeader("Content-Type")
		if !strings.HasPrefix(contentType, "application/json") && 
		   c.Request.Method == "POST" || c.Request.Method == "PUT" || c.Request.Method == "PATCH" {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":   errors.ErrBadRequest,
				"message": "Content-Type must be application/json",
			})
			c.Abort()
			return
		}
		
		c.Next()
	}
}

// SetupRouter creates a new Gin router with common middleware
func SetupRouter(mode string) *gin.Engine {
	if mode != "" {
		gin.SetMode(mode)
	}
	
	r := gin.New()
	
	// Add common middleware
	r.Use(JSONMiddleware())
	r.Use(RecoveryMiddleware())
	
	return r
}

// SendSuccessResponse sends a success response with data
func SendSuccessResponse(c *gin.Context, data interface{}, message string) {
	response := gin.H{
		"success": true,
		"data":    data,
	}
	
	if message != "" {
		response["message"] = message
	}
	
	c.JSON(http.StatusOK, response)
}

// SendPaginatedResponse sends a paginated response
func SendPaginatedResponse(c *gin.Context, data interface{}, page, limit, total int) {
	pages := total / limit
	if total%limit > 0 {
		pages++
	}
	
	response := gin.H{
		"success": true,
		"data":    data,
		"pagination": gin.H{
			"page":  page,
			"limit": limit,
			"total": total,
			"pages": pages,
		},
	}
	
	c.JSON(http.StatusOK, response)
}

// ParseJSONBody parses JSON request body into the provided struct
func ParseJSONBody(c *gin.Context, obj interface{}) error {
	if err := c.ShouldBindJSON(obj); err != nil {
		return errors.Wrap(err, errors.ErrBadRequest, "invalid JSON in request body")
	}
	return nil
}

// GetQueryParam gets a query parameter with validation
func GetQueryParam(c *gin.Context, param string, required bool) (string, error) {
	value := c.Query(param)
	
	if required && value == "" {
		return "", errors.New(errors.ErrValidation, fmt.Sprintf("query parameter '%s' is required", param))
	}
	
	return value, nil
}

// GetPathParam gets a path parameter with validation
func GetPathParam(c *gin.Context, param string) (string, error) {
	value := c.Param(param)
	
	if value == "" {
		return "", errors.New(errors.ErrValidation, fmt.Sprintf("path parameter '%s' is required", param))
	}
	
	return value, nil
}

// GetHeader gets a header value with validation
func GetHeader(c *gin.Context, header string, required bool) (string, error) {
	value := c.GetHeader(header)
	
	if required && value == "" {
		return "", errors.New(errors.ErrValidation, fmt.Sprintf("header '%s' is required", header))
	}
	
	return value, nil
}