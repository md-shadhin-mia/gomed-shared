package errors

import (
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// ErrorCode represents a unique error code for identification
type ErrorCode string

const (
	// Generic errors
	ErrUnknown          ErrorCode = "ERR_UNKNOWN"
	ErrValidation       ErrorCode = "ERR_VALIDATION"
	ErrNotFound         ErrorCode = "ERR_NOT_FOUND"
	ErrUnauthorized     ErrorCode = "ERR_UNAUTHORIZED"
	ErrForbidden        ErrorCode = "ERR_FORBIDDEN"
	ErrConflict         ErrorCode = "ERR_CONFLICT"
	ErrInternal         ErrorCode = "ERR_INTERNAL"
	ErrBadRequest       ErrorCode = "ERR_BAD_REQUEST"
	ErrTimeout          ErrorCode = "ERR_TIMEOUT"
	ErrRateLimit        ErrorCode = "ERR_RATE_LIMIT"
	ErrServiceUnavailable ErrorCode = "ERR_SERVICE_UNAVAILABLE"

	// Authentication errors
	ErrInvalidCredentials ErrorCode = "ERR_INVALID_CREDENTIALS"
	ErrTokenExpired       ErrorCode = "ERR_TOKEN_EXPIRED"
	ErrTokenInvalid       ErrorCode = "ERR_TOKEN_INVALID"
	ErrTokenMalformed     ErrorCode = "ERR_TOKEN_MALFORMED"
	ErrTokenNotActive     ErrorCode = "ERR_TOKEN_NOT_ACTIVE"

	// Database errors
	ErrDatabaseConnection ErrorCode = "ERR_DB_CONNECTION"
	ErrDatabaseQuery      ErrorCode = "ERR_DB_QUERY"
	ErrDatabaseNotFound   ErrorCode = "ERR_DB_NOT_FOUND"
	ErrDatabaseDuplicate  ErrorCode = "ERR_DB_DUPLICATE"

	// Business logic errors
	ErrInsufficientFunds ErrorCode = "ERR_INSUFFICIENT_FUNDS"
	ErrAccountLocked     ErrorCode = "ERR_ACCOUNT_LOCKED"
	ErrResourceLimit     ErrorCode = "ERR_RESOURCE_LIMIT"
)

// AppError represents a structured application error
type AppError struct {
	Code    ErrorCode `json:"code"`
	Message string    `json:"message"`
	Details string    `json:"details,omitempty"`
	Err     error     `json:"-"`
	Status  int       `json:"-"`

	// Additional context for debugging
	Context map[string]interface{} `json:"context,omitempty"`
}

// Error implements the error interface
func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %s", e.Message, e.Err.Error())
	}
	return e.Message
}

// Unwrap returns the underlying error
func (e *AppError) Unwrap() error {
	return e.Err
}

// Is compares this error with another error
func (e *AppError) Is(target error) bool {
	if appErr, ok := target.(*AppError); ok {
		return e.Code == appErr.Code
	}
	return false
}

// New creates a new AppError
func New(code ErrorCode, message string) *AppError {
	return &AppError{
		Code:    code,
		Message: message,
		Status:  getStatusCode(code),
	}
}

// NewWithDetails creates a new AppError with additional details
func NewWithDetails(code ErrorCode, message string, details string) *AppError {
	return &AppError{
		Code:    code,
		Message: message,
		Details: details,
		Status:  getStatusCode(code),
	}
}

// Wrap wraps an existing error with additional context
func Wrap(err error, code ErrorCode, message string) *AppError {
	if err == nil {
		return nil
	}
	
	return &AppError{
		Code:    code,
		Message: message,
		Err:     err,
		Status:  getStatusCode(code),
	}
}

// WrapWithDetails wraps an existing error with additional context and details
func WrapWithDetails(err error, code ErrorCode, message string, details string) *AppError {
	if err == nil {
		return nil
	}
	
	return &AppError{
		Code:    code,
		Message: message,
		Details: details,
		Err:     err,
		Status:  getStatusCode(code),
	}
}

// WithContext adds context to an AppError
func (e *AppError) WithContext(context map[string]interface{}) *AppError {
	e.Context = context
	return e
}

// WithField adds a single field to the context
func (e *AppError) WithField(key string, value interface{}) *AppError {
	if e.Context == nil {
		e.Context = make(map[string]interface{})
	}
	e.Context[key] = value
	return e
}

// FromError attempts to convert a generic error to AppError
func FromError(err error) *AppError {
	if err == nil {
		return nil
	}
	
	if appErr, ok := err.(*AppError); ok {
		return appErr
	}
	
	// If it's not an AppError, wrap it as a generic error
	return Wrap(err, ErrUnknown, "An unknown error occurred")
}

// IsCode checks if an error has a specific error code
func IsCode(err error, code ErrorCode) bool {
	appErr := FromError(err)
	if appErr == nil {
		return false
	}
	return appErr.Code == code
}

// IsNotFound checks if an error is a not found error
func IsNotFound(err error) bool {
	return IsCode(err, ErrNotFound)
}

// IsUnauthorized checks if an error is an unauthorized error
func IsUnauthorized(err error) bool {
	return IsCode(err, ErrUnauthorized)
}

// IsForbidden checks if an error is a forbidden error
func IsForbidden(err error) bool {
	return IsCode(err, ErrForbidden)
}

// IsValidationError checks if an error is a validation error
func IsValidationError(err error) bool {
	return IsCode(err, ErrValidation)
}

// IsConflict checks if an error is a conflict error
func IsConflict(err error) bool {
	return IsCode(err, ErrConflict)
}

// IsInternalError checks if an error is an internal error
func IsInternalError(err error) bool {
	return IsCode(err, ErrInternal)
}

// getStatusCode returns the HTTP status code for an error code
func getStatusCode(code ErrorCode) int {
	switch code {
	case ErrValidation, ErrBadRequest:
		return http.StatusBadRequest
	case ErrUnauthorized:
		return http.StatusUnauthorized
	case ErrForbidden:
		return http.StatusForbidden
	case ErrNotFound:
		return http.StatusNotFound
	case ErrConflict:
		return http.StatusConflict
	case ErrTimeout:
		return http.StatusRequestTimeout
	case ErrRateLimit:
		return http.StatusTooManyRequests
	case ErrServiceUnavailable:
		return http.StatusServiceUnavailable
	case ErrInternal:
		return http.StatusInternalServerError
	default:
		return http.StatusInternalServerError
	}
}

// HTTPResponse represents an HTTP error response
type HTTPResponse struct {
	Error   ErrorCode               `json:"error"`
	Message string                  `json:"message"`
	Details string                  `json:"details,omitempty"`
	Context map[string]interface{}  `json:"context,omitempty"`
}

// ToHTTPResponse converts an AppError to an HTTP response
func (e *AppError) ToHTTPResponse() HTTPResponse {
	resp := HTTPResponse{
		Error:   e.Code,
		Message: e.Message,
		Details: e.Details,
	}
	
	if e.Context != nil {
		resp.Context = e.Context
	}
	
	return resp
}

// SendErrorResponse sends an error response using Gin context
func SendErrorResponse(c *gin.Context, err error) {
	appErr := FromError(err)
	if appErr == nil {
		appErr = New(ErrUnknown, "An unknown error occurred")
	}

	c.JSON(appErr.Status, appErr.ToHTTPResponse())
}

// ValidateRequired validates that a value is not empty
func ValidateRequired(value interface{}, fieldName string) error {
	if value == nil {
		return New(ErrValidation, fmt.Sprintf("%s is required", fieldName))
	}
	
	switch v := value.(type) {
	case string:
		if strings.TrimSpace(v) == "" {
			return New(ErrValidation, fmt.Sprintf("%s is required", fieldName))
		}
	case []byte:
		if len(v) == 0 {
			return New(ErrValidation, fmt.Sprintf("%s is required", fieldName))
		}
	default:
		// For other types, we'll use reflection to check if zero value
		if isEmptyValue(value) {
			return New(ErrValidation, fmt.Sprintf("%s is required", fieldName))
		}
	}
	
	return nil
}

// ValidateEmail validates email format
func ValidateEmail(email string) error {
	if !strings.Contains(email, "@") || !strings.Contains(email, ".") {
		return New(ErrValidation, "invalid email format")
	}
	return nil
}

// ValidateMinLength validates minimum length of a string
func ValidateMinLength(s string, minLen int, fieldName string) error {
	if len(s) < minLen {
		return New(ErrValidation, fmt.Sprintf("%s must be at least %d characters", fieldName, minLen))
	}
	return nil
}

// ValidateMaxLength validates maximum length of a string
func ValidateMaxLength(s string, maxLen int, fieldName string) error {
	if len(s) > maxLen {
		return New(ErrValidation, fmt.Sprintf("%s must be no more than %d characters", fieldName, maxLen))
	}
	return nil
}

// isEmptyValue checks if a value is its zero value
func isEmptyValue(value interface{}) bool {
	if value == nil {
		return true
	}
	
	switch v := value.(type) {
	case string:
		return v == ""
	case int:
		return v == 0
	case int32:
		return v == 0
	case int64:
		return v == 0
	case float32:
		return v == 0
	case float64:
		return v == 0
	case bool:
		return !v
	case []interface{}:
		return len(v) == 0
	default:
		return false
	}
}

// MultiError represents multiple errors
type MultiError struct {
	Errors []error
}

// NewMultiError creates a new MultiError
func NewMultiError() *MultiError {
	return &MultiError{
		Errors: make([]error, 0),
	}
}

// Add adds an error to the MultiError
func (me *MultiError) Add(err error) {
	if err != nil {
		me.Errors = append(me.Errors, err)
	}
}

// Error implements the error interface
func (me *MultiError) Error() string {
	if len(me.Errors) == 0 {
		return ""
	}
	
	messages := make([]string, len(me.Errors))
	for i, err := range me.Errors {
		messages[i] = err.Error()
	}
	
	return fmt.Sprintf("multiple errors occurred: [%s]", strings.Join(messages, "; "))
}

// HasErrors returns true if there are errors
func (me *MultiError) HasErrors() bool {
	return len(me.Errors) > 0
}

// First returns the first error in the list
func (me *MultiError) First() error {
	if len(me.Errors) == 0 {
		return nil
	}
	return me.Errors[0]
}

// AsAppError converts the first error to AppError if possible
func (me *MultiError) AsAppError() *AppError {
	if len(me.Errors) == 0 {
		return nil
	}
	return FromError(me.Errors[0])
}

// CombineErrors combines multiple errors into a single error
func CombineErrors(errs ...error) error {
	multiErr := NewMultiError()
	for _, err := range errs {
		multiErr.Add(err)
	}
	
	if multiErr.HasErrors() {
		return multiErr
	}
	
	return nil
}

// IsEmpty checks if an error is nil or empty
func IsEmpty(err error) bool {
	if err == nil {
		return true
	}
	
	var multiErr *MultiError
	if errors.As(err, &multiErr) {
		return !multiErr.HasErrors()
	}
	
	return false
}