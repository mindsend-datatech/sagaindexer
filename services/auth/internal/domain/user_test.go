package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewUser_ValidEmail(t *testing.T) {
	user, err := NewUser("test@example.com", "password123")
	require.NoError(t, err)

	assert.NotEmpty(t, user.ID)
	assert.Equal(t, "test@example.com", user.Email)
	assert.NotEmpty(t, user.PasswordHash)
	assert.NotEqual(t, "password123", user.PasswordHash) // Should be hashed
	assert.False(t, user.CreatedAt.IsZero())
}

func TestNewUser_InvalidEmail(t *testing.T) {
	tests := []struct {
		name  string
		email string
	}{
		{"empty", ""},
		{"no at sign", "testexample.com"},
		{"no domain", "test@"},
		{"no local part", "@example.com"},
		{"spaces", "test @example.com"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewUser(tt.email, "password123")
			assert.Error(t, err)
			assert.Contains(t, err.Error(), "invalid email")
		})
	}
}

func TestNewUser_WeakPassword(t *testing.T) {
	tests := []struct {
		name     string
		password string
	}{
		{"empty", ""},
		{"too short", "12345"},
		{"only 7 chars", "1234567"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewUser("test@example.com", tt.password)
			assert.Error(t, err)
			assert.Contains(t, err.Error(), "password")
		})
	}
}

func TestUser_CheckPassword_Correct(t *testing.T) {
	user, err := NewUser("test@example.com", "correctpassword")
	require.NoError(t, err)

	assert.True(t, user.CheckPassword("correctpassword"))
}

func TestUser_CheckPassword_Incorrect(t *testing.T) {
	user, err := NewUser("test@example.com", "correctpassword")
	require.NoError(t, err)

	assert.False(t, user.CheckPassword("wrongpassword"))
}

func TestUser_CheckPassword_Empty(t *testing.T) {
	user, err := NewUser("test@example.com", "correctpassword")
	require.NoError(t, err)

	assert.False(t, user.CheckPassword(""))
}

func TestNewSession_ValidInputs(t *testing.T) {
	userID := "550e8400-e29b-41d4-a716-446655440000"
	session := NewSession(userID, 24*time.Hour)

	assert.NotEmpty(t, session.ID)
	assert.Equal(t, userID, session.UserID)
	assert.NotEmpty(t, session.RefreshToken)
	assert.True(t, session.ExpiresAt.After(time.Now()))
	assert.True(t, session.ExpiresAt.Before(time.Now().Add(25*time.Hour)))
}

func TestSession_IsExpired_NotExpired(t *testing.T) {
	session := NewSession("user-id", 24*time.Hour)
	assert.False(t, session.IsExpired())
}

func TestSession_IsExpired_Expired(t *testing.T) {
	session := NewSession("user-id", -1*time.Hour) // Already expired
	assert.True(t, session.IsExpired())
}

func TestValidateEmail(t *testing.T) {
	valid := []string{
		"test@example.com",
		"user.name@domain.org",
		"user+tag@example.co.uk",
	}

	for _, email := range valid {
		t.Run(email, func(t *testing.T) {
			assert.NoError(t, ValidateEmail(email))
		})
	}
}

func TestValidatePassword(t *testing.T) {
	valid := []string{
		"password",
		"12345678",
		"longpasswordwithmanycharacters",
	}

	for _, pw := range valid {
		t.Run(pw, func(t *testing.T) {
			assert.NoError(t, ValidatePassword(pw))
		})
	}
}
