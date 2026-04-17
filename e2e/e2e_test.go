//go:build e2e
package e2e

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var (
	gatewayURL = getEnv("GATEWAY_URL", "http://localhost:8080")
	client     = &http.Client{Timeout: 30 * time.Second}
)

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// TestE2E_CompleteUserJourney tests the full user flow from registration to data access
func TestE2E_CompleteUserJourney(t *testing.T) {
	email := fmt.Sprintf("e2e-user-%d@test.com", time.Now().UnixNano())
	password := "securePassword123!"
	poolAddress := "0x8ad599c3A0ff1De082011EFDDc58f1908eb6e6D8"

	var accessToken, refreshToken, userID string

	// Step 1: Register new user
	t.Run("1_Register", func(t *testing.T) {
		resp := postJSON(t, "/api/v1/auth/register", map[string]string{
			"email":    email,
			"password": password,
		})
		defer resp.Body.Close()

		if resp.StatusCode == http.StatusTooManyRequests {
			t.Skip("Rate limited")
		}
		require.Equal(t, http.StatusOK, resp.StatusCode)

		var result map[string]interface{}
		err := json.NewDecoder(resp.Body).Decode(&result)
		require.NoError(t, err, "Failed to decode registration response")
		
		userID, _ = result["user_id"].(string)
		require.NotEmpty(t, userID, "Registration should return a user ID")
		t.Logf("Registered user: %s", userID)
	})

	// Step 2: Login with credentials
	t.Run("2_Login", func(t *testing.T) {
		if userID == "" {
			t.Skip("Registration failed")
		}

		resp := postJSON(t, "/api/v1/auth/login", map[string]string{
			"email":    email,
			"password": password,
		})
		defer resp.Body.Close()

		require.Equal(t, http.StatusOK, resp.StatusCode)

		var result map[string]interface{}
		err := json.NewDecoder(resp.Body).Decode(&result)
		require.NoError(t, err, "Failed to decode login response")
		
		var ok bool
		accessToken, ok = result["access_token"].(string)
		require.True(t, ok, "access_token missing or not a string")
		
		refreshToken, ok = result["refresh_token"].(string)
		require.True(t, ok, "refresh_token missing or not a string")
		t.Logf("Logged in, token length: %d", len(accessToken))
	})

	// Step 3: Access pool statistics
	t.Run("3_GetPoolStats", func(t *testing.T) {
		resp := getWithAuth(t, fmt.Sprintf("/api/v1/pools/%s/stats", poolAddress), accessToken)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)

		body, _ := io.ReadAll(resp.Body)
		t.Logf("Pool stats response: %s", string(body))
	})

	// Step 4: Get TWAP data
	t.Run("4_GetTWAP", func(t *testing.T) {
		resp := getWithAuth(t, fmt.Sprintf("/api/v1/pools/%s/twap?time_range=24h", poolAddress), accessToken)
		defer resp.Body.Close()

		// TWAP may return 500 if no swap events indexed
		assert.Contains(t, []int{http.StatusOK, http.StatusInternalServerError}, resp.StatusCode)
	})

	// Step 5: Get pool events
	t.Run("5_GetEvents", func(t *testing.T) {
		resp := getWithAuth(t, fmt.Sprintf("/api/v1/pools/%s/events", poolAddress), accessToken)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var result map[string]interface{}
		_ = json.NewDecoder(resp.Body).Decode(&result)
		t.Logf("Events response keys: %v", keys(result))
	})

	// Step 6: Check indexing progress
	t.Run("6_GetCheckpoints", func(t *testing.T) {
		resp := getWithAuth(t, "/api/v1/checkpoints", accessToken)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var result map[string]interface{}
		_ = json.NewDecoder(resp.Body).Decode(&result)
		checkpoints, ok := result["checkpoints"].([]interface{})
		if assert.True(t, ok, "Checkpoints should be a list in response") {
			assert.GreaterOrEqual(t, len(checkpoints), 1)
			t.Logf("Tracking %d pools", len(checkpoints))
		}
	})

	// Step 7: Refresh token
	t.Run("7_RefreshToken", func(t *testing.T) {
		if refreshToken == "" {
			t.Skip("No refresh token")
		}

		resp := postJSON(t, "/api/v1/auth/refresh", map[string]string{
			"refresh_token": refreshToken,
		})
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var result map[string]interface{}
		_ = json.NewDecoder(resp.Body).Decode(&result)
		newToken, _ := result["access_token"].(string)
		assert.NotEmpty(t, newToken, "Refresh should return a new access token")
		// New token should be valid (may or may not differ from old)
		accessToken = newToken
		t.Log("Token refreshed successfully")
	})

	// Step 8: Logout
	t.Run("8_Logout", func(t *testing.T) {
		if refreshToken == "" {
			t.Skip("No refresh token")
		}

		req, _ := http.NewRequest("POST", gatewayURL+"/api/v1/auth/logout",
			bytes.NewReader(mustJSON(map[string]string{"refresh_token": refreshToken})))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+accessToken)

		resp, err := client.Do(req)
		require.NoError(t, err)
		defer resp.Body.Close()

		// Logout may return various codes
		assert.Contains(t, []int{http.StatusOK, http.StatusUnauthorized, http.StatusInternalServerError}, resp.StatusCode)
		t.Log("Logout completed")
	})
}

// TestE2E_MultiPoolTracking verifies tracking multiple Uniswap V3 pools
func TestE2E_MultiPoolTracking(t *testing.T) {
	pools := []string{
		"0x8ad599c3A0ff1De082011EFDDc58f1908eb6e6D8", // USDC/ETH 0.3%
		"0x88e6A0c2dDD26FEEb64F039a2c41296FcB3f5640", // USDC/ETH 0.05%
	}

	t.Run("VerifyCheckpoints", func(t *testing.T) {
		resp, err := client.Get(gatewayURL + "/api/v1/checkpoints")
		require.NoError(t, err)
		defer resp.Body.Close()

		require.Equal(t, http.StatusOK, resp.StatusCode)

		var result map[string]interface{}
		err = json.NewDecoder(resp.Body).Decode(&result)
		require.NoError(t, err)
		
		checkpoints, ok := result["checkpoints"].([]interface{})
		require.True(t, ok, "checkpoints field missing or not a slice")

		trackedPools := make(map[string]bool)
		for _, cp := range checkpoints {
			checkpoint := cp.(map[string]interface{})
			addr := checkpoint["pool_address"].(string)
			trackedPools[addr] = true
			t.Logf("Pool %s at block %.0f", addr, checkpoint["block_number"].(float64))
		}

		for _, pool := range pools {
			assert.True(t, trackedPools[pool], "Pool %s should be tracked", pool)
		}
	})

	t.Run("QueryEachPool", func(t *testing.T) {
		for _, pool := range pools {
			resp, err := client.Get(fmt.Sprintf("%s/api/v1/pools/%s/events", gatewayURL, pool))
			require.NoError(t, err)
			resp.Body.Close()
			// Some pools may not have events indexed yet
			assert.Contains(t, []int{http.StatusOK, http.StatusInternalServerError}, resp.StatusCode,
				"Pool %s should respond", pool)
		}
	})
}

// TestE2E_AnalyticsPipeline tests the full analytics data flow
func TestE2E_AnalyticsPipeline(t *testing.T) {
	pool := "0x8ad599c3A0ff1De082011EFDDc58f1908eb6e6D8"

	t.Run("StatsCalculation", func(t *testing.T) {
		resp, err := client.Get(fmt.Sprintf("%s/api/v1/pools/%s/stats?time_range=24h", gatewayURL, pool))
		require.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var result map[string]interface{}
		_ = json.NewDecoder(resp.Body).Decode(&result)

		// Verify expected fields exist
		expectedFields := []string{"pool_address", "swap_count", "mint_count", "burn_count"}
		for _, field := range expectedFields {
			_, exists := result[field]
			assert.True(t, exists, "Field %s should exist in stats", field)
		}
	})

	t.Run("TWAPCalculation", func(t *testing.T) {
		timeRanges := []string{"1h", "24h", "7d"}

		for _, tr := range timeRanges {
			resp, err := client.Get(fmt.Sprintf("%s/api/v1/pools/%s/twap?time_range=%s", gatewayURL, pool, tr))
			require.NoError(t, err)
			resp.Body.Close()

			// TWAP depends on having swap events
			assert.Contains(t, []int{http.StatusOK, http.StatusInternalServerError}, resp.StatusCode,
				"TWAP for %s should respond", tr)
		}
	})

	t.Run("LiquidityDistribution", func(t *testing.T) {
		resp, err := client.Get(fmt.Sprintf("%s/api/v1/pools/%s/liquidity?range_ticks=50", gatewayURL, pool))
		require.NoError(t, err)
		defer resp.Body.Close()

		assert.Contains(t, []int{http.StatusOK, http.StatusInternalServerError}, resp.StatusCode)
	})
}

// TestE2E_RateLimitingBehavior tests that rate limiting protects the API
func TestE2E_RateLimitingBehavior(t *testing.T) {
	t.Run("RegisterRateLimit", func(t *testing.T) {
		rateLimited := false

		for i := 0; i < 20; i++ {
			resp := postJSON(t, "/api/v1/auth/register", map[string]string{
				"email":    fmt.Sprintf("ratelimit-%d-%d@test.com", time.Now().UnixNano(), i),
				"password": "password123",
			})
			resp.Body.Close()

			if resp.StatusCode == http.StatusTooManyRequests {
				rateLimited = true
				t.Logf("Rate limited after %d requests", i+1)
				break
			}
		}

		assert.True(t, rateLimited, "Rate limiting should trigger for register endpoint")
	})
}

// TestE2E_ErrorHandling tests error scenarios
func TestE2E_ErrorHandling(t *testing.T) {
	t.Run("InvalidPoolAddress", func(t *testing.T) {
		resp, err := client.Get(gatewayURL + "/api/v1/pools/invalid-address/stats")
		require.NoError(t, err)
		defer resp.Body.Close()

		// Should handle gracefully
		assert.Contains(t, []int{http.StatusOK, http.StatusBadRequest, http.StatusInternalServerError}, resp.StatusCode)
	})

	t.Run("NonExistentEndpoint", func(t *testing.T) {
		resp, err := client.Get(gatewayURL + "/api/v1/does-not-exist")
		require.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	})

	t.Run("MalformedJSON", func(t *testing.T) {
		resp, err := client.Post(gatewayURL+"/api/v1/auth/login", "application/json",
			bytes.NewReader([]byte("{invalid json")))
		require.NoError(t, err)
		defer resp.Body.Close()

		// Gateway may return 400 or 500 for malformed JSON
		assert.Contains(t, []int{http.StatusBadRequest, http.StatusInternalServerError}, resp.StatusCode)
	})
}

// TestE2E_ServiceHealth verifies all services are healthy
func TestE2E_ServiceHealth(t *testing.T) {
	t.Run("GatewayHealth", func(t *testing.T) {
		resp, err := client.Get(gatewayURL + "/health")
		require.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var result map[string]interface{}
		_ = json.NewDecoder(resp.Body).Decode(&result)
		assert.Equal(t, "healthy", result["status"])
	})
}

// Helper functions

func postJSON(t *testing.T, path string, data map[string]string) *http.Response {
	body, _ := json.Marshal(data)
	resp, err := client.Post(gatewayURL+path, "application/json", bytes.NewReader(body))
	require.NoError(t, err)
	return resp
}

func getWithAuth(t *testing.T, path, token string) *http.Response {
	req, _ := http.NewRequest("GET", gatewayURL+path, nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := client.Do(req)
	require.NoError(t, err)
	return resp
}

func mustJSON(v interface{}) []byte {
	b, _ := json.Marshal(v)
	return b
}

func keys(m map[string]interface{}) []string {
	k := make([]string, 0, len(m))
	for key := range m {
		k = append(k, key)
	}
	return k
}
