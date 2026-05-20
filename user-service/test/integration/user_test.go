package integration_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	pb "github.com/tolik-tachyon/AP2_Final/user-service/proto/userpb"
)

func TestRegisterAndLogin_Integration(t *testing.T) {
	env := setupTestEnv(t)
	ctx := context.Background()

	// Register
	_, err := env.client.Register(ctx, &pb.RegisterRequest{
		Email:    "integration@example.com",
		Username: "intuser",
		Password: "securepass123",
	})
	require.NoError(t, err)

	// Can't login yet — not verified; stub email captures token
	_, err = env.client.Login(ctx, &pb.LoginRequest{
		Email:    "integration@example.com",
		Password: "securepass123",
	})
	assert.ErrorContains(t, err, "email not verified")
}

func TestRegister_DuplicateEmail_Integration(t *testing.T) {
	env := setupTestEnv(t)
	ctx := context.Background()

	req := &pb.RegisterRequest{
		Email:    "dup@example.com",
		Username: "dupuser",
		Password: "pass123",
	}

	_, err := env.client.Register(ctx, req)
	require.NoError(t, err)

	// second register with same email
	_, err = env.client.Register(ctx, &pb.RegisterRequest{
		Email:    "dup@example.com",
		Username: "dupuser2",
		Password: "pass123",
	})
	assert.Error(t, err)
}

func TestVerifyAndLogin_Integration(t *testing.T) {
	env := setupTestEnv(t)
	ctx := context.Background()

	// capture verification token via stub
	captured := env.captureToken("verify@example.com", "verifyuser", "pass123", t)

	// verify email
	_, err := env.client.VerifyEmail(ctx, &pb.VerifyEmailRequest{Token: captured})
	require.NoError(t, err)

	// now login should work
	resp, err := env.client.Login(ctx, &pb.LoginRequest{
		Email:    "verify@example.com",
		Password: "pass123",
	})
	require.NoError(t, err)
	assert.NotEmpty(t, resp.Session.Token)
}

func TestLogout_Integration(t *testing.T) {
	env := setupTestEnv(t)
	ctx := context.Background()

	token := env.registerVerifyLogin("logout@example.com", "logoutuser", "pass123", t)

	_, err := env.client.Logout(ctx, &pb.LogoutRequest{Token: token})
	require.NoError(t, err)

	// validate should fail after logout
	_, err = env.client.ValidateToken(ctx, &pb.ValidateTokenRequest{Token: token})
	assert.Error(t, err)
}

func TestGetUser_Integration(t *testing.T) {
	env := setupTestEnv(t)
	ctx := context.Background()

	token := env.registerVerifyLogin("getuser@example.com", "getusertest", "pass123", t)

	// validate to get user id
	valResp, err := env.client.ValidateToken(ctx, &pb.ValidateTokenRequest{Token: token})
	require.NoError(t, err)

	getResp, err := env.client.GetUser(ctx, &pb.GetUserRequest{Id: valResp.User.Id})
	require.NoError(t, err)
	assert.Equal(t, "getusertest", getResp.User.Username)
}

func TestUpdateUser_Integration(t *testing.T) {
	env := setupTestEnv(t)
	ctx := context.Background()

	token := env.registerVerifyLogin("update@example.com", "updateuser", "pass123", t)

	valResp, err := env.client.ValidateToken(ctx, &pb.ValidateTokenRequest{Token: token})
	require.NoError(t, err)

	_, err = env.client.UpdateUser(ctx, &pb.UpdateUserRequest{
		Id:       valResp.User.Id,
		Username: "updatedname",
	})
	require.NoError(t, err)

	getResp, err := env.client.GetUser(ctx, &pb.GetUserRequest{Id: valResp.User.Id})
	require.NoError(t, err)
	assert.Equal(t, "updatedname", getResp.User.Username)
}

func TestDeleteUser_Integration(t *testing.T) {
	env := setupTestEnv(t)
	ctx := context.Background()

	token := env.registerVerifyLogin("delete@example.com", "deleteuser", "pass123", t)

	valResp, err := env.client.ValidateToken(ctx, &pb.ValidateTokenRequest{Token: token})
	require.NoError(t, err)

	_, err = env.client.DeleteUser(ctx, &pb.DeleteUserRequest{Id: valResp.User.Id})
	require.NoError(t, err)

	_, err = env.client.GetUser(ctx, &pb.GetUserRequest{Id: valResp.User.Id})
	assert.Error(t, err)
}

func TestListUsers_Integration(t *testing.T) {
	env := setupTestEnv(t)
	ctx := context.Background()

	env.registerVerifyLogin("list1@example.com", "listuser1", "pass123", t)
	env.registerVerifyLogin("list2@example.com", "listuser2", "pass123", t)

	resp, err := env.client.ListUsers(ctx, &pb.ListUsersRequest{Limit: 10, Offset: 0})
	require.NoError(t, err)
	assert.GreaterOrEqual(t, len(resp.Users), 2)
}
