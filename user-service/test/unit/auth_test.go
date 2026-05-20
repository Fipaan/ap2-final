package unit_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"golang.org/x/crypto/bcrypt"

	"github.com/tolik-tachyon/AP2_Final/user-service/internal/domain"
	"github.com/tolik-tachyon/AP2_Final/user-service/internal/usecase"
	"github.com/tolik-tachyon/AP2_Final/user-service/test/mocks"
)

const (
	testSecret  = "test-secret"
	testExpireH = 72
)

func newAuthUC(
	userRepo *mocks.MockUserRepository,
	sessRepo *mocks.MockSessionRepository,
	regRepo  *mocks.MockRegistrationRepository,
	email    *mocks.MockEmailSender,
	pub      *mocks.MockEventPublisher,
) domain.AuthUsecase {
	return usecase.NewAuthUsecase(userRepo, sessRepo, regRepo, email, pub, testSecret, testExpireH)
}

// ── Register ──────────────────────────────────────────────────────────────────

func TestRegister_Success(t *testing.T) {
	userRepo := &mocks.MockUserRepository{}
	sessRepo := &mocks.MockSessionRepository{}
	regRepo  := &mocks.MockRegistrationRepository{}
	email    := &mocks.MockEmailSender{}
	pub      := &mocks.MockEventPublisher{}

	userRepo.On("GetByEmail",    mock.Anything, "test@example.com").Return(nil, errors.New("not found"))
	userRepo.On("GetByUsername", mock.Anything, "testuser").Return(nil, errors.New("not found"))
	userRepo.On("Create",        mock.Anything, mock.AnythingOfType("*domain.User")).Return(nil)
	regRepo.On("Create",         mock.Anything, mock.AnythingOfType("*domain.Registration")).Return(nil)
	email.On("SendVerification", "test@example.com", "testuser", mock.AnythingOfType("string")).Return(nil)
	pub.On("PublishUserRegistered", mock.AnythingOfType("string"), "test@example.com").Return(nil)

	uc := newAuthUC(userRepo, sessRepo, regRepo, email, pub)
	err := uc.Register(context.Background(), "test@example.com", "testuser", "password123")

	assert.NoError(t, err)
	userRepo.AssertExpectations(t)
	email.AssertExpectations(t)
}

func TestRegister_DuplicateEmail(t *testing.T) {
	userRepo := &mocks.MockUserRepository{}
	sessRepo := &mocks.MockSessionRepository{}
	regRepo  := &mocks.MockRegistrationRepository{}
	email    := &mocks.MockEmailSender{}
	pub      := &mocks.MockEventPublisher{}

	userRepo.On("GetByEmail", mock.Anything, "test@example.com").Return(&domain.User{ID: "existing"}, nil)

	uc := newAuthUC(userRepo, sessRepo, regRepo, email, pub)
	err := uc.Register(context.Background(), "test@example.com", "testuser", "password123")

	assert.ErrorContains(t, err, "email already in use")
	email.AssertNotCalled(t, "SendVerification")
}

func TestRegister_DuplicateUsername(t *testing.T) {
	userRepo := &mocks.MockUserRepository{}
	sessRepo := &mocks.MockSessionRepository{}
	regRepo  := &mocks.MockRegistrationRepository{}
	email    := &mocks.MockEmailSender{}
	pub      := &mocks.MockEventPublisher{}

	userRepo.On("GetByEmail",    mock.Anything, "test@example.com").Return(nil, errors.New("not found"))
	userRepo.On("GetByUsername", mock.Anything, "testuser").Return(&domain.User{ID: "existing"}, nil)

	uc := newAuthUC(userRepo, sessRepo, regRepo, email, pub)
	err := uc.Register(context.Background(), "test@example.com", "testuser", "password123")

	assert.ErrorContains(t, err, "username already in use")
}

// ── Login ─────────────────────────────────────────────────────────────────────

func TestLogin_Success(t *testing.T) {
	userRepo := &mocks.MockUserRepository{}
	sessRepo := &mocks.MockSessionRepository{}
	regRepo  := &mocks.MockRegistrationRepository{}
	email    := &mocks.MockEmailSender{}
	pub      := &mocks.MockEventPublisher{}

	hash, _ := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)
	user := &domain.User{
		ID:           "user-1",
		Email:        "test@example.com",
		PasswordHash: string(hash),
		IsVerified:   true,
	}

	userRepo.On("GetByEmail", mock.Anything, "test@example.com").Return(user, nil)
	sessRepo.On("Create",     mock.Anything, mock.AnythingOfType("*domain.LoginSession")).Return(nil)

	uc := newAuthUC(userRepo, sessRepo, regRepo, email, pub)
	sess, err := uc.Login(context.Background(), "test@example.com", "password123")

	assert.NoError(t, err)
	assert.NotEmpty(t, sess.Token)
	assert.Equal(t, "user-1", sess.UserID)
}

func TestLogin_WrongPassword(t *testing.T) {
	userRepo := &mocks.MockUserRepository{}
	sessRepo := &mocks.MockSessionRepository{}
	regRepo  := &mocks.MockRegistrationRepository{}
	email    := &mocks.MockEmailSender{}
	pub      := &mocks.MockEventPublisher{}

	hash, _ := bcrypt.GenerateFromPassword([]byte("correctpassword"), bcrypt.DefaultCost)
	user := &domain.User{ID: "user-1", Email: "test@example.com", PasswordHash: string(hash), IsVerified: true}

	userRepo.On("GetByEmail", mock.Anything, "test@example.com").Return(user, nil)

	uc := newAuthUC(userRepo, sessRepo, regRepo, email, pub)
	_, err := uc.Login(context.Background(), "test@example.com", "wrongpassword")

	assert.ErrorContains(t, err, "invalid credentials")
	sessRepo.AssertNotCalled(t, "Create")
}

func TestLogin_NotVerified(t *testing.T) {
	userRepo := &mocks.MockUserRepository{}
	sessRepo := &mocks.MockSessionRepository{}
	regRepo  := &mocks.MockRegistrationRepository{}
	email    := &mocks.MockEmailSender{}
	pub      := &mocks.MockEventPublisher{}

	hash, _ := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)
	user := &domain.User{ID: "user-1", Email: "test@example.com", PasswordHash: string(hash), IsVerified: false}

	userRepo.On("GetByEmail", mock.Anything, "test@example.com").Return(user, nil)

	uc := newAuthUC(userRepo, sessRepo, regRepo, email, pub)
	_, err := uc.Login(context.Background(), "test@example.com", "password123")

	assert.ErrorContains(t, err, "email not verified")
}

// ── Logout ────────────────────────────────────────────────────────────────────

func TestLogout_Success(t *testing.T) {
	userRepo := &mocks.MockUserRepository{}
	sessRepo := &mocks.MockSessionRepository{}
	regRepo  := &mocks.MockRegistrationRepository{}
	email    := &mocks.MockEmailSender{}
	pub      := &mocks.MockEventPublisher{}

	sess := &domain.LoginSession{ID: "sess-1", UserID: "user-1", Token: "some-token"}
	sessRepo.On("GetByToken", mock.Anything, "some-token").Return(sess, nil)
	sessRepo.On("Delete",     mock.Anything, "sess-1").Return(nil)

	uc := newAuthUC(userRepo, sessRepo, regRepo, email, pub)
	err := uc.Logout(context.Background(), "some-token")

	assert.NoError(t, err)
	sessRepo.AssertExpectations(t)
}

// ── ValidateToken ─────────────────────────────────────────────────────────────

func TestValidateToken_Expired(t *testing.T) {
	userRepo := &mocks.MockUserRepository{}
	sessRepo := &mocks.MockSessionRepository{}
	regRepo  := &mocks.MockRegistrationRepository{}
	email    := &mocks.MockEmailSender{}
	pub      := &mocks.MockEventPublisher{}

	sess := &domain.LoginSession{
		ID:        "sess-1",
		UserID:    "user-1",
		Token:     "expired-token",
		ExpiresAt: time.Now().Add(-1 * time.Hour), // already expired
	}
	sessRepo.On("GetByToken", mock.Anything, "expired-token").Return(sess, nil)
	sessRepo.On("Delete",     mock.Anything, "sess-1").Return(nil)

	uc := newAuthUC(userRepo, sessRepo, regRepo, email, pub)
	_, err := uc.ValidateToken(context.Background(), "expired-token")

	assert.ErrorContains(t, err, "token expired")
}

// ── VerifyEmail ───────────────────────────────────────────────────────────────

func TestVerifyEmail_Success(t *testing.T) {
	userRepo := &mocks.MockUserRepository{}
	sessRepo := &mocks.MockSessionRepository{}
	regRepo  := &mocks.MockRegistrationRepository{}
	email    := &mocks.MockEmailSender{}
	pub      := &mocks.MockEventPublisher{}

	reg := &domain.Registration{
		ID:        "user-1",
		Token:     "verify-token",
		ExpiresAt: time.Now().Add(1 * time.Hour),
	}
	user := &domain.User{ID: "user-1", IsVerified: false}

	regRepo.On("GetByToken", mock.Anything, "verify-token").Return(reg, nil)
	userRepo.On("GetByID",   mock.Anything, "user-1").Return(user, nil)
	userRepo.On("Update",    mock.Anything, mock.AnythingOfType("*domain.User")).Return(nil)
	regRepo.On("Delete",     mock.Anything, "user-1").Return(nil)

	uc := newAuthUC(userRepo, sessRepo, regRepo, email, pub)
	err := uc.VerifyEmail(context.Background(), "verify-token")

	assert.NoError(t, err)
	assert.True(t, user.IsVerified)
}

func TestVerifyEmail_ExpiredToken(t *testing.T) {
	userRepo := &mocks.MockUserRepository{}
	sessRepo := &mocks.MockSessionRepository{}
	regRepo  := &mocks.MockRegistrationRepository{}
	email    := &mocks.MockEmailSender{}
	pub      := &mocks.MockEventPublisher{}

	reg := &domain.Registration{
		ID:        "user-1",
		Token:     "expired-token",
		ExpiresAt: time.Now().Add(-1 * time.Hour),
	}
	regRepo.On("GetByToken", mock.Anything, "expired-token").Return(reg, nil)

	uc := newAuthUC(userRepo, sessRepo, regRepo, email, pub)
	err := uc.VerifyEmail(context.Background(), "expired-token")

	assert.ErrorContains(t, err, "token expired")
}
