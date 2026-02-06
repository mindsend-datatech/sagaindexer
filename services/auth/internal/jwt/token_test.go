package jwt

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const testSecret = "test-secret-key-at-least-32-chars!"

func TestService_GenerateToken(t *testing.T) {
	svc := NewService(testSecret, 15*time.Minute)
	userID := "user-123"

	token, err := svc.GenerateToken(userID)
	require.NoError(t, err)
	assert.NotEmpty(t, token)
}

func TestService_ValidateToken_Valid(t *testing.T) {
	svc := NewService(testSecret, 15*time.Minute)
	userID := "user-123"

	token, err := svc.GenerateToken(userID)
	require.NoError(t, err)

	claims, err := svc.ValidateToken(token)
	require.NoError(t, err)

	assert.Equal(t, userID, claims.UserID)
	assert.True(t, claims.ExpiresAt.After(time.Now()))
}

func TestService_ValidateToken_Expired(t *testing.T) {
	svc := NewService(testSecret, -1*time.Hour) // Expired immediately
	userID := "user-123"

	token, err := svc.GenerateToken(userID)
	require.NoError(t, err)

	_, err = svc.ValidateToken(token)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "expired")
}

func TestService_ValidateToken_InvalidSignature(t *testing.T) {
	svc1 := NewService("secret-one-at-least-32-characters", 15*time.Minute)
	svc2 := NewService("secret-two-at-least-32-characters", 15*time.Minute)

	token, err := svc1.GenerateToken("user-123")
	require.NoError(t, err)

	_, err = svc2.ValidateToken(token)
	assert.Error(t, err)
}

func TestService_ValidateToken_Malformed(t *testing.T) {
	svc := NewService(testSecret, 15*time.Minute)

	tests := []struct {
		name  string
		token string
	}{
		{"empty", ""},
		{"garbage", "not-a-valid-token"},
		{"incomplete", "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := svc.ValidateToken(tt.token)
			assert.Error(t, err)
		})
	}
}

func TestService_GenerateToken_DifferentUsers(t *testing.T) {
	svc := NewService(testSecret, 15*time.Minute)

	token1, _ := svc.GenerateToken("user-1")
	token2, _ := svc.GenerateToken("user-2")

	assert.NotEqual(t, token1, token2)

	claims1, _ := svc.ValidateToken(token1)
	claims2, _ := svc.ValidateToken(token2)

	assert.Equal(t, "user-1", claims1.UserID)
	assert.Equal(t, "user-2", claims2.UserID)
}

func TestClaims_ExpiresAtIsSet(t *testing.T) {
	svc := NewService(testSecret, 30*time.Minute)

	token, _ := svc.GenerateToken("user-123")
	claims, _ := svc.ValidateToken(token)

	// Should expire in approximately 30 minutes
	expectedExpiry := time.Now().Add(30 * time.Minute)
	assert.WithinDuration(t, expectedExpiry, claims.ExpiresAt, 5*time.Second)
}
