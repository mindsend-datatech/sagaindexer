package authv1

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"
)

func TestRegisterRequest_Serialization(t *testing.T) {
	req := &RegisterRequest{
		Email:    "user@example.com",
		Password: "securepassword123",
	}

	data, err := proto.Marshal(req)
	require.NoError(t, err)

	decoded := &RegisterRequest{}
	err = proto.Unmarshal(data, decoded)
	require.NoError(t, err)

	assert.Equal(t, req.Email, decoded.Email)
	assert.Equal(t, req.Password, decoded.Password)
}

func TestRegisterResponse_Serialization(t *testing.T) {
	resp := &RegisterResponse{
		UserId:  "550e8400-e29b-41d4-a716-446655440000",
		Message: "User registered successfully",
	}

	data, err := proto.Marshal(resp)
	require.NoError(t, err)

	decoded := &RegisterResponse{}
	err = proto.Unmarshal(data, decoded)
	require.NoError(t, err)

	assert.Equal(t, resp.UserId, decoded.UserId)
	assert.Equal(t, resp.Message, decoded.Message)
}

func TestLoginRequest_Serialization(t *testing.T) {
	req := &LoginRequest{
		Email:    "user@example.com",
		Password: "securepassword123",
	}

	data, err := proto.Marshal(req)
	require.NoError(t, err)

	decoded := &LoginRequest{}
	err = proto.Unmarshal(data, decoded)
	require.NoError(t, err)

	assert.Equal(t, req.Email, decoded.Email)
	assert.Equal(t, req.Password, decoded.Password)
}

func TestLoginResponse_Serialization(t *testing.T) {
	resp := &LoginResponse{
		AccessToken:  "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxMjM0NTY3ODkwIiwibmFtZSI6IkpvaG4gRG9lIiwiaWF0IjoxNTE2MjM5MDIyfQ",
		RefreshToken: "refresh_token_here",
		ExpiresAt:    1699999999,
		UserId:       "550e8400-e29b-41d4-a716-446655440000",
	}

	data, err := proto.Marshal(resp)
	require.NoError(t, err)

	decoded := &LoginResponse{}
	err = proto.Unmarshal(data, decoded)
	require.NoError(t, err)

	assert.Equal(t, resp.AccessToken, decoded.AccessToken)
	assert.Equal(t, resp.RefreshToken, decoded.RefreshToken)
	assert.Equal(t, resp.ExpiresAt, decoded.ExpiresAt)
	assert.Equal(t, resp.UserId, decoded.UserId)
}

func TestRefreshTokenRequest_Serialization(t *testing.T) {
	req := &RefreshTokenRequest{
		RefreshToken: "refresh_token_here",
	}

	data, err := proto.Marshal(req)
	require.NoError(t, err)

	decoded := &RefreshTokenRequest{}
	err = proto.Unmarshal(data, decoded)
	require.NoError(t, err)

	assert.Equal(t, req.RefreshToken, decoded.RefreshToken)
}

func TestRefreshTokenResponse_Serialization(t *testing.T) {
	resp := &RefreshTokenResponse{
		AccessToken:  "new_access_token",
		RefreshToken: "new_refresh_token",
		ExpiresAt:    1700000000,
	}

	data, err := proto.Marshal(resp)
	require.NoError(t, err)

	decoded := &RefreshTokenResponse{}
	err = proto.Unmarshal(data, decoded)
	require.NoError(t, err)

	assert.Equal(t, resp.AccessToken, decoded.AccessToken)
	assert.Equal(t, resp.RefreshToken, decoded.RefreshToken)
	assert.Equal(t, resp.ExpiresAt, decoded.ExpiresAt)
}

func TestValidateTokenRequest_Serialization(t *testing.T) {
	req := &ValidateTokenRequest{
		AccessToken: "access_token_to_validate",
	}

	data, err := proto.Marshal(req)
	require.NoError(t, err)

	decoded := &ValidateTokenRequest{}
	err = proto.Unmarshal(data, decoded)
	require.NoError(t, err)

	assert.Equal(t, req.AccessToken, decoded.AccessToken)
}

func TestValidateTokenResponse_Valid(t *testing.T) {
	resp := &ValidateTokenResponse{
		Valid:     true,
		UserId:    "550e8400-e29b-41d4-a716-446655440000",
		ExpiresAt: 1699999999,
		Error:     "",
	}

	data, err := proto.Marshal(resp)
	require.NoError(t, err)

	decoded := &ValidateTokenResponse{}
	err = proto.Unmarshal(data, decoded)
	require.NoError(t, err)

	assert.True(t, decoded.Valid)
	assert.Equal(t, resp.UserId, decoded.UserId)
	assert.Empty(t, decoded.Error)
}

func TestValidateTokenResponse_Invalid(t *testing.T) {
	resp := &ValidateTokenResponse{
		Valid:     false,
		UserId:    "",
		ExpiresAt: 0,
		Error:     "token expired",
	}

	data, err := proto.Marshal(resp)
	require.NoError(t, err)

	decoded := &ValidateTokenResponse{}
	err = proto.Unmarshal(data, decoded)
	require.NoError(t, err)

	assert.False(t, decoded.Valid)
	assert.Empty(t, decoded.UserId)
	assert.Equal(t, "token expired", decoded.Error)
}

func TestLogoutRequest_Serialization(t *testing.T) {
	req := &LogoutRequest{
		RefreshToken: "refresh_token_to_invalidate",
	}

	data, err := proto.Marshal(req)
	require.NoError(t, err)

	decoded := &LogoutRequest{}
	err = proto.Unmarshal(data, decoded)
	require.NoError(t, err)

	assert.Equal(t, req.RefreshToken, decoded.RefreshToken)
}

func TestLogoutResponse_Serialization(t *testing.T) {
	resp := &LogoutResponse{
		Success: true,
	}

	data, err := proto.Marshal(resp)
	require.NoError(t, err)

	decoded := &LogoutResponse{}
	err = proto.Unmarshal(data, decoded)
	require.NoError(t, err)

	assert.True(t, decoded.Success)
}

func TestUserInfo_Serialization(t *testing.T) {
	user := &UserInfo{
		UserId:    "550e8400-e29b-41d4-a716-446655440000",
		Email:     "user@example.com",
		CreatedAt: 1699000000,
	}

	data, err := proto.Marshal(user)
	require.NoError(t, err)

	decoded := &UserInfo{}
	err = proto.Unmarshal(data, decoded)
	require.NoError(t, err)

	assert.Equal(t, user.UserId, decoded.UserId)
	assert.Equal(t, user.Email, decoded.Email)
	assert.Equal(t, user.CreatedAt, decoded.CreatedAt)
}

func TestGetUserRequest_Serialization(t *testing.T) {
	req := &GetUserRequest{
		UserId: "550e8400-e29b-41d4-a716-446655440000",
	}

	data, err := proto.Marshal(req)
	require.NoError(t, err)

	decoded := &GetUserRequest{}
	err = proto.Unmarshal(data, decoded)
	require.NoError(t, err)

	assert.Equal(t, req.UserId, decoded.UserId)
}

func TestGetUserResponse_Serialization(t *testing.T) {
	resp := &GetUserResponse{
		User: &UserInfo{
			UserId:    "550e8400-e29b-41d4-a716-446655440000",
			Email:     "user@example.com",
			CreatedAt: 1699000000,
		},
	}

	data, err := proto.Marshal(resp)
	require.NoError(t, err)

	decoded := &GetUserResponse{}
	err = proto.Unmarshal(data, decoded)
	require.NoError(t, err)

	require.NotNil(t, decoded.User)
	assert.Equal(t, resp.User.UserId, decoded.User.UserId)
	assert.Equal(t, resp.User.Email, decoded.User.Email)
}
