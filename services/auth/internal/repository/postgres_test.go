package repository

import (
	"context"
	"testing"
	"time"

	"sagaindexer/services/auth/internal/domain"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestUserRepository uses an in-memory mock for unit tests.
// Integration tests with real PostgreSQL should be in a separate file.

func TestMemoryUserRepository_Create(t *testing.T) {
	repo := NewMemoryUserRepository()
	ctx := context.Background()

	user, _ := domain.NewUser("test@example.com", "password123")

	err := repo.Create(ctx, user)
	require.NoError(t, err)
}

func TestMemoryUserRepository_Create_DuplicateEmail(t *testing.T) {
	repo := NewMemoryUserRepository()
	ctx := context.Background()

	user1, _ := domain.NewUser("test@example.com", "password123")
	user2, _ := domain.NewUser("test@example.com", "different123")

	err := repo.Create(ctx, user1)
	require.NoError(t, err)

	err = repo.Create(ctx, user2)
	assert.ErrorIs(t, err, ErrDuplicateEmail)
}

func TestMemoryUserRepository_GetByEmail(t *testing.T) {
	repo := NewMemoryUserRepository()
	ctx := context.Background()

	user, _ := domain.NewUser("test@example.com", "password123")
	_ = repo.Create(ctx, user)

	found, err := repo.GetByEmail(ctx, "test@example.com")
	require.NoError(t, err)

	assert.Equal(t, user.ID, found.ID)
	assert.Equal(t, user.Email, found.Email)
	assert.Equal(t, user.PasswordHash, found.PasswordHash)
}

func TestMemoryUserRepository_GetByEmail_NotFound(t *testing.T) {
	repo := NewMemoryUserRepository()
	ctx := context.Background()

	_, err := repo.GetByEmail(ctx, "nonexistent@example.com")
	assert.ErrorIs(t, err, ErrUserNotFound)
}

func TestMemoryUserRepository_GetByID(t *testing.T) {
	repo := NewMemoryUserRepository()
	ctx := context.Background()

	user, _ := domain.NewUser("test@example.com", "password123")
	_ = repo.Create(ctx, user)

	found, err := repo.GetByID(ctx, user.ID)
	require.NoError(t, err)

	assert.Equal(t, user.Email, found.Email)
}

func TestMemoryUserRepository_GetByID_NotFound(t *testing.T) {
	repo := NewMemoryUserRepository()
	ctx := context.Background()

	_, err := repo.GetByID(ctx, "nonexistent-id")
	assert.ErrorIs(t, err, ErrUserNotFound)
}

func TestMemorySessionRepository_Create(t *testing.T) {
	repo := NewMemorySessionRepository()
	ctx := context.Background()

	session := domain.NewSession("user-123", 24*time.Hour)

	err := repo.Create(ctx, session)
	require.NoError(t, err)
}

func TestMemorySessionRepository_GetByToken(t *testing.T) {
	repo := NewMemorySessionRepository()
	ctx := context.Background()

	session := domain.NewSession("user-123", 24*time.Hour)
	_ = repo.Create(ctx, session)

	found, err := repo.GetByToken(ctx, session.RefreshToken)
	require.NoError(t, err)

	assert.Equal(t, session.ID, found.ID)
	assert.Equal(t, session.UserID, found.UserID)
}

func TestMemorySessionRepository_GetByToken_NotFound(t *testing.T) {
	repo := NewMemorySessionRepository()
	ctx := context.Background()

	_, err := repo.GetByToken(ctx, "nonexistent-token")
	assert.ErrorIs(t, err, ErrSessionNotFound)
}

func TestMemorySessionRepository_Delete(t *testing.T) {
	repo := NewMemorySessionRepository()
	ctx := context.Background()

	session := domain.NewSession("user-123", 24*time.Hour)
	_ = repo.Create(ctx, session)

	err := repo.Delete(ctx, session.RefreshToken)
	require.NoError(t, err)

	_, err = repo.GetByToken(ctx, session.RefreshToken)
	assert.ErrorIs(t, err, ErrSessionNotFound)
}

func TestMemorySessionRepository_DeleteByUserID(t *testing.T) {
	repo := NewMemorySessionRepository()
	ctx := context.Background()

	session1 := domain.NewSession("user-123", 24*time.Hour)
	session2 := domain.NewSession("user-123", 24*time.Hour)
	session3 := domain.NewSession("user-456", 24*time.Hour)

	_ = repo.Create(ctx, session1)
	_ = repo.Create(ctx, session2)
	_ = repo.Create(ctx, session3)

	err := repo.DeleteByUserID(ctx, "user-123")
	require.NoError(t, err)

	_, err = repo.GetByToken(ctx, session1.RefreshToken)
	assert.ErrorIs(t, err, ErrSessionNotFound)

	_, err = repo.GetByToken(ctx, session2.RefreshToken)
	assert.ErrorIs(t, err, ErrSessionNotFound)

	// session3 should still exist
	found, err := repo.GetByToken(ctx, session3.RefreshToken)
	require.NoError(t, err)
	assert.Equal(t, "user-456", found.UserID)
}
