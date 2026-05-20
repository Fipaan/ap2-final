package unit_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/tolik-tachyon/AP2_Final/user-service/internal/domain"
	"github.com/tolik-tachyon/AP2_Final/user-service/internal/usecase"
	"github.com/tolik-tachyon/AP2_Final/user-service/test/mocks"
)

func newUserUC(userRepo *mocks.MockUserRepository, pub *mocks.MockEventPublisher) domain.UserUsecase {
	return usecase.NewUserUsecase(userRepo, pub)
}

func TestGetUser_Success(t *testing.T) {
	userRepo := &mocks.MockUserRepository{}
	pub      := &mocks.MockEventPublisher{}

	user := &domain.User{ID: "user-1", Username: "testuser", Email: "test@example.com"}
	userRepo.On("GetByID", mock.Anything, "user-1").Return(user, nil)

	uc := newUserUC(userRepo, pub)
	result, err := uc.GetUser(context.Background(), "user-1")

	assert.NoError(t, err)
	assert.Equal(t, "user-1", result.ID)
}

func TestGetUser_NotFound(t *testing.T) {
	userRepo := &mocks.MockUserRepository{}
	pub      := &mocks.MockEventPublisher{}

	userRepo.On("GetByID", mock.Anything, "missing").Return(nil, errors.New("not found"))

	uc := newUserUC(userRepo, pub)
	_, err := uc.GetUser(context.Background(), "missing")

	assert.Error(t, err)
}

func TestUpdateUser_Success(t *testing.T) {
	userRepo := &mocks.MockUserRepository{}
	pub      := &mocks.MockEventPublisher{}

	user := &domain.User{ID: "user-1", Username: "updated"}
	userRepo.On("Update", mock.Anything, user).Return(nil)

	uc := newUserUC(userRepo, pub)
	err := uc.UpdateUser(context.Background(), user)

	assert.NoError(t, err)
}

func TestDeleteUser_Success(t *testing.T) {
	userRepo := &mocks.MockUserRepository{}
	pub      := &mocks.MockEventPublisher{}

	userRepo.On("Delete", mock.Anything, "user-1").Return(nil)
	pub.On("PublishUserDeleted", "user-1").Return(nil)

	uc := newUserUC(userRepo, pub)
	err := uc.DeleteUser(context.Background(), "user-1")

	assert.NoError(t, err)
	pub.AssertCalled(t, "PublishUserDeleted", "user-1")
}

func TestDeleteUser_RepoError(t *testing.T) {
	userRepo := &mocks.MockUserRepository{}
	pub      := &mocks.MockEventPublisher{}

	userRepo.On("Delete", mock.Anything, "user-1").Return(errors.New("db error"))

	uc := newUserUC(userRepo, pub)
	err := uc.DeleteUser(context.Background(), "user-1")

	assert.Error(t, err)
	pub.AssertNotCalled(t, "PublishUserDeleted")
}

func TestListUsers_Success(t *testing.T) {
	userRepo := &mocks.MockUserRepository{}
	pub      := &mocks.MockEventPublisher{}

	users := []*domain.User{
		{ID: "user-1"},
		{ID: "user-2"},
	}
	userRepo.On("List", mock.Anything, 10, 0).Return(users, nil)

	uc := newUserUC(userRepo, pub)
	result, err := uc.ListUsers(context.Background(), 10, 0)

	assert.NoError(t, err)
	assert.Len(t, result, 2)
}
