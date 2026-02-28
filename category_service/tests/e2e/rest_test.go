//go:build e2e

package e2e

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/mbookeeping/category_service/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const categoryBaseURL = "http://localhost:8080"

func uniqueName(prefix string) string {
	return fmt.Sprintf("%s-%d", prefix, time.Now().UnixNano())
}

func TestCategory_CRUD(t *testing.T) {
	tenantID := uuid.New()
	userID := uuid.New()

	t.Run("create expense category", func(t *testing.T) {
		body := map[string]interface{}{
			"name": uniqueName("Food"),
			"type": "EXPENSE",
			"icon": "food",
		}
		jsonBody, _ := json.Marshal(body)

			token, err := testutil.GenerateTestToken(userID, tenantID)
		require.NoError(t, err)

		req, _ := http.NewRequest("POST", categoryBaseURL+"/api/v1/categories", bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+token)

		client := &http.Client{Timeout: 10 * time.Second}
		resp, err := client.Do(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusCreated, resp.StatusCode)

		var result map[string]interface{}
		err = json.NewDecoder(resp.Body).Decode(&result)
		require.NoError(t, err)

		assert.NotEmpty(t, result["id"])
		assert.Contains(t, result["name"], "Food")
		assert.Equal(t, "EXPENSE", result["type"])
	})

	t.Run("create income category", func(t *testing.T) {
		body := map[string]interface{}{
			"name": uniqueName("Salary"),
			"type": "INCOME",
		}
		jsonBody, _ := json.Marshal(body)

			token, err := testutil.GenerateTestToken(userID, tenantID)
		require.NoError(t, err)

		req, _ := http.NewRequest("POST", categoryBaseURL+"/api/v1/categories", bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+token)

		client := &http.Client{Timeout: 10 * time.Second}
		resp, err := client.Do(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusCreated, resp.StatusCode)
	})

	t.Run("list categories", func(t *testing.T) {
		token, err := testutil.GenerateTestToken(userID, tenantID)
		require.NoError(t, err)

		req, _ := http.NewRequest("GET", categoryBaseURL+"/api/v1/categories", nil)
		req.Header.Set("Authorization", "Bearer "+token)

		client := &http.Client{Timeout: 10 * time.Second}
		resp, err := client.Do(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var result []map[string]interface{}
		err = json.NewDecoder(resp.Body).Decode(&result)
		require.NoError(t, err)
		assert.GreaterOrEqual(t, len(result), 2)
	})

	t.Run("get category by ID", func(t *testing.T) {
		// First create a category
		body := map[string]interface{}{
			"name": uniqueName("Transport"),
			"type": "EXPENSE",
		}
		jsonBody, _ := json.Marshal(body)

			token, err := testutil.GenerateTestToken(userID, tenantID)
		require.NoError(t, err)

		req, _ := http.NewRequest("POST", categoryBaseURL+"/api/v1/categories", bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+token)

		client := &http.Client{Timeout: 10 * time.Second}
		resp, err := client.Do(req)
		require.NoError(t, err)

		var created map[string]interface{}
		json.NewDecoder(resp.Body).Decode(&created)
		categoryID := created["id"].(string)

		// Then get it
		req, _ = http.NewRequest("GET", categoryBaseURL+"/api/v1/categories/"+categoryID, nil)
		req.Header.Set("Authorization", "Bearer "+token)

		resp, err = client.Do(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var result map[string]interface{}
		json.NewDecoder(resp.Body).Decode(&result)
		assert.Equal(t, categoryID, result["id"])
	})

	t.Run("update category", func(t *testing.T) {
		// First create
		body := map[string]interface{}{
			"name": uniqueName("Shopping"),
			"type": "EXPENSE",
		}
		jsonBody, _ := json.Marshal(body)

			token, err := testutil.GenerateTestToken(userID, tenantID)
		require.NoError(t, err)

		req, _ := http.NewRequest("POST", categoryBaseURL+"/api/v1/categories", bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+token)

		client := &http.Client{Timeout: 10 * time.Second}
		resp, err := client.Do(req)
		require.NoError(t, err)

		var created map[string]interface{}
		json.NewDecoder(resp.Body).Decode(&created)
		categoryID := created["id"].(string)

		// Update
		updateBody := map[string]interface{}{
			"name": "Updated Shopping",
			"type": "EXPENSE",
		}
		jsonBody, _ = json.Marshal(updateBody)

		req, _ = http.NewRequest("PUT", categoryBaseURL+"/api/v1/categories/"+categoryID, bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+token)

		resp, err = client.Do(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var result map[string]interface{}
		json.NewDecoder(resp.Body).Decode(&result)
		assert.Equal(t, "Updated Shopping", result["name"])
	})

	t.Run("delete category", func(t *testing.T) {
		// First create
		body := map[string]interface{}{
			"name": uniqueName("ToDelete"),
			"type": "EXPENSE",
		}
		jsonBody, _ := json.Marshal(body)

			token, err := testutil.GenerateTestToken(userID, tenantID)
		require.NoError(t, err)

		req, _ := http.NewRequest("POST", categoryBaseURL+"/api/v1/categories", bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+token)

		client := &http.Client{Timeout: 10 * time.Second}
		resp, err := client.Do(req)
		require.NoError(t, err)

		var created map[string]interface{}
		json.NewDecoder(resp.Body).Decode(&created)
		categoryID := created["id"].(string)

		// Delete
		req, _ = http.NewRequest("DELETE", categoryBaseURL+"/api/v1/categories/"+categoryID, nil)
		req.Header.Set("Authorization", "Bearer "+token)

		resp, err = client.Do(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusNoContent, resp.StatusCode)

		// Verify deleted
		req, _ = http.NewRequest("GET", categoryBaseURL+"/api/v1/categories/"+categoryID, nil)
		req.Header.Set("Authorization", "Bearer "+token)

		resp, err = client.Do(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	})
}

func TestCategory_Hierarchy(t *testing.T) {
	tenantID := uuid.New()
	userID := uuid.New()

	t.Run("create category with parent", func(t *testing.T) {
		// Create parent
		parentBody := map[string]interface{}{
			"name": uniqueName("ParentCategory"),
			"type": "EXPENSE",
		}
		jsonBody, _ := json.Marshal(parentBody)

			token, err := testutil.GenerateTestToken(userID, tenantID)
		require.NoError(t, err)

		req, _ := http.NewRequest("POST", categoryBaseURL+"/api/v1/categories", bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+token)

		client := &http.Client{Timeout: 10 * time.Second}
		resp, err := client.Do(req)
		require.NoError(t, err)

		var parent map[string]interface{}
		json.NewDecoder(resp.Body).Decode(&parent)
		parentID := parent["id"].(string)

		// Create child
		childBody := map[string]interface{}{
			"name":      uniqueName("ChildCategory"),
			"type":      "EXPENSE",
			"parent_id": parentID,
		}
		jsonBody, _ = json.Marshal(childBody)

		req, _ = http.NewRequest("POST", categoryBaseURL+"/api/v1/categories", bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Tenant-ID", tenantID.String())
		req.Header.Set("X-User-ID", userID.String())

		resp, err = client.Do(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusCreated, resp.StatusCode)

		var child map[string]interface{}
		json.NewDecoder(resp.Body).Decode(&child)
		assert.Equal(t, parentID, child["parent_id"])
	})

	t.Run("list category tree", func(t *testing.T) {
		req, _ := http.NewRequest("GET", categoryBaseURL+"/api/v1/categories/tree", nil)
		req.Header.Set("X-Tenant-ID", tenantID.String())
		req.Header.Set("X-User-ID", userID.String())

		client := &http.Client{Timeout: 10 * time.Second}
		resp, err := client.Do(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var result []map[string]interface{}
		err = json.NewDecoder(resp.Body).Decode(&result)
		require.NoError(t, err)
		// Should have at least the parent category with children
		assert.GreaterOrEqual(t, len(result), 1)
	})
}

func TestCategory_Health(t *testing.T) {
	resp, err := http.Get(categoryBaseURL + "/health")
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var result map[string]string
	err = json.NewDecoder(resp.Body).Decode(&result)
	require.NoError(t, err)
	assert.Equal(t, "healthy", result["status"])
}
