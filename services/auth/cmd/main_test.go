package main

import (
	"encoding/json"
	"net/http/httptest"
	"testing"
	"time"

	"sagaindexer/services/auth/internal/config"
	"sagaindexer/services/auth/internal/handler"
	"sagaindexer/services/auth/internal/jwt"
	"sagaindexer/services/auth/internal/repository"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSetupApp(t *testing.T) {
	cfg := &config.Config{
		JWTSecret:       "test-secret-key-at-least-32-characters!",
		TokenDuration:   15 * time.Minute,
		SessionDuration: 24 * time.Hour,
	}

	app, cleanup := setupApp(cfg)
	defer cleanup()
	require.NotNil(t, app)

	// Test health endpoint
	req := httptest.NewRequest("GET", "/health", nil)
	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, 200, resp.StatusCode)
}

func TestSetupAppWithDeps(t *testing.T) {
	userRepo := repository.NewMemoryUserRepository()
	sessionRepo := repository.NewMemorySessionRepository()
	jwtService := jwt.NewService("test-secret-key-at-least-32-characters!", 15*time.Minute)
	authHandler := handler.NewAuthHandler(userRepo, sessionRepo, jwtService, 24*time.Hour)

	app := setupAppWithDeps(authHandler)
	require.NotNil(t, app)
}

func TestHealthHandler(t *testing.T) {
	userRepo := repository.NewMemoryUserRepository()
	sessionRepo := repository.NewMemorySessionRepository()
	jwtService := jwt.NewService("test-secret-key-at-least-32-characters!", 15*time.Minute)
	authHandler := handler.NewAuthHandler(userRepo, sessionRepo, jwtService, 24*time.Hour)

	app := setupAppWithDeps(authHandler)

	req := httptest.NewRequest("GET", "/health", nil)
	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, 200, resp.StatusCode)

	var result map[string]string
	_ = json.NewDecoder(resp.Body).Decode(&result)
	assert.Equal(t, "healthy", result["status"])
}

func TestAppRoutes_Register(t *testing.T) {
	cfg := &config.Config{
		JWTSecret:       "test-secret-key-at-least-32-characters!",
		TokenDuration:   15 * time.Minute,
		SessionDuration: 24 * time.Hour,
	}

	app, cleanup := setupApp(cfg)
	defer cleanup()

	req := httptest.NewRequest("POST", "/api/v1/register", nil)
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	require.NoError(t, err)
	// Should return 400 for empty body, not 404
	assert.Equal(t, 400, resp.StatusCode)
}

func TestAppRoutes_Login(t *testing.T) {
	cfg := &config.Config{
		JWTSecret:       "test-secret-key-at-least-32-characters!",
		TokenDuration:   15 * time.Minute,
		SessionDuration: 24 * time.Hour,
	}

	app, cleanup := setupApp(cfg)
	defer cleanup()

	req := httptest.NewRequest("POST", "/api/v1/login", nil)
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, 400, resp.StatusCode)
}

func TestAppRoutes_Refresh(t *testing.T) {
	cfg := &config.Config{
		JWTSecret:       "test-secret-key-at-least-32-characters!",
		TokenDuration:   15 * time.Minute,
		SessionDuration: 24 * time.Hour,
	}

	app, cleanup := setupApp(cfg)
	defer cleanup()

	req := httptest.NewRequest("POST", "/api/v1/refresh", nil)
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, 400, resp.StatusCode)
}

func TestAppRoutes_Validate(t *testing.T) {
	cfg := &config.Config{
		JWTSecret:       "test-secret-key-at-least-32-characters!",
		TokenDuration:   15 * time.Minute,
		SessionDuration: 24 * time.Hour,
	}

	app, cleanup := setupApp(cfg)
	defer cleanup()

	req := httptest.NewRequest("POST", "/api/v1/validate", nil)
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, 400, resp.StatusCode)
}

func TestAppRoutes_Logout(t *testing.T) {
	cfg := &config.Config{
		JWTSecret:       "test-secret-key-at-least-32-characters!",
		TokenDuration:   15 * time.Minute,
		SessionDuration: 24 * time.Hour,
	}

	app, cleanup := setupApp(cfg)
	defer cleanup()

	req := httptest.NewRequest("POST", "/api/v1/logout", nil)
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, 400, resp.StatusCode)
}

func TestAppRoutes_Metrics(t *testing.T) {
	cfg := &config.Config{
		JWTSecret:       "test-secret-key-at-least-32-characters!",
		TokenDuration:   15 * time.Minute,
		SessionDuration: 24 * time.Hour,
	}

	app, cleanup := setupApp(cfg)
	defer cleanup()

	req := httptest.NewRequest("GET", "/metrics", nil)
	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, 200, resp.StatusCode)
}
