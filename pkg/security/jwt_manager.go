package security

import (
	"context"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

// JWTManager handles JWT token operations with enhanced security
type JWTManager struct {
	secret          []byte
	accessTokenTTL  time.Duration
	refreshTokenTTL time.Duration
	issuer          string
	audience        string
	tokenStore      TokenStore
}

// JWTConfig holds JWT configuration
type JWTConfig struct {
	Secret          string
	AccessTokenTTL  time.Duration
	RefreshTokenTTL time.Duration
	Issuer          string
	Audience        string
}

// NewJWTManager creates a new JWT manager
func NewJWTManager(config JWTConfig, tokenStore TokenStore) (*JWTManager, error) {
	if len(config.Secret) < 32 {
		return nil, fmt.Errorf("JWT secret must be at least 32 characters")
	}

	if config.AccessTokenTTL == 0 {
		config.AccessTokenTTL = 24 * time.Hour
	}
	if config.RefreshTokenTTL == 0 {
		config.RefreshTokenTTL = 7 * 24 * time.Hour
	}
	if config.Issuer == "" {
		config.Issuer = "identity_service"
	}
	if config.Audience == "" {
		config.Audience = "accounting_services"
	}

	return &JWTManager{
		secret:          []byte(config.Secret),
		accessTokenTTL:  config.AccessTokenTTL,
		refreshTokenTTL: config.RefreshTokenTTL,
		issuer:          config.Issuer,
		audience:        config.Audience,
		tokenStore:      tokenStore,
	}, nil
}

// Claims represents custom JWT claims
type Claims struct {
	UserID   string   `json:"user_id"`
	TenantID string   `json:"tenant_id"`
	Email    string   `json:"email"`
	Roles    []string `json:"roles"`
	JTI      string   `json:"jti"`
	jwt.RegisteredClaims
}

// GenerateToken creates a new access token
func (m *JWTManager) GenerateToken(userID, tenantID, email string, roles []string) (string, error) {
	jti := uuid.New().String()
	now := time.Now()

	claims := Claims{
		UserID:   userID,
		TenantID: tenantID,
		Email:    email,
		Roles:    roles,
		JTI:      jti,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(m.accessTokenTTL)),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			Issuer:    m.issuer,
			Subject:   userID,
			Audience:  jwt.ClaimStrings{m.audience},
			ID:        jti,
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(m.secret)
}

// ValidateToken validates a token and returns its claims
func (m *JWTManager) ValidateToken(ctx context.Context, tokenString string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return m.secret, nil
	}, jwt.WithValidAudience(m.audience))

	if err != nil {
		return nil, fmt.Errorf("invalid token: %w", err)
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, fmt.Errorf("invalid token claims")
	}

	// Check revocation
	if m.tokenStore != nil {
		revoked, err := m.tokenStore.IsRevoked(ctx, claims.JTI)
		if err != nil {
			return nil, fmt.Errorf("failed to check token revocation: %w", err)
		}
		if revoked {
			return nil, fmt.Errorf("token has been revoked")
		}
	}

	return claims, nil
}

// RevokeToken revokes a token by its JTI
func (m *JWTManager) RevokeToken(ctx context.Context, jti string, expiry time.Duration) error {
	if m.tokenStore == nil {
		return fmt.Errorf("token store not configured")
	}
	return m.tokenStore.Revoke(ctx, jti, expiry)
}
