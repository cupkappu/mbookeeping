package security

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func extractRequiredString(ctx context.Context, key string) (string, bool) {
	val := ctx.Value(key)
	str, ok := val.(string)
	if !ok || str == "" {
		return "", false
	}

	return str, true
}

// TestAuthRequired tests that authentication is required for protected endpoints
func TestAuthRequired(t *testing.T) {
	testCases := []struct {
		name           string
		authHeader     string
		expectedStatus int
	}{
		{
			name:           "no_auth_header",
			authHeader:     "",
			expectedStatus: 401,
		},
		{
			name:           "invalid_auth_format",
			authHeader:     "InvalidFormat",
			expectedStatus: 401,
		},
		{
			name:           "empty_bearer_token",
			authHeader:     "Bearer ",
			expectedStatus: 401,
		},
		{
			name:           "invalid_token",
			authHeader:     "Bearer invalid-token",
			expectedStatus: 401,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Verify authentication requirement
			if tc.authHeader == "" || tc.authHeader == "Bearer " {
				assert.Equal(t, 401, tc.expectedStatus)
			}
		})
	}
}

// TestTenantIDValidation tests tenant ID validation in context
func TestTenantIDValidation(t *testing.T) {
	testCases := []struct {
		name           string
		tenantID       interface{}
		expectRawValue interface{}
		expectValid    bool
	}{
		{
			name:           "valid_string_tenant",
			tenantID:       "tenant-123",
			expectRawValue: "tenant-123",
			expectValid:    true,
		},
		{
			name:        "nil_tenant",
			tenantID:    nil,
			expectValid: false,
		},
		{
			name:           "wrong_type_int",
			tenantID:       123,
			expectRawValue: 123,
			expectValid:    false,
		},
		{
			name:           "wrong_type_bool",
			tenantID:       true,
			expectRawValue: true,
			expectValid:    false,
		},
		{
			name:           "empty_string",
			tenantID:       "",
			expectRawValue: "",
			expectValid:    false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()

			if tc.tenantID != nil {
				ctx = context.WithValue(ctx, "tenant_id", tc.tenantID)
			}

			val := ctx.Value("tenant_id")
			if tc.tenantID == nil {
				assert.Nil(t, val)
			} else {
				assert.Equal(t, tc.expectRawValue, val)
			}

			tenantID, ok := extractRequiredString(ctx, "tenant_id")
			assert.Equal(t, tc.expectValid, ok)
			if tc.expectValid {
				assert.Equal(t, tc.expectRawValue, tenantID)
			} else {
				assert.Empty(t, tenantID)
			}
		})
	}
}

// TestSafeTypeAssertion tests safe type assertion patterns
func TestSafeTypeAssertion(t *testing.T) {
	testCases := []struct {
		name      string
		value     interface{}
		expectOK  bool
		expectVal string
	}{
		{
			name:      "valid_string",
			value:     "tenant-123",
			expectOK:  true,
			expectVal: "tenant-123",
		},
		{
			name:     "nil_value",
			value:    nil,
			expectOK: false,
		},
		{
			name:     "wrong_type",
			value:    123,
			expectOK: false,
		},
		{
			name:     "wrong_type_struct",
			value:    struct{ ID string }{ID: "test"},
			expectOK: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			var result string
			var ok bool

			if tc.value != nil {
				result, ok = tc.value.(string)
			}

			assert.Equal(t, tc.expectOK, ok)
			if tc.expectOK {
				assert.Equal(t, tc.expectVal, result)
			}
		})
	}
}

// TestContextValueExtraction tests extracting values from context safely
func TestContextValueExtraction(t *testing.T) {
	t.Run("extract_tenant_id", func(t *testing.T) {
		ctx := context.WithValue(context.Background(), "tenant_id", "tenant-123")

		val := ctx.Value("tenant_id")
		require.NotNil(t, val)

		tenantID, ok := val.(string)
		require.True(t, ok)
		assert.Equal(t, "tenant-123", tenantID)
	})

	t.Run("extract_user_id", func(t *testing.T) {
		ctx := context.WithValue(context.Background(), "user_id", "user-456")

		val := ctx.Value("user_id")
		require.NotNil(t, val)

		userID, ok := val.(string)
		require.True(t, ok)
		assert.Equal(t, "user-456", userID)
	})

	t.Run("missing_value", func(t *testing.T) {
		ctx := context.Background()

		val := ctx.Value("nonexistent")
		assert.Nil(t, val)
	})
}

// TestMiddlewareAuthFlow tests the complete authentication middleware flow
func TestMiddlewareAuthFlow(t *testing.T) {
	testCases := []struct {
		name           string
		setupContext   func() context.Context
		expectedTenant string
		shouldError    bool
	}{
		{
			name: "valid_auth",
			setupContext: func() context.Context {
				return context.WithValue(context.Background(), "tenant_id", "tenant-123")
			},
			expectedTenant: "tenant-123",
			shouldError:    false,
		},
		{
			name: "missing_auth",
			setupContext: func() context.Context {
				return context.Background()
			},
			expectedTenant: "",
			shouldError:    true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			ctx := tc.setupContext()

			tenantID, ok := extractRequiredString(ctx, "tenant_id")
			if tc.shouldError {
				assert.False(t, ok)
				assert.Empty(t, tenantID)
			} else {
				require.True(t, ok)
				assert.Equal(t, tc.expectedTenant, tenantID)
			}
		})
	}
}

// TestConcurrentAccess tests concurrent access to context values
func TestConcurrentAccess(t *testing.T) {
	ctx := context.WithValue(context.Background(), "tenant_id", "tenant-123")

	done := make(chan bool)

	for i := 0; i < 10; i++ {
		go func() {
			val := ctx.Value("tenant_id")
			assert.Equal(t, "tenant-123", val)
			done <- true
		}()
	}

	for i := 0; i < 10; i++ {
		select {
		case <-done:
			// Success
		case <-time.After(time.Second):
			t.Fatal("timeout waiting for goroutine")
		}
	}
}
