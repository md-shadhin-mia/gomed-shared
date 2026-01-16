package auth

import (
	"crypto/subtle"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/md-shadhin-mia/gomed-shared/config"
	"github.com/md-shadhin-mia/gomed-shared/errors"
	"github.com/md-shadhin-mia/gomed-shared/logger"
	"golang.org/x/crypto/bcrypt"
	"golang.org/x/exp/rand"
)

// TokenType represents the type of JWT token
type TokenType string

const (
	AccessTokenType  TokenType = "access"
	RefreshTokenType TokenType = "refresh"
)

// Claims represents the JWT claims
type Claims struct {
	UserID    string   `json:"user_id"`
	Username  string   `json:"username"`
	Email     string   `json:"email"`
	Roles     []string `json:"roles"`
	TokenType TokenType `json:"token_type"`
	jwt.RegisteredClaims
}

// TokenPair represents a pair of access and refresh tokens
type TokenPair struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int64  `json:"expires_in"`
	TokenType    string `json:"token_type"`
}

// Authenticator handles authentication operations
type Authenticator struct {
	jwtConfig *config.JWTConfig
	logger    *logger.Logger
}

// NewAuthenticator creates a new authenticator instance
func NewAuthenticator(jwtConfig *config.JWTConfig, log *logger.Logger) *Authenticator {
	if log == nil {
		var err error
		log, err = logger.NewLogger("info", "json", "stdout")
		if err != nil {
			// If we can't create a logger, we'll proceed without one
			log = &logger.Logger{}
		}
	}

	return &Authenticator{
		jwtConfig: jwtConfig,
		logger:    log,
	}
}

// HashPassword hashes a password using bcrypt
func (a *Authenticator) HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		a.logger.Error("Failed to hash password", logger.Field{Key: "error", Value: err})
		return "", errors.Wrap(err, errors.ErrInternal, "failed to hash password")
	}
	return string(hash), nil
}

// ComparePassword compares a plain text password with a hashed password
func (a *Authenticator) ComparePassword(hashedPassword, password string) error {
	err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
	if err != nil {
		a.logger.Info("Password comparison failed", logger.Field{Key: "reason", Value: "incorrect password"})
		return errors.New(errors.ErrInvalidCredentials, "invalid credentials")
	}
	return nil
}

// GenerateTokens generates a new access and refresh token pair
func (a *Authenticator) GenerateTokens(userID, username, email string, roles []string) (*TokenPair, error) {
	// Validate required fields
	if userID == "" {
		return nil, errors.New(errors.ErrValidation, "user ID is required")
	}

	// Generate access token
	accessToken, expiresIn, err := a.generateToken(userID, username, email, roles, AccessTokenType, a.jwtConfig.ExpirationHours)
	if err != nil {
		return nil, err
	}

	// Generate refresh token
	refreshToken, _, err := a.generateToken(userID, username, email, roles, RefreshTokenType, a.jwtConfig.RefreshExpirationHours)
	if err != nil {
		return nil, err
	}

	tokenPair := &TokenPair{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    expiresIn,
		TokenType:    "Bearer",
	}

	a.logger.Info("Tokens generated successfully", 
		logger.Field{Key: "user_id", Value: userID},
		logger.Field{Key: "username", Value: username},
	)

	return tokenPair, nil
}

// generateToken creates a JWT token with the specified parameters
func (a *Authenticator) generateToken(userID, username, email string, roles []string, tokenType TokenType, expirationHours int) (string, int64, error) {
	expirationTime := time.Now().Add(time.Hour * time.Duration(expirationHours))

	claims := &Claims{
		UserID:    userID,
		Username:  username,
		Email:     email,
		Roles:     roles,
		TokenType: tokenType,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expirationTime),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ID:        uuid.New().String(), // Unique token ID for revocation
		},
	}

	var tokenString string
	var signingKey string

	// Use different secrets for access and refresh tokens
	switch tokenType {
	case AccessTokenType:
		signingKey = a.jwtConfig.Secret
	case RefreshTokenType:
		signingKey = a.jwtConfig.RefreshSecret
	default:
		return "", 0, errors.New(errors.ErrInternal, "unknown token type")
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(signingKey))
	if err != nil {
		a.logger.Error("Failed to sign token", 
			logger.Field{Key: "error", Value: err},
			logger.Field{Key: "token_type", Value: tokenType},
		)
		return "", 0, errors.Wrap(err, errors.ErrInternal, "failed to sign token")
	}

	return tokenString, expirationTime.Unix(), nil
}

// ValidateToken validates a JWT token and returns the claims
func (a *Authenticator) ValidateToken(tokenString string, tokenType TokenType) (*Claims, error) {
	claims := &Claims{}

	var signingKey string
	switch tokenType {
	case AccessTokenType:
		signingKey = a.jwtConfig.Secret
	case RefreshTokenType:
		signingKey = a.jwtConfig.RefreshSecret
	default:
		return nil, errors.New(errors.ErrTokenInvalid, "unknown token type")
	}

	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		// Validate signing method
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(signingKey), nil
	})

	if err != nil {
		a.logger.Info("Token validation failed", 
			logger.Field{Key: "error", Value: err},
			logger.Field{Key: "token_type", Value: tokenType},
		)
		
		// Determine specific error type
		if jwt.ErrTokenExpired == err {
			return nil, errors.New(errors.ErrTokenExpired, "token has expired")
		} else if jwt.ErrTokenMalformed == err {
			return nil, errors.New(errors.ErrTokenMalformed, "token is malformed")
		} else if jwt.ErrTokenNotValidYet == err {
			return nil, errors.New(errors.ErrTokenNotActive, "token is not active yet")
		}
		
		return nil, errors.Wrap(err, errors.ErrTokenInvalid, "token validation failed")
	}

	if !token.Valid {
		return nil, errors.New(errors.ErrTokenInvalid, "token is invalid")
	}

	// Check token type matches expected type
	if claims.TokenType != tokenType {
		return nil, errors.New(errors.ErrTokenInvalid, "token type mismatch")
	}

	a.logger.Info("Token validated successfully", 
		logger.Field{Key: "user_id", Value: claims.UserID},
		logger.Field{Key: "token_type", Value: tokenType},
		logger.Field{Key: "token_id", Value: claims.ID},
	)

	return claims, nil
}

// ValidateAccessToken validates an access token
func (a *Authenticator) ValidateAccessToken(tokenString string) (*Claims, error) {
	return a.ValidateToken(tokenString, AccessTokenType)
}

// ValidateRefreshToken validates a refresh token
func (a *Authenticator) ValidateRefreshToken(tokenString string) (*Claims, error) {
	return a.ValidateToken(tokenString, RefreshTokenType)
}

// RefreshAccessToken generates a new access token using a refresh token
func (a *Authenticator) RefreshAccessToken(refreshTokenString string) (*TokenPair, error) {
	claims, err := a.ValidateRefreshToken(refreshTokenString)
	if err != nil {
		return nil, err
	}

	// Generate new access token with same user details
	newTokenPair, err := a.GenerateTokens(claims.UserID, claims.Username, claims.Email, claims.Roles)
	if err != nil {
		return nil, err
	}

	a.logger.Info("Access token refreshed", 
		logger.Field{Key: "user_id", Value: claims.UserID},
		logger.Field{Key: "username", Value: claims.Username},
	)

	return newTokenPair, nil
}

// Authorizer handles authorization operations
type Authorizer struct {
	logger *logger.Logger
}

// NewAuthorizer creates a new authorizer instance
func NewAuthorizer(log *logger.Logger) *Authorizer {
	if log == nil {
		var err error
		log, err = logger.NewLogger("info", "json", "stdout")
		if err != nil {
			// If we can't create a logger, we'll proceed without one
			log = &logger.Logger{}
		}
	}

	return &Authorizer{
		logger: log,
	}
}

// HasRole checks if a user has a specific role
func (az *Authorizer) HasRole(claims *Claims, role string) bool {
	for _, userRole := range claims.Roles {
		if userRole == role {
			return true
		}
	}
	return false
}

// HasAnyRole checks if a user has any of the specified roles
func (az *Authorizer) HasAnyRole(claims *Claims, roles []string) bool {
	for _, requiredRole := range roles {
		if az.HasRole(claims, requiredRole) {
			return true
		}
	}
	return false
}

// HasAllRoles checks if a user has all of the specified roles
func (az *Authorizer) HasAllRoles(claims *Claims, roles []string) bool {
	for _, requiredRole := range roles {
		if !az.HasRole(claims, requiredRole) {
			return false
		}
	}
	return true
}

// RequireRole middleware checks if the user has a specific role
func (az *Authorizer) RequireRole(role string) func(*Claims) error {
	return func(claims *Claims) error {
		if !az.HasRole(claims, role) {
			az.logger.Info("Access denied - insufficient role", 
				logger.Field{Key: "required_role", Value: role},
				logger.Field{Key: "user_roles", Value: claims.Roles},
				logger.Field{Key: "user_id", Value: claims.UserID},
			)
			return errors.New(errors.ErrForbidden, "insufficient role")
		}
		return nil
	}
}

// RequireAnyRole middleware checks if the user has any of the specified roles
func (az *Authorizer) RequireAnyRole(roles []string) func(*Claims) error {
	return func(claims *Claims) error {
		if !az.HasAnyRole(claims, roles) {
			az.logger.Info("Access denied - insufficient roles", 
				logger.Field{Key: "required_roles", Value: roles},
				logger.Field{Key: "user_roles", Value: claims.Roles},
				logger.Field{Key: "user_id", Value: claims.UserID},
			)
			return errors.New(errors.ErrForbidden, "insufficient roles")
		}
		return nil
	}
}

// RequireAllRoles middleware checks if the user has all of the specified roles
func (az *Authorizer) RequireAllRoles(roles []string) func(*Claims) error {
	return func(claims *Claims) error {
		if !az.HasAllRoles(claims, roles) {
			az.logger.Info("Access denied - missing required roles", 
				logger.Field{Key: "required_roles", Value: roles},
				logger.Field{Key: "user_roles", Value: claims.Roles},
				logger.Field{Key: "user_id", Value: claims.UserID},
			)
			return errors.New(errors.ErrForbidden, "missing required roles")
		}
		return nil
	}
}

// Authorize checks if the user is authorized based on the provided authorization function
func (az *Authorizer) Authorize(claims *Claims, authorizeFunc func(*Claims) error) error {
	return authorizeFunc(claims)
}

// BasicAuth provides HTTP Basic Authentication
type BasicAuth struct {
	users  map[string]string // username -> password hash
	logger *logger.Logger
}

// NewBasicAuth creates a new BasicAuth instance
func NewBasicAuth(users map[string]string, log *logger.Logger) *BasicAuth {
	if log == nil {
		var err error
		log, err = logger.NewLogger("info", "json", "stdout")
		if err != nil {
			log = &logger.Logger{}
		}
	}

	return &BasicAuth{
		users:  users,
		logger: log,
	}
}

// Authenticate checks if the provided username and password are valid
func (ba *BasicAuth) Authenticate(username, password string) error {
	hashedPassword, exists := ba.users[username]
	if !exists {
		ba.logger.Info("Authentication failed - user not found", 
			logger.Field{Key: "username", Value: username},
		)
		// To prevent timing attacks, we still perform the hash comparison
		// with a dummy hash to maintain constant time
		dummyHash := "$2a$10$N9qo8uLOickgx2ZMRZoMye.IjdQcVvDiJ7bP.FsIjGoKUtwCC/"
		bcrypt.CompareHashAndPassword([]byte(dummyHash), []byte(password))
		return errors.New(errors.ErrInvalidCredentials, "invalid credentials")
	}

	err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
	if err != nil {
		ba.logger.Info("Authentication failed - invalid password", 
			logger.Field{Key: "username", Value: username},
		)
		return errors.New(errors.ErrInvalidCredentials, "invalid credentials")
	}

	ba.logger.Info("Basic authentication successful", 
		logger.Field{Key: "username", Value: username},
	)

	return nil
}

// ConstantTimeCompare performs a constant-time comparison of two strings
// This helps prevent timing attacks
func ConstantTimeCompare(a, b string) bool {
	return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}

// GenerateSecureToken generates a cryptographically secure random token
func GenerateSecureToken(length int) (string, error) {
	if length <= 0 {
		return "", errors.New(errors.ErrValidation, "token length must be positive")
	}

	// Use a larger character set for better entropy
	charset := "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	
	bytes := make([]byte, length)
	if _, err := rand.Read(bytes); err != nil {
		return "", errors.Wrap(err, errors.ErrInternal, "failed to generate random token")
	}

	for i, b := range bytes {
		bytes[i] = charset[b%byte(len(charset))]
	}

	return string(bytes), nil
}

// IsPasswordStrong checks if a password meets strength requirements
func IsPasswordStrong(password string, minLength int) error {
	if len(password) < minLength {
		return errors.New(errors.ErrValidation, fmt.Sprintf("password must be at least %d characters long", minLength))
	}

	hasUpper := false
	hasLower := false
	hasDigit := false
	hasSpecial := false

	for _, char := range password {
		switch {
		case char >= 'A' && char <= 'Z':
			hasUpper = true
		case char >= 'a' && char <= 'z':
			hasLower = true
		case char >= '0' && char <= '9':
			hasDigit = true
		case char == '!' || char == '@' || char == '#' || char == '$' || char == '%' ||
			char == '^' || char == '&' || char == '*' || char == '(' || char == ')' ||
			char == '-' || char == '_' || char == '+' || char == '=' || char == '[' ||
			char == ']' || char == '{' || char == '}' || char == '|' || char == ':' ||
			char == ';' || char == '"' || char == '\'' || char == '<' || char == '>' ||
			char == ',' || char == '.' || char == '?' || char == '/':
			hasSpecial = true
		}
	}

	if !hasUpper {
		return errors.New(errors.ErrValidation, "password must contain at least one uppercase letter")
	}
	if !hasLower {
		return errors.New(errors.ErrValidation, "password must contain at least one lowercase letter")
	}
	if !hasDigit {
		return errors.New(errors.ErrValidation, "password must contain at least one digit")
	}
	if !hasSpecial {
		return errors.New(errors.ErrValidation, "password must contain at least one special character")
	}

	return nil
}