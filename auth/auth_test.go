package auth

import (
	"testing"
	"time"

	"github.com/md-shadhin-mia/gomed-shared/config"
	"github.com/md-shadhin-mia/gomed-shared/logger"
	"github.com/stretchr/testify/assert"
)

func TestHashPassword(t *testing.T) {
	auth := NewAuthenticator(&config.JWTConfig{}, nil)
	
	password := "testPassword123!"
	
	hash, err := auth.HashPassword(password)
	assert.NoError(t, err)
	assert.NotEmpty(t, hash)
	
	// Verify the hash works with the original password
	err = auth.ComparePassword(hash, password)
	assert.NoError(t, err)
	
	// Verify the hash rejects a wrong password
	err = auth.ComparePassword(hash, "wrongPassword")
	assert.Error(t, err)
}

func TestComparePassword(t *testing.T) {
	auth := NewAuthenticator(&config.JWTConfig{}, nil)
	
	password := "testPassword123!"
	hash, err := auth.HashPassword(password)
	assert.NoError(t, err)
	
	// Correct password should work
	err = auth.ComparePassword(hash, password)
	assert.NoError(t, err)
	
	// Wrong password should fail
	err = auth.ComparePassword(hash, "wrongPassword")
	assert.Error(t, err)
}

func TestGenerateTokens(t *testing.T) {
	jwtConfig := &config.JWTConfig{
		Secret:                  "test-secret-key",
		ExpirationHours:         1,
		RefreshSecret:           "test-refresh-secret-key",
		RefreshExpirationHours:  24,
	}
	
	auth := NewAuthenticator(jwtConfig, nil)
	
	roles := []string{"user", "admin"}
	tokenPair, err := auth.GenerateTokens("user123", "testuser", "test@example.com", roles)
	assert.NoError(t, err)
	assert.NotEmpty(t, tokenPair.AccessToken)
	assert.NotEmpty(t, tokenPair.RefreshToken)
	assert.Equal(t, "Bearer", tokenPair.TokenType)
	assert.Greater(t, tokenPair.ExpiresIn, time.Now().Unix())
}

func TestValidateToken(t *testing.T) {
	jwtConfig := &config.JWTConfig{
		Secret:                  "test-secret-key",
		ExpirationHours:         1,
		RefreshSecret:           "test-refresh-secret-key",
		RefreshExpirationHours:  24,
	}
	
	auth := NewAuthenticator(jwtConfig, nil)
	
	// Generate a token
	tokenPair, err := auth.GenerateTokens("user123", "testuser", "test@example.com", []string{"user"})
	assert.NoError(t, err)
	
	// Validate access token
	claims, err := auth.ValidateAccessToken(tokenPair.AccessToken)
	assert.NoError(t, err)
	assert.Equal(t, "user123", claims.UserID)
	assert.Equal(t, "testuser", claims.Username)
	assert.Equal(t, "test@example.com", claims.Email)
	assert.Contains(t, claims.Roles, "user")
	assert.Equal(t, AccessTokenType, claims.TokenType)
	
	// Validate refresh token
	claims, err = auth.ValidateRefreshToken(tokenPair.RefreshToken)
	assert.NoError(t, err)
	assert.Equal(t, RefreshTokenType, claims.TokenType)
	
	// Test invalid token
	_, err = auth.ValidateAccessToken("invalid.token.here")
	assert.Error(t, err)
}

func TestRefreshAccessToken(t *testing.T) {
	jwtConfig := &config.JWTConfig{
		Secret:                  "test-secret-key",
		ExpirationHours:         1,
		RefreshSecret:           "test-refresh-secret-key",
		RefreshExpirationHours:  24,
	}
	
	auth := NewAuthenticator(jwtConfig, nil)
	
	// Generate initial tokens
	initialTokens, err := auth.GenerateTokens("user123", "testuser", "test@example.com", []string{"user"})
	assert.NoError(t, err)
	
	// Refresh the access token using the refresh token
	newTokens, err := auth.RefreshAccessToken(initialTokens.RefreshToken)
	assert.NoError(t, err)
	assert.NotEmpty(t, newTokens.AccessToken)
	assert.NotEqual(t, initialTokens.AccessToken, newTokens.AccessToken) // New access token
	assert.NotEqual(t, initialTokens.RefreshToken, newTokens.RefreshToken) // New refresh token (rotation)
	
	// Validate the new access token
	newClaims, err := auth.ValidateAccessToken(newTokens.AccessToken)
	assert.NoError(t, err)
	assert.Equal(t, "user123", newClaims.UserID)
}

func TestAuthorizerHasRole(t *testing.T) {
	logger, err := logger.NewLogger("info", "json", "stdout")
	assert.NoError(t, err)
	
	authorizer := NewAuthorizer(logger)
	
	claims := &Claims{
		UserID:    "user123",
		Roles:     []string{"admin", "user"},
		TokenType: AccessTokenType,
	}
	
	// Test existing role
	assert.True(t, authorizer.HasRole(claims, "admin"))
	assert.True(t, authorizer.HasRole(claims, "user"))
	
	// Test non-existing role
	assert.False(t, authorizer.HasRole(claims, "guest"))
}

func TestAuthorizerHasAnyRole(t *testing.T) {
	logger, err := logger.NewLogger("info", "json", "stdout")
	assert.NoError(t, err)
	
	authorizer := NewAuthorizer(logger)
	
	claims := &Claims{
		UserID:    "user123",
		Roles:     []string{"user"},
		TokenType: AccessTokenType,
	}
	
	// Test with one matching role
	assert.True(t, authorizer.HasAnyRole(claims, []string{"admin", "user"}))
	
	// Test with no matching roles
	assert.False(t, authorizer.HasAnyRole(claims, []string{"admin", "guest"}))
}

func TestAuthorizerHasAllRoles(t *testing.T) {
	logger, err := logger.NewLogger("info", "json", "stdout")
	assert.NoError(t, err)
	
	authorizer := NewAuthorizer(logger)
	
	claims := &Claims{
		UserID:    "user123",
		Roles:     []string{"admin", "user"},
		TokenType: AccessTokenType,
	}
	
	// Test with all roles present
	assert.True(t, authorizer.HasAllRoles(claims, []string{"admin", "user"}))
	
	// Test with missing role
	assert.False(t, authorizer.HasAllRoles(claims, []string{"admin", "user", "guest"}))
}

func TestRequireRole(t *testing.T) {
	logger, err := logger.NewLogger("info", "json", "stdout")
	assert.NoError(t, err)
	
	authorizer := NewAuthorizer(logger)
	
	claims := &Claims{
		UserID:    "user123",
		Roles:     []string{"admin"},
		TokenType: AccessTokenType,
	}
	
	// Test with required role present
	err = authorizer.Authorize(claims, authorizer.RequireRole("admin"))
	assert.NoError(t, err)
	
	// Test with required role missing
	err = authorizer.Authorize(claims, authorizer.RequireRole("user"))
	assert.Error(t, err)
}

func TestRequireAnyRole(t *testing.T) {
	logger, err := logger.NewLogger("info", "json", "stdout")
	assert.NoError(t, err)
	
	authorizer := NewAuthorizer(logger)
	
	claims := &Claims{
		UserID:    "user123",
		Roles:     []string{"user"},
		TokenType: AccessTokenType,
	}
	
	// Test with one required role present
	err = authorizer.Authorize(claims, authorizer.RequireAnyRole([]string{"admin", "user"}))
	assert.NoError(t, err)
	
	// Test with no required roles present
	err = authorizer.Authorize(claims, authorizer.RequireAnyRole([]string{"admin", "guest"}))
	assert.Error(t, err)
}

func TestRequireAllRoles(t *testing.T) {
	logger, err := logger.NewLogger("info", "json", "stdout")
	assert.NoError(t, err)
	
	authorizer := NewAuthorizer(logger)
	
	claims := &Claims{
		UserID:    "user123",
		Roles:     []string{"admin", "user"},
		TokenType: AccessTokenType,
	}
	
	// Test with all required roles present
	err = authorizer.Authorize(claims, authorizer.RequireAllRoles([]string{"admin", "user"}))
	assert.NoError(t, err)
	
	// Test with missing required role
	err = authorizer.Authorize(claims, authorizer.RequireAllRoles([]string{"admin", "user", "guest"}))
	assert.Error(t, err)
}

func TestBasicAuth(t *testing.T) {
	logger, err := logger.NewLogger("info", "json", "stdout")
	assert.NoError(t, err)
	
	// Create a password hash for testing
	auth := NewAuthenticator(&config.JWTConfig{}, nil)
	passwordHash, err := auth.HashPassword("correctPassword")
	assert.NoError(t, err)
	
	users := map[string]string{
		"testuser": passwordHash,
	}
	
	basicAuth := NewBasicAuth(users, logger)
	
	// Test correct credentials
	err = basicAuth.Authenticate("testuser", "correctPassword")
	assert.NoError(t, err)
	
	// Test incorrect password
	err = basicAuth.Authenticate("testuser", "wrongPassword")
	assert.Error(t, err)
	
	// Test non-existent user
	err = basicAuth.Authenticate("nonexistent", "anyPassword")
	assert.Error(t, err)
}

func TestConstantTimeCompare(t *testing.T) {
	// Test equal strings
	result := ConstantTimeCompare("same", "same")
	assert.True(t, result)
	
	// Test different strings
	result = ConstantTimeCompare("different", "strings")
	assert.False(t, result)
	
	// Test one empty string
	result = ConstantTimeCompare("", "nonempty")
	assert.False(t, result)
	
	// Test both empty strings
	result = ConstantTimeCompare("", "")
	assert.True(t, result)
}

func TestGenerateSecureToken(t *testing.T) {
	// Test normal token generation
	token, err := GenerateSecureToken(16)
	assert.NoError(t, err)
	assert.Len(t, token, 16)
	
	// Test longer token
	token, err = GenerateSecureToken(32)
	assert.NoError(t, err)
	assert.Len(t, token, 32)
	
	// Test zero length (should error)
	_, err = GenerateSecureToken(0)
	assert.Error(t, err)
	
	// Test negative length (should error)
	_, err = GenerateSecureToken(-5)
	assert.Error(t, err)
}

func TestIsPasswordStrong(t *testing.T) {
	// Test strong password
	err := IsPasswordStrong("Str0ng!Pass", 8)
	assert.NoError(t, err)
	
	// Test weak password - too short
	err = IsPasswordStrong("Weak1!", 12)
	assert.Error(t, err)
	
	// Test weak password - no uppercase
	err = IsPasswordStrong("weak1!pass", 8)
	assert.Error(t, err)
	
	// Test weak password - no lowercase
	err = IsPasswordStrong("WEAK1!PASS", 8)
	assert.Error(t, err)
	
	// Test weak password - no digit
	err = IsPasswordStrong("Weak!Pass", 8)
	assert.Error(t, err)
	
	// Test weak password - no special character
	err = IsPasswordStrong("Weak1Pass", 8)
	assert.Error(t, err)
	
	// Test strong password that meets all requirements
	err = IsPasswordStrong("Str0ng!P@ssw0rd", 8)
	assert.NoError(t, err)
}

func TestValidateExpiredToken(t *testing.T) {
	jwtConfig := &config.JWTConfig{
		Secret:                  "test-secret-key",
		ExpirationHours:         -1, // Expired token
		RefreshSecret:           "test-refresh-secret-key",
		RefreshExpirationHours:  24,
	}
	
	auth := NewAuthenticator(jwtConfig, nil)
	
	// Generate an expired token
	tokenPair, err := auth.GenerateTokens("user123", "testuser", "test@example.com", []string{"user"})
	assert.NoError(t, err)
	
	// Try to validate the expired access token
	_, err = auth.ValidateAccessToken(tokenPair.AccessToken)
	assert.Error(t, err)
	// Note: This test might not work as expected since we're creating an expired token
	// In a real scenario, we'd need to mock time or use a different approach
}

func TestTokenTypeMismatch(t *testing.T) {
	jwtConfig := &config.JWTConfig{
		Secret:                  "test-secret-key",
		ExpirationHours:         1,
		RefreshSecret:           "test-refresh-secret-key",
		RefreshExpirationHours:  24,
	}
	
	auth := NewAuthenticator(jwtConfig, nil)
	
	// Generate a refresh token
	refreshTokenPair, err := auth.GenerateTokens("user123", "testuser", "test@example.com", []string{"user"})
	assert.NoError(t, err)
	
	// Try to validate the refresh token as an access token (should fail)
	_, err = auth.ValidateAccessToken(refreshTokenPair.RefreshToken)
	assert.Error(t, err)
}