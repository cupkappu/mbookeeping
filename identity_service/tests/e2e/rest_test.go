//go:build e2e

package e2e

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const baseURL = "http://localhost:8082"

func uniqueEmail(prefix string) string {
	return fmt.Sprintf("%s+%d@example.com", prefix, time.Now().UnixNano())
}

func TestREST_Register(t *testing.T) {
	email := uniqueEmail("rest-test")
	password := "testpassword123"
	tenantName := "REST Test Tenant"

	body := map[string]string{
		"email":       email,
		"password":    password,
		"tenant_name": tenantName,
	}
	jsonBody, _ := json.Marshal(body)

	resp, err := http.Post(baseURL+"/api/v1/auth/register", "application/json", bytes.NewBuffer(jsonBody))
	require.NoError(t, err)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)

	var result map[string]interface{}
	err = json.NewDecoder(resp.Body).Decode(&result)
	require.NoError(t, err)

	user := result["user"].(map[string]interface{})
	assert.Equal(t, email, user["email"])
	assert.Equal(t, "ACTIVE", user["status"])
	assert.NotEmpty(t, result["token"])
}

func TestREST_Register_ValidationError(t *testing.T) {
	body := map[string]string{
		"email":    "",
		"password": "",
	}
	jsonBody, _ := json.Marshal(body)

	resp, err := http.Post(baseURL+"/api/v1/auth/register", "application/json", bytes.NewBuffer(jsonBody))
	require.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestREST_Login(t *testing.T) {
	// First register
	email := uniqueEmail("rest-login")
	password := "testpassword123"

	registerBody := map[string]string{
		"email":    email,
		"password": password,
	}
	jsonBody, _ := json.Marshal(registerBody)

	_, err := http.Post(baseURL+"/api/v1/auth/register", "application/json", bytes.NewBuffer(jsonBody))
	require.NoError(t, err)

	// Then login
	loginBody := map[string]string{
		"email":    email,
		"password": password,
	}
	jsonBody, _ = json.Marshal(loginBody)

	resp, err := http.Post(baseURL+"/api/v1/auth/login", "application/json", bytes.NewBuffer(jsonBody))
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var result map[string]interface{}
	err = json.NewDecoder(resp.Body).Decode(&result)
	require.NoError(t, err)

	assert.NotEmpty(t, result["token"])
	user := result["user"].(map[string]interface{})
	assert.Equal(t, email, user["email"])
}

func TestREST_Login_InvalidCredentials(t *testing.T) {
	body := map[string]string{
		"email":    "nonexistent@example.com",
		"password": "wrongpassword",
	}
	jsonBody, _ := json.Marshal(body)

	resp, err := http.Post(baseURL+"/api/v1/auth/login", "application/json", bytes.NewBuffer(jsonBody))
	require.NoError(t, err)
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
}

func TestREST_Me(t *testing.T) {
	// Register and get token
	email := uniqueEmail("rest-me")
	password := "testpassword123"

	registerBody := map[string]string{
		"email":    email,
		"password": password,
	}
	jsonBody, _ := json.Marshal(registerBody)

	registerResp, err := http.Post(baseURL+"/api/v1/auth/register", "application/json", bytes.NewBuffer(jsonBody))
	require.NoError(t, err)

	var registerResult map[string]interface{}
	json.NewDecoder(registerResp.Body).Decode(&registerResult)
	token := registerResult["token"].(string)

	// Call /me endpoint
	req, _ := http.NewRequest("GET", baseURL+"/api/v1/auth/me", nil)
	req.Header.Set("Authorization", "Bearer "+token)

	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Do(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var result map[string]interface{}
	err = json.NewDecoder(resp.Body).Decode(&result)
	require.NoError(t, err)

	assert.Equal(t, email, result["email"])
}

func TestREST_Me_NoToken(t *testing.T) {
	req, _ := http.NewRequest("GET", baseURL+"/api/v1/auth/me", nil)

	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Do(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
}

func TestREST_Me_InvalidToken(t *testing.T) {
	req, _ := http.NewRequest("GET", baseURL+"/api/v1/auth/me", nil)
	req.Header.Set("Authorization", "Bearer invalid-token")

	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Do(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
}

func TestREST_ValidateToken(t *testing.T) {
	// Register and get token
	email := uniqueEmail("rest-validate")
	password := "testpassword123"

	registerBody := map[string]string{
		"email":    email,
		"password": password,
	}
	jsonBody, _ := json.Marshal(registerBody)

	registerResp, err := http.Post(baseURL+"/api/v1/auth/register", "application/json", bytes.NewBuffer(jsonBody))
	require.NoError(t, err)

	var registerResult map[string]interface{}
	json.NewDecoder(registerResp.Body).Decode(&registerResult)
	token := registerResult["token"].(string)

	// Validate the token
	validateBody := map[string]string{
		"token": token,
	}
	jsonBody, _ = json.Marshal(validateBody)

	resp, err := http.Post(baseURL+"/api/v1/auth/validate", "application/json", bytes.NewBuffer(jsonBody))
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var result map[string]interface{}
	err = json.NewDecoder(resp.Body).Decode(&result)
	require.NoError(t, err)

	assert.Equal(t, true, result["valid"])
	claims := result["claims"].(map[string]interface{})
	assert.NotEmpty(t, claims["user_id"])
}

func TestREST_ValidateToken_Invalid(t *testing.T) {
	body := map[string]string{
		"token": "invalid-token",
	}
	jsonBody, _ := json.Marshal(body)

	resp, err := http.Post(baseURL+"/api/v1/auth/validate", "application/json", bytes.NewBuffer(jsonBody))
	require.NoError(t, err)

	var result map[string]interface{}
	err = json.NewDecoder(resp.Body).Decode(&result)
	require.NoError(t, err)

	assert.Equal(t, false, result["valid"])
}

func TestREST_Health(t *testing.T) {
	resp, err := http.Get(baseURL + "/health")
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var result map[string]string
	err = json.NewDecoder(resp.Body).Decode(&result)
	require.NoError(t, err)
	assert.Equal(t, "healthy", result["status"])
}
