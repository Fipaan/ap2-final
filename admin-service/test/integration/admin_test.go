package integration_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	pb "github.com/tolik-tachyon/AP2_Final/admin-service/proto/adminpb"
)

// ── Auth ──────────────────────────────────────────────────────────────────────

func TestAdminLoginLogout_Integration(t *testing.T) {
	env := setupTestEnv(t)
	ctx := context.Background()

	token := env.createAndLogin("admin@example.com", "adminuser", "securepass", t)
	assert.NotEmpty(t, token)

	_, err := env.client.Logout(ctx, &pb.LogoutRequest{Token: token})
	require.NoError(t, err)

	_, err = env.client.ValidateToken(ctx, &pb.ValidateTokenRequest{Token: token})
	assert.Error(t, err)
}

func TestAdminLogin_WrongPassword_Integration(t *testing.T) {
	env := setupTestEnv(t)
	ctx := context.Background()

	_, err := env.client.CreateAdmin(ctx, &pb.CreateAdminRequest{
		Email: "admin2@example.com", Username: "admin2", Password: "correctpass",
	})
	require.NoError(t, err)

	_, err = env.client.Login(ctx, &pb.LoginRequest{
		Email: "admin2@example.com", Password: "wrongpass",
	})
	assert.Error(t, err)
}

func TestValidateToken_Integration(t *testing.T) {
	env := setupTestEnv(t)
	ctx := context.Background()

	token := env.createAndLogin("val@example.com", "valuser", "pass123", t)

	resp, err := env.client.ValidateToken(ctx, &pb.ValidateTokenRequest{Token: token})
	require.NoError(t, err)
	assert.Equal(t, "valuser", resp.Admin.Username)
}

// ── Admin CRUD ────────────────────────────────────────────────────────────────

func TestGetAdmin_Integration(t *testing.T) {
	env := setupTestEnv(t)
	ctx := context.Background()

	token := env.createAndLogin("get@example.com", "getadmin", "pass123", t)

	valResp, err := env.client.ValidateToken(ctx, &pb.ValidateTokenRequest{Token: token})
	require.NoError(t, err)

	getResp, err := env.client.GetAdmin(ctx, &pb.GetAdminRequest{Id: valResp.Admin.Id})
	require.NoError(t, err)
	assert.Equal(t, "getadmin", getResp.Admin.Username)
}

func TestListAdmins_Integration(t *testing.T) {
	env := setupTestEnv(t)
	ctx := context.Background()

	env.createAndLogin("list1@example.com", "listadmin1", "pass123", t)
	env.createAndLogin("list2@example.com", "listadmin2", "pass123", t)

	resp, err := env.client.ListAdmins(ctx, &pb.ListAdminsRequest{Limit: 10, Offset: 0})
	require.NoError(t, err)
	assert.GreaterOrEqual(t, len(resp.Admins), 2)
}

// ── Fandom Approval ───────────────────────────────────────────────────────────

func TestApproveFandom_Integration(t *testing.T) {
	env := setupTestEnv(t)
	ctx := context.Background()

	token := env.createAndLogin("approve@example.com", "approveadmin", "pass123", t)
	valResp, err := env.client.ValidateToken(ctx, &pb.ValidateTokenRequest{Token: token})
	require.NoError(t, err)

	_, err = env.client.ApproveFandom(ctx, &pb.ApproveFandomRequest{
		FandomId: "fandom-1", AdminId: valResp.Admin.Id,
	})
	require.NoError(t, err)

	listResp, err := env.client.ListApprovals(ctx, &pb.ListApprovalsRequest{Limit: 10, Offset: 0})
	require.NoError(t, err)
	require.Len(t, listResp.Approvals, 1)
	assert.True(t, listResp.Approvals[0].Approved)
}

func TestRejectFandom_Integration(t *testing.T) {
	env := setupTestEnv(t)
	ctx := context.Background()

	token := env.createAndLogin("reject@example.com", "rejectadmin", "pass123", t)
	valResp, err := env.client.ValidateToken(ctx, &pb.ValidateTokenRequest{Token: token})
	require.NoError(t, err)

	_, err = env.client.RejectFandom(ctx, &pb.RejectFandomRequest{
		FandomId: "fandom-2", AdminId: valResp.Admin.Id,
	})
	require.NoError(t, err)

	listResp, err := env.client.ListApprovals(ctx, &pb.ListApprovalsRequest{Limit: 10, Offset: 0})
	require.NoError(t, err)
	require.Len(t, listResp.Approvals, 1)
	assert.False(t, listResp.Approvals[0].Approved)
}

// ── Moderation ────────────────────────────────────────────────────────────────

func TestDeleteUser_Integration(t *testing.T) {
	env := setupTestEnv(t)
	ctx := context.Background()

	token := env.createAndLogin("mod@example.com", "modadmin", "pass123", t)
	valResp, err := env.client.ValidateToken(ctx, &pb.ValidateTokenRequest{Token: token})
	require.NoError(t, err)

	_, err = env.client.DeleteUser(ctx, &pb.DeleteUserRequest{
		AdminId: valResp.Admin.Id, UserId: "user-to-delete", Reason: "spam",
	})
	require.NoError(t, err)

	actionsResp, err := env.client.ListActions(ctx, &pb.ListActionsRequest{Limit: 10, Offset: 0})
	require.NoError(t, err)
	require.Len(t, actionsResp.Actions, 1)
	assert.Equal(t, "user", actionsResp.Actions[0].TargetType)
}

func TestDeleteMessage_Integration(t *testing.T) {
	env := setupTestEnv(t)
	ctx := context.Background()

	token := env.createAndLogin("modmsg@example.com", "modmsgadmin", "pass123", t)
	valResp, err := env.client.ValidateToken(ctx, &pb.ValidateTokenRequest{Token: token})
	require.NoError(t, err)

	_, err = env.client.DeleteMessage(ctx, &pb.DeleteMessageRequest{
		AdminId: valResp.Admin.Id, MessageId: "msg-to-delete", Reason: "inappropriate",
	})
	require.NoError(t, err)

	actionsResp, err := env.client.ListActions(ctx, &pb.ListActionsRequest{Limit: 10, Offset: 0})
	require.NoError(t, err)
	require.Len(t, actionsResp.Actions, 1)
	assert.Equal(t, "message", actionsResp.Actions[0].TargetType)
}
