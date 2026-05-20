package unit_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"golang.org/x/crypto/bcrypt"

	"github.com/tolik-tachyon/AP2_Final/admin-service/internal/domain"
	"github.com/tolik-tachyon/AP2_Final/admin-service/internal/usecase"
	"github.com/tolik-tachyon/AP2_Final/admin-service/test/mocks"
)

const (
	testSecret  = "test-secret"
	testExpireH = 72
)

func newAuthUC(adminRepo *mocks.MockAdminRepository, sessRepo *mocks.MockSessionRepository) domain.AdminAuthUsecase {
	return usecase.NewAdminAuthUsecase(adminRepo, sessRepo, testSecret, testExpireH)
}

func TestAdminLogin_Success(t *testing.T) {
	adminRepo := &mocks.MockAdminRepository{}
	sessRepo  := &mocks.MockSessionRepository{}

	hash, _ := bcrypt.GenerateFromPassword([]byte("adminpass"), bcrypt.DefaultCost)
	admin := &domain.Admin{ID: "admin-1", Email: "admin@example.com", PasswordHash: string(hash)}

	adminRepo.On("GetByEmail", mock.Anything, "admin@example.com").Return(admin, nil)
	sessRepo.On("Create", mock.Anything, mock.AnythingOfType("*domain.LoginSession")).Return(nil)

	uc := newAuthUC(adminRepo, sessRepo)
	sess, err := uc.Login(context.Background(), "admin@example.com", "adminpass")

	assert.NoError(t, err)
	assert.NotEmpty(t, sess.Token)
	assert.Equal(t, "admin-1", sess.AdminID)
}

func TestAdminLogin_WrongPassword(t *testing.T) {
	adminRepo := &mocks.MockAdminRepository{}
	sessRepo  := &mocks.MockSessionRepository{}

	hash, _ := bcrypt.GenerateFromPassword([]byte("correctpass"), bcrypt.DefaultCost)
	admin := &domain.Admin{ID: "admin-1", Email: "admin@example.com", PasswordHash: string(hash)}

	adminRepo.On("GetByEmail", mock.Anything, "admin@example.com").Return(admin, nil)

	uc := newAuthUC(adminRepo, sessRepo)
	_, err := uc.Login(context.Background(), "admin@example.com", "wrongpass")

	assert.ErrorContains(t, err, "invalid credentials")
	sessRepo.AssertNotCalled(t, "Create")
}

func TestAdminLogin_NotFound(t *testing.T) {
	adminRepo := &mocks.MockAdminRepository{}
	sessRepo  := &mocks.MockSessionRepository{}

	adminRepo.On("GetByEmail", mock.Anything, "nobody@example.com").Return(nil, errors.New("not found"))

	uc := newAuthUC(adminRepo, sessRepo)
	_, err := uc.Login(context.Background(), "nobody@example.com", "pass")

	assert.ErrorContains(t, err, "invalid credentials")
}

func TestAdminLogout_Success(t *testing.T) {
	adminRepo := &mocks.MockAdminRepository{}
	sessRepo  := &mocks.MockSessionRepository{}

	sess := &domain.LoginSession{ID: "sess-1", AdminID: "admin-1", Token: "some-token"}
	sessRepo.On("GetByToken", mock.Anything, "some-token").Return(sess, nil)
	sessRepo.On("Delete", mock.Anything, "sess-1").Return(nil)

	uc := newAuthUC(adminRepo, sessRepo)
	err := uc.Logout(context.Background(), "some-token")

	assert.NoError(t, err)
	sessRepo.AssertExpectations(t)
}

func TestAdminLogout_InvalidToken(t *testing.T) {
	adminRepo := &mocks.MockAdminRepository{}
	sessRepo  := &mocks.MockSessionRepository{}

	sessRepo.On("GetByToken", mock.Anything, "bad-token").Return(nil, errors.New("not found"))

	uc := newAuthUC(adminRepo, sessRepo)
	err := uc.Logout(context.Background(), "bad-token")

	assert.ErrorContains(t, err, "session not found")
}

func TestAdminValidateToken_Expired(t *testing.T) {
	adminRepo := &mocks.MockAdminRepository{}
	sessRepo  := &mocks.MockSessionRepository{}

	sess := &domain.LoginSession{
		ID:        "sess-1",
		AdminID:   "admin-1",
		Token:     "expired-token",
		ExpiresAt: time.Now().Add(-1 * time.Hour),
	}
	sessRepo.On("GetByToken", mock.Anything, "expired-token").Return(sess, nil)
	sessRepo.On("Delete", mock.Anything, "sess-1").Return(nil)

	uc := newAuthUC(adminRepo, sessRepo)
	_, err := uc.ValidateToken(context.Background(), "expired-token")

	assert.ErrorContains(t, err, "token expired")
}
