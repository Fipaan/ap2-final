package unit_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/tolik-tachyon/AP2_Final/admin-service/internal/domain"
	"github.com/tolik-tachyon/AP2_Final/admin-service/internal/usecase"
	"github.com/tolik-tachyon/AP2_Final/admin-service/test/mocks"
)

// ── Fandom Approval ───────────────────────────────────────────────────────────

func TestApproveFandom_Success(t *testing.T) {
	repo := &mocks.MockFandomApprovalRepository{}
	pub  := &mocks.MockEventPublisher{}

	repo.On("Create", mock.Anything, mock.AnythingOfType("*domain.FandomApproval")).Return(nil)
	pub.On("PublishFandomApproved", "fandom-1").Return(nil)

	uc := usecase.NewFandomApprovalUsecase(repo, pub)
	err := uc.ApproveFandom(context.Background(), "fandom-1", "admin-1")

	assert.NoError(t, err)
	pub.AssertCalled(t, "PublishFandomApproved", "fandom-1")
}

func TestApproveFandom_RepoError(t *testing.T) {
	repo := &mocks.MockFandomApprovalRepository{}
	pub  := &mocks.MockEventPublisher{}

	repo.On("Create", mock.Anything, mock.AnythingOfType("*domain.FandomApproval")).Return(errors.New("db error"))

	uc := usecase.NewFandomApprovalUsecase(repo, pub)
	err := uc.ApproveFandom(context.Background(), "fandom-1", "admin-1")

	assert.Error(t, err)
	pub.AssertNotCalled(t, "PublishFandomApproved")
}

func TestRejectFandom_Success(t *testing.T) {
	repo := &mocks.MockFandomApprovalRepository{}
	pub  := &mocks.MockEventPublisher{}

	repo.On("Create", mock.Anything, mock.AnythingOfType("*domain.FandomApproval")).Return(nil)
	pub.On("PublishFandomRejected", "fandom-1").Return(nil)

	uc := usecase.NewFandomApprovalUsecase(repo, pub)
	err := uc.RejectFandom(context.Background(), "fandom-1", "admin-1")

	assert.NoError(t, err)
	pub.AssertCalled(t, "PublishFandomRejected", "fandom-1")
}

func TestListApprovals_Success(t *testing.T) {
	repo := &mocks.MockFandomApprovalRepository{}
	pub  := &mocks.MockEventPublisher{}

	approvals := []*domain.FandomApproval{
		{ID: "a-1", FandomID: "fandom-1", Approved: true},
		{ID: "a-2", FandomID: "fandom-2", Approved: false},
	}
	repo.On("List", mock.Anything, 10, 0).Return(approvals, nil)

	uc := usecase.NewFandomApprovalUsecase(repo, pub)
	result, err := uc.ListApprovals(context.Background(), 10, 0)

	assert.NoError(t, err)
	assert.Len(t, result, 2)
}

// ── Moderation ────────────────────────────────────────────────────────────────

func TestDeleteUser_Success(t *testing.T) {
	repo := &mocks.MockModerationRepository{}
	pub  := &mocks.MockEventPublisher{}

	repo.On("Create", mock.Anything, mock.AnythingOfType("*domain.ModerationAction")).Return(nil)
	pub.On("PublishUserDeleted", "user-1").Return(nil)

	uc := usecase.NewModerationUsecase(repo, pub)
	err := uc.DeleteUser(context.Background(), "admin-1", "user-1", "spam")

	assert.NoError(t, err)
	pub.AssertCalled(t, "PublishUserDeleted", "user-1")
}

func TestDeleteUser_RepoError(t *testing.T) {
	repo := &mocks.MockModerationRepository{}
	pub  := &mocks.MockEventPublisher{}

	repo.On("Create", mock.Anything, mock.AnythingOfType("*domain.ModerationAction")).Return(errors.New("db error"))

	uc := usecase.NewModerationUsecase(repo, pub)
	err := uc.DeleteUser(context.Background(), "admin-1", "user-1", "spam")

	assert.Error(t, err)
	pub.AssertNotCalled(t, "PublishUserDeleted")
}

func TestDeleteMessage_Success(t *testing.T) {
	repo := &mocks.MockModerationRepository{}
	pub  := &mocks.MockEventPublisher{}

	repo.On("Create", mock.Anything, mock.AnythingOfType("*domain.ModerationAction")).Return(nil)
	pub.On("PublishMessageDeleted", "msg-1").Return(nil)

	uc := usecase.NewModerationUsecase(repo, pub)
	err := uc.DeleteMessage(context.Background(), "admin-1", "msg-1", "inappropriate")

	assert.NoError(t, err)
	pub.AssertCalled(t, "PublishMessageDeleted", "msg-1")
}

func TestListActions_Success(t *testing.T) {
	repo := &mocks.MockModerationRepository{}
	pub  := &mocks.MockEventPublisher{}

	actions := []*domain.ModerationAction{
		{ID: "act-1", TargetType: "user",    TargetID: "user-1"},
		{ID: "act-2", TargetType: "message", TargetID: "msg-1"},
	}
	repo.On("List", mock.Anything, 10, 0).Return(actions, nil)

	uc := usecase.NewModerationUsecase(repo, pub)
	result, err := uc.ListActions(context.Background(), 10, 0)

	assert.NoError(t, err)
	assert.Len(t, result, 2)
}

// ── Admin CRUD ────────────────────────────────────────────────────────────────

func TestCreateAdmin_Success(t *testing.T) {
	repo := &mocks.MockAdminRepository{}

	repo.On("Create", mock.Anything, mock.AnythingOfType("*domain.Admin")).Return(nil)

	uc := usecase.NewAdminUsecase(repo)
	admin, err := uc.CreateAdmin(context.Background(), "admin@example.com", "newadmin", "securepass")

	assert.NoError(t, err)
	assert.Equal(t, "admin@example.com", admin.Email)
	assert.NotEmpty(t, admin.ID)
}

func TestGetAdmin_Success(t *testing.T) {
	repo := &mocks.MockAdminRepository{}

	expected := &domain.Admin{ID: "admin-1", Username: "admin"}
	repo.On("GetByID", mock.Anything, "admin-1").Return(expected, nil)

	uc := usecase.NewAdminUsecase(repo)
	result, err := uc.GetAdmin(context.Background(), "admin-1")

	assert.NoError(t, err)
	assert.Equal(t, "admin-1", result.ID)
}

func TestListAdmins_Success(t *testing.T) {
	repo := &mocks.MockAdminRepository{}

	admins := []*domain.Admin{{ID: "admin-1"}, {ID: "admin-2"}}
	repo.On("List", mock.Anything, 10, 0).Return(admins, nil)

	uc := usecase.NewAdminUsecase(repo)
	result, err := uc.ListAdmins(context.Background(), 10, 0)

	assert.NoError(t, err)
	assert.Len(t, result, 2)
}
