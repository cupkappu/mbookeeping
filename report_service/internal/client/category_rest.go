package client

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

// CategoryRESTClient is a REST client for the category service
type CategoryRESTClient struct {
	baseURL string
	client  *http.Client
	logger  *zap.Logger
}

// NewCategoryRESTClient creates a new REST client for category service
func NewCategoryRESTClient(baseURL string, logger *zap.Logger) (*CategoryRESTClient, error) {
	return &CategoryRESTClient{
		baseURL: baseURL,
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
		logger: logger,
	}, nil
}

// CategoryResponse represents a category response from the category service
type CategoryResponse struct {
	ID        string  `json:"id"`
	Name      string  `json:"name"`
	Type      string  `json:"type"`
	ParentID  *string `json:"parent_id,omitempty"`
	Icon      string  `json:"icon,omitempty"`
	CreatedAt string  `json:"created_at"`
	UpdatedAt string  `json:"updated_at"`
}

// GetCategories retrieves all categories for a tenant
func (c *CategoryRESTClient) GetCategories(ctx context.Context, tenantID uuid.UUID) ([]*CategoryInfo, error) {
	url := fmt.Sprintf("%s/api/v1/categories", c.baseURL)

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Forward the original bearer token for downstream auth.
	if token := ctx.Value("auth_token"); token != nil {
		if raw, ok := token.(string); ok && raw != "" {
			req.Header.Set("Authorization", "Bearer "+raw)
		}
	}
	// Add headers from context if available
	if userID := ctx.Value("user_id"); userID != nil {
		if uid, ok := userID.(uuid.UUID); ok {
			req.Header.Set("X-User-ID", uid.String())
		}
	}
	req.Header.Set("X-Tenant-ID", tenantID.String())
	req.Header.Set("Accept", "application/json")

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	var categories []CategoryResponse
	if err := json.NewDecoder(resp.Body).Decode(&categories); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	var result []*CategoryInfo
	for _, cat := range categories {
		info, err := c.convertCategory(&cat)
		if err != nil {
			c.logger.Warn("failed to convert category", zap.Error(err))
			continue
		}
		result = append(result, info)
	}

	return result, nil
}

// GetCategory retrieves a specific category by ID
func (c *CategoryRESTClient) GetCategory(ctx context.Context, tenantID, categoryID uuid.UUID) (*CategoryInfo, error) {
	url := fmt.Sprintf("%s/api/v1/categories/%s", c.baseURL, categoryID.String())

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Forward the original bearer token for downstream auth.
	if token := ctx.Value("auth_token"); token != nil {
		if raw, ok := token.(string); ok && raw != "" {
			req.Header.Set("Authorization", "Bearer "+raw)
		}
	}
	// Add headers from context if available
	if userID := ctx.Value("user_id"); userID != nil {
		if uid, ok := userID.(uuid.UUID); ok {
			req.Header.Set("X-User-ID", uid.String())
		}
	}
	req.Header.Set("X-Tenant-ID", tenantID.String())
	req.Header.Set("Accept", "application/json")

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	var cat CategoryResponse
	if err := json.NewDecoder(resp.Body).Decode(&cat); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return c.convertCategory(&cat)
}

// convertCategory converts a CategoryResponse to CategoryInfo
func (c *CategoryRESTClient) convertCategory(cat *CategoryResponse) (*CategoryInfo, error) {
	id, err := uuid.Parse(cat.ID)
	if err != nil {
		return nil, fmt.Errorf("invalid category ID: %w", err)
	}

	info := &CategoryInfo{
		ID:   id,
		Name: cat.Name,
		Type: cat.Type,
	}

	if cat.ParentID != nil && *cat.ParentID != "" {
		parentID, err := uuid.Parse(*cat.ParentID)
		if err != nil {
			return nil, fmt.Errorf("invalid parent ID: %w", err)
		}
		info.ParentID = &parentID
	}

	return info, nil
}
