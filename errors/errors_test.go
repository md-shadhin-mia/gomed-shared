package errors

import (
	"errors"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewError(t *testing.T) {
	err := New(ErrNotFound, "Item not found")
	assert.Equal(t, ErrNotFound, err.Code)
	assert.Equal(t, "Item not found", err.Message)
	assert.Equal(t, http.StatusNotFound, err.Status)
}

func TestNewWithDetails(t *testing.T) {
	err := NewWithDetails(ErrValidation, "Invalid input", "Field 'email' is required")
	assert.Equal(t, ErrValidation, err.Code)
	assert.Equal(t, "Invalid input", err.Message)
	assert.Equal(t, "Field 'email' is required", err.Details)
	assert.Equal(t, http.StatusBadRequest, err.Status)
}

func TestWrapError(t *testing.T) {
	originalErr := errors.New("database error")
	wrappedErr := Wrap(originalErr, ErrDatabaseQuery, "Failed to query database")
	
	assert.Equal(t, ErrDatabaseQuery, wrappedErr.Code)
	assert.Equal(t, "Failed to query database", wrappedErr.Message)
	assert.Equal(t, originalErr, wrappedErr.Unwrap())
}

func TestWrapWithDetails(t *testing.T) {
	originalErr := errors.New("database error")
	wrappedErr := WrapWithDetails(originalErr, ErrDatabaseQuery, "Failed to query database", "Query failed due to connection issue")
	
	assert.Equal(t, ErrDatabaseQuery, wrappedErr.Code)
	assert.Equal(t, "Failed to query database", wrappedErr.Message)
	assert.Equal(t, "Query failed due to connection issue", wrappedErr.Details)
	assert.Equal(t, originalErr, wrappedErr.Unwrap())
}

func TestWithContext(t *testing.T) {
	err := New(ErrNotFound, "Item not found")
	context := map[string]interface{}{
		"user_id": 123,
		"item_id": "abc",
	}
	err = err.WithContext(context)
	
	assert.Equal(t, context, err.Context)
}

func TestWithField(t *testing.T) {
	err := New(ErrNotFound, "Item not found")
	err = err.WithField("user_id", 123)
	
	expectedContext := map[string]interface{}{
		"user_id": 123,
	}
	assert.Equal(t, expectedContext, err.Context)
}

func TestFromError(t *testing.T) {
	// Test with AppError
	appErr := New(ErrNotFound, "Item not found")
	result := FromError(appErr)
	assert.Equal(t, appErr, result)

	// Test with generic error
	genericErr := errors.New("generic error")
	result = FromError(genericErr)
	assert.NotNil(t, result)
	assert.Equal(t, ErrUnknown, result.Code)
}

func TestIsCode(t *testing.T) {
	err := New(ErrNotFound, "Item not found")
	assert.True(t, IsCode(err, ErrNotFound))
	assert.False(t, IsCode(err, ErrUnauthorized))
}

func TestIsHelpers(t *testing.T) {
	notFoundErr := New(ErrNotFound, "Not found")
	unauthorizedErr := New(ErrUnauthorized, "Unauthorized")
	forbiddenErr := New(ErrForbidden, "Forbidden")
	validationErr := New(ErrValidation, "Validation error")
	conflictErr := New(ErrConflict, "Conflict")
	internalErr := New(ErrInternal, "Internal error")

	assert.True(t, IsNotFound(notFoundErr))
	assert.True(t, IsUnauthorized(unauthorizedErr))
	assert.True(t, IsForbidden(forbiddenErr))
	assert.True(t, IsValidationError(validationErr))
	assert.True(t, IsConflict(conflictErr))
	assert.True(t, IsInternalError(internalErr))
}

func TestToHTTPResponse(t *testing.T) {
	err := NewWithDetails(ErrNotFound, "Item not found", "The requested item does not exist")
	response := err.ToHTTPResponse()

	assert.Equal(t, ErrNotFound, response.Error)
	assert.Equal(t, "Item not found", response.Message)
	assert.Equal(t, "The requested item does not exist", response.Details)
}

func TestValidateRequired(t *testing.T) {
	// Test with empty string
	err := ValidateRequired("", "field")
	assert.NotNil(t, err)
	assert.Equal(t, ErrValidation, err.(*AppError).Code)

	// Test with non-empty string
	err = ValidateRequired("value", "field")
	assert.Nil(t, err)

	// Test with nil
	err = ValidateRequired(nil, "field")
	assert.NotNil(t, err)
	assert.Equal(t, ErrValidation, err.(*AppError).Code)

	// Test with empty slice
	err = ValidateRequired([]byte{}, "field")
	assert.NotNil(t, err)
	assert.Equal(t, ErrValidation, err.(*AppError).Code)
}

func TestValidateEmail(t *testing.T) {
	// Test with invalid email
	err := ValidateEmail("invalid-email")
	assert.NotNil(t, err)
	assert.Equal(t, ErrValidation, err.(*AppError).Code)

	// Test with valid email
	err = ValidateEmail("test@example.com")
	assert.Nil(t, err)
}

func TestValidateMinLength(t *testing.T) {
	// Test with string shorter than min length
	err := ValidateMinLength("ab", 5, "field")
	assert.NotNil(t, err)
	assert.Equal(t, ErrValidation, err.(*AppError).Code)

	// Test with string meeting min length
	err = ValidateMinLength("abcde", 5, "field")
	assert.Nil(t, err)
}

func TestValidateMaxLength(t *testing.T) {
	// Test with string longer than max length
	err := ValidateMaxLength("abcdef", 5, "field")
	assert.NotNil(t, err)
	assert.Equal(t, ErrValidation, err.(*AppError).Code)

	// Test with string meeting max length
	err = ValidateMaxLength("abcde", 5, "field")
	assert.Nil(t, err)
}

func TestMultiError(t *testing.T) {
	multiErr := NewMultiError()
	
	err1 := New(ErrNotFound, "Not found")
	err2 := New(ErrValidation, "Validation error")
	
	multiErr.Add(err1)
	multiErr.Add(err2)
	
	assert.True(t, multiErr.HasErrors())
	assert.Equal(t, 2, len(multiErr.Errors))
	assert.Equal(t, err1, multiErr.First())
	
	appErr := multiErr.AsAppError()
	assert.Equal(t, err1, appErr)
}

func TestCombineErrors(t *testing.T) {
	err1 := New(ErrNotFound, "Not found")
	err2 := New(ErrValidation, "Validation error")
	
	combined := CombineErrors(err1, err2, nil) // nil should be ignored
	assert.NotNil(t, combined)
	
	multiErr, ok := combined.(*MultiError)
	assert.True(t, ok)
	assert.Equal(t, 2, len(multiErr.Errors))
}

func TestIsEmpty(t *testing.T) {
	assert.True(t, IsEmpty(nil))
	
	err := New(ErrNotFound, "Not found")
	assert.False(t, IsEmpty(err))
	
	multiErr := NewMultiError()
	assert.True(t, IsEmpty(multiErr))
}