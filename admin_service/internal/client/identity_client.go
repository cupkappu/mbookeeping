package client

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"time"
)

// IdentityClaims represents the claims returned by identity_service
type IdentityClaims struct {
	UserID   string `json:"user_id"`
	TenantID string `json:"tenant_id"`
	Email    string `json:"email"`
	RoleID   string `json:"role_id,omitempty"`
}

// IdentityClient provides HTTP client for identity_service
type IdentityClient struct {
	baseURL string
	client  *http.Client
}

// TokenValidationResponse represents the response from /api/v1/auth/validate
type TokenValidationResponse struct {
	Valid  bool           `json:"valid"`
	Error  string         `json:"error,omitempty"`
	Claims IdentityClaims `json:"claims,omitempty"`
}

// NewIdentityClient creates a new identity_service client
func NewIdentityClient(baseURL string) *IdentityClient {
	return &IdentityClient{
		baseURL: baseURL,
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// ValidateToken validates a JWT token by calling identity_service
func (c *IdentityClient) ValidateToken(ctx context.Context, token string) (*IdentityClaims, error) {
	reqBody := map[string]string{"token": token}
	body, err := json.Marshal(reqBody)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/api/v1/auth/validate", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, ErrIdentityServiceUnavailable
	}

	var result TokenValidationResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	if !result.Valid {
		return nil, ErrInvalidToken
	}

	return &IdentityClaims{
		UserID:   result.Claims.UserID,
		TenantID: result.Claims.TenantID,
		Email:    result.Claims.Email,
		RoleID:   result.Claims.RoleID,
	}, nil
}

// Health checks if identity_service is available
func (c *IdentityClient) Health(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/health", nil)
	if err != nil {
		return err
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return ErrIdentityServiceUnavailable
	}

	return nil
}

// Custom errors
var (
	ErrIdentityServiceUnavailable = &IdentityError{Message: "identity service unavailable"}
	ErrInvalidToken               = &IdentityError{Message: "invalid token"}
)

// IdentityError represents an error from identity service operations
type IdentityError struct {
	Message string
}

func (e *IdentityError) Error() string {
	return e.Message
}
