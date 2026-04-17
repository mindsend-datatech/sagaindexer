package handler

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http/httptest"
	"testing"
	"time"

	"sagaindexer/services/auth/internal/jwt"
	"sagaindexer/services/auth/internal/repository"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupTestApp() (*fiber.App, *AuthHandler) {
	userRepo := repository.NewMemoryUserRepository()
	sessionRepo := repository.NewMemorySessionRepository()
	jwtService := jwt.NewService("test-secret-key-at-least-32-chars!", 15*time.Minute)

	handler := NewAuthHandler(userRepo, sessionRepo, jwtService, 24*time.Hour)

	app := fiber.New()
	app.Post("/register", handler.Register)
	app.Post("/login", handler.Login)
	app.Post("/refresh", handler.RefreshToken)
	app.Post("/validate", handler.ValidateToken)
	app.Post("/logout", handler.Logout)

	return app, handler
}

func TestRegister_Success(t *testing.T) {
	app, _ := setupTestApp()

	body := `{"email": "test@example.com", "password": "password123"}`
	req := httptest.NewRequest("POST", "/register", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusCreated, resp.StatusCode)

	var result map[string]interface{}
	_ = json.NewDecoder(resp.Body).Decode(&result)
	assert.NotEmpty(t, result["user_id"])
	assert.Equal(t, "User registered successfully", result["message"])
}

func TestRegister_InvalidEmail(t *testing.T) {
	app, _ := setupTestApp()

	body := `{"email": "invalid-email", "password": "password123"}`
	req := httptest.NewRequest("POST", "/register", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusBadRequest, resp.StatusCode)
}

func TestRegister_WeakPassword(t *testing.T) {
	app, _ := setupTestApp()

	body := `{"email": "test@example.com", "password": "short"}`
	req := httptest.NewRequest("POST", "/register", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusBadRequest, resp.StatusCode)
}

func TestRegister_DuplicateEmail(t *testing.T) {
	app, _ := setupTestApp()

	body := `{"email": "test@example.com", "password": "password123"}`

	// First registration
	req1 := httptest.NewRequest("POST", "/register", bytes.NewBufferString(body))
	req1.Header.Set("Content-Type", "application/json")
	_, _ = app.Test(req1)

	// Second registration with same email
	req2 := httptest.NewRequest("POST", "/register", bytes.NewBufferString(body))
	req2.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req2)
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusConflict, resp.StatusCode)
}

func TestLogin_Success(t *testing.T) {
	app, _ := setupTestApp()

	// Register first
	regBody := `{"email": "test@example.com", "password": "password123"}`
	regReq := httptest.NewRequest("POST", "/register", bytes.NewBufferString(regBody))
	regReq.Header.Set("Content-Type", "application/json")
	_, _ = app.Test(regReq)

	// Login
	loginBody := `{"email": "test@example.com", "password": "password123"}`
	loginReq := httptest.NewRequest("POST", "/login", bytes.NewBufferString(loginBody))
	loginReq.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(loginReq)
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusOK, resp.StatusCode)

	var result map[string]interface{}
	_ = json.NewDecoder(resp.Body).Decode(&result)
	assert.NotEmpty(t, result["access_token"])
	assert.NotEmpty(t, result["refresh_token"])
	assert.NotEmpty(t, result["user_id"])
}

func TestLogin_WrongPassword(t *testing.T) {
	app, _ := setupTestApp()

	// Register first
	regBody := `{"email": "test@example.com", "password": "password123"}`
	regReq := httptest.NewRequest("POST", "/register", bytes.NewBufferString(regBody))
	regReq.Header.Set("Content-Type", "application/json")
	_, _ = app.Test(regReq)

	// Login with wrong password
	loginBody := `{"email": "test@example.com", "password": "wrongpassword"}`
	loginReq := httptest.NewRequest("POST", "/login", bytes.NewBufferString(loginBody))
	loginReq.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(loginReq)
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusUnauthorized, resp.StatusCode)
}

func TestLogin_UserNotFound(t *testing.T) {
	app, _ := setupTestApp()

	body := `{"email": "nonexistent@example.com", "password": "password123"}`
	req := httptest.NewRequest("POST", "/login", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusUnauthorized, resp.StatusCode)
}

func TestValidateToken_Valid(t *testing.T) {
	app, _ := setupTestApp()

	// Register and login
	regBody := `{"email": "test@example.com", "password": "password123"}`
	regReq := httptest.NewRequest("POST", "/register", bytes.NewBufferString(regBody))
	regReq.Header.Set("Content-Type", "application/json")
	_, _ = app.Test(regReq)

	loginBody := `{"email": "test@example.com", "password": "password123"}`
	loginReq := httptest.NewRequest("POST", "/login", bytes.NewBufferString(loginBody))
	loginReq.Header.Set("Content-Type", "application/json")
	loginResp, _ := app.Test(loginReq)

	var loginResult map[string]interface{}
	_ = json.NewDecoder(loginResp.Body).Decode(&loginResult)
	accessToken := loginResult["access_token"].(string)

	// Validate token
	validateBody, _ := json.Marshal(map[string]string{"access_token": accessToken})
	validateReq := httptest.NewRequest("POST", "/validate", bytes.NewBuffer(validateBody))
	validateReq.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(validateReq)
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusOK, resp.StatusCode)

	var result map[string]interface{}
	_ = json.NewDecoder(resp.Body).Decode(&result)
	assert.True(t, result["valid"].(bool))
	assert.NotEmpty(t, result["user_id"])
}

func TestValidateToken_Invalid(t *testing.T) {
	app, _ := setupTestApp()

	body := `{"access_token": "invalid-token"}`
	req := httptest.NewRequest("POST", "/validate", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusOK, resp.StatusCode)

	var result map[string]interface{}
	_ = json.NewDecoder(resp.Body).Decode(&result)
	assert.False(t, result["valid"].(bool))
	assert.NotEmpty(t, result["error"])
}

func TestRefreshToken_Success(t *testing.T) {
	app, _ := setupTestApp()

	// Register and login
	regBody := `{"email": "test@example.com", "password": "password123"}`
	regReq := httptest.NewRequest("POST", "/register", bytes.NewBufferString(regBody))
	regReq.Header.Set("Content-Type", "application/json")
	_, _ = app.Test(regReq)

	loginBody := `{"email": "test@example.com", "password": "password123"}`
	loginReq := httptest.NewRequest("POST", "/login", bytes.NewBufferString(loginBody))
	loginReq.Header.Set("Content-Type", "application/json")
	loginResp, _ := app.Test(loginReq)

	var loginResult map[string]interface{}
	_ = json.NewDecoder(loginResp.Body).Decode(&loginResult)
	refreshToken := loginResult["refresh_token"].(string)

	// Refresh token
	refreshBody, _ := json.Marshal(map[string]string{"refresh_token": refreshToken})
	refreshReq := httptest.NewRequest("POST", "/refresh", bytes.NewBuffer(refreshBody))
	refreshReq.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(refreshReq)
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusOK, resp.StatusCode)

	var result map[string]interface{}
	body, _ := io.ReadAll(resp.Body)
	_ = json.Unmarshal(body, &result)
	assert.NotEmpty(t, result["access_token"])
	assert.NotEmpty(t, result["refresh_token"])
}

func TestRefreshToken_Invalid(t *testing.T) {
	app, _ := setupTestApp()

	body := `{"refresh_token": "invalid-refresh-token"}`
	req := httptest.NewRequest("POST", "/refresh", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusUnauthorized, resp.StatusCode)
}

func TestLogout_Success(t *testing.T) {
	app, _ := setupTestApp()

	// Register and login
	regBody := `{"email": "test@example.com", "password": "password123"}`
	regReq := httptest.NewRequest("POST", "/register", bytes.NewBufferString(regBody))
	regReq.Header.Set("Content-Type", "application/json")
	_, _ = app.Test(regReq)

	loginBody := `{"email": "test@example.com", "password": "password123"}`
	loginReq := httptest.NewRequest("POST", "/login", bytes.NewBufferString(loginBody))
	loginReq.Header.Set("Content-Type", "application/json")
	loginResp, _ := app.Test(loginReq)

	var loginResult map[string]interface{}
	_ = json.NewDecoder(loginResp.Body).Decode(&loginResult)
	refreshToken := loginResult["refresh_token"].(string)

	// Logout
	logoutBody, _ := json.Marshal(map[string]string{"refresh_token": refreshToken})
	logoutReq := httptest.NewRequest("POST", "/logout", bytes.NewBuffer(logoutBody))
	logoutReq.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(logoutReq)
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusOK, resp.StatusCode)

	// Try to use refresh token again - should fail
	refreshReq := httptest.NewRequest("POST", "/refresh", bytes.NewBuffer(logoutBody))
	refreshReq.Header.Set("Content-Type", "application/json")

	refreshResp, _ := app.Test(refreshReq)
	assert.Equal(t, fiber.StatusUnauthorized, refreshResp.StatusCode)
}
