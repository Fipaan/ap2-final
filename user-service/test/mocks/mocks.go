package mocks

import (
	"context"
	"time"

	"github.com/stretchr/testify/mock"
	"github.com/tolik-tachyon/AP2_Final/user-service/internal/domain"
)

// ── UserRepository ────────────────────────────────────────────────────────────

type MockUserRepository struct{ mock.Mock }

func (m *MockUserRepository) Create(ctx context.Context, u *domain.User) error {
	return m.Called(ctx, u).Error(0)
}
func (m *MockUserRepository) GetByID(ctx context.Context, id string) (*domain.User, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil { return nil, args.Error(1) }
	return args.Get(0).(*domain.User), args.Error(1)
}
func (m *MockUserRepository) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	args := m.Called(ctx, email)
	if args.Get(0) == nil { return nil, args.Error(1) }
	return args.Get(0).(*domain.User), args.Error(1)
}
func (m *MockUserRepository) GetByUsername(ctx context.Context, username string) (*domain.User, error) {
	args := m.Called(ctx, username)
	if args.Get(0) == nil { return nil, args.Error(1) }
	return args.Get(0).(*domain.User), args.Error(1)
}
func (m *MockUserRepository) Update(ctx context.Context, u *domain.User) error {
	return m.Called(ctx, u).Error(0)
}
func (m *MockUserRepository) Delete(ctx context.Context, id string) error {
	return m.Called(ctx, id).Error(0)
}
func (m *MockUserRepository) List(ctx context.Context, limit, offset int) ([]*domain.User, error) {
	args := m.Called(ctx, limit, offset)
	if args.Get(0) == nil { return nil, args.Error(1) }
	return args.Get(0).([]*domain.User), args.Error(1)
}

// ── LoginSessionRepository ────────────────────────────────────────────────────

type MockSessionRepository struct{ mock.Mock }

func (m *MockSessionRepository) Create(ctx context.Context, s *domain.LoginSession) error {
	return m.Called(ctx, s).Error(0)
}
func (m *MockSessionRepository) GetByToken(ctx context.Context, token string) (*domain.LoginSession, error) {
	args := m.Called(ctx, token)
	if args.Get(0) == nil { return nil, args.Error(1) }
	return args.Get(0).(*domain.LoginSession), args.Error(1)
}
func (m *MockSessionRepository) GetByUserID(ctx context.Context, userID string) ([]*domain.LoginSession, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil { return nil, args.Error(1) }
	return args.Get(0).([]*domain.LoginSession), args.Error(1)
}
func (m *MockSessionRepository) Delete(ctx context.Context, id string) error {
	return m.Called(ctx, id).Error(0)
}
func (m *MockSessionRepository) DeleteByUserID(ctx context.Context, userID string) error {
	return m.Called(ctx, userID).Error(0)
}

// ── RegistrationRepository ────────────────────────────────────────────────────

type MockRegistrationRepository struct{ mock.Mock }

func (m *MockRegistrationRepository) Create(ctx context.Context, r *domain.Registration) error {
	return m.Called(ctx, r).Error(0)
}
func (m *MockRegistrationRepository) GetByToken(ctx context.Context, token string) (*domain.Registration, error) {
	args := m.Called(ctx, token)
	if args.Get(0) == nil { return nil, args.Error(1) }
	return args.Get(0).(*domain.Registration), args.Error(1)
}
func (m *MockRegistrationRepository) GetByEmail(ctx context.Context, email string) (*domain.Registration, error) {
	args := m.Called(ctx, email)
	if args.Get(0) == nil { return nil, args.Error(1) }
	return args.Get(0).(*domain.Registration), args.Error(1)
}
func (m *MockRegistrationRepository) Delete(ctx context.Context, id string) error {
	return m.Called(ctx, id).Error(0)
}

// ── EmailSender ───────────────────────────────────────────────────────────────

type MockEmailSender struct{ mock.Mock }

func (m *MockEmailSender) SendVerification(to, username, token string) error {
	return m.Called(to, username, token).Error(0)
}

// ── EventPublisher ────────────────────────────────────────────────────────────

type MockEventPublisher struct{ mock.Mock }

func (m *MockEventPublisher) PublishUserRegistered(userID, email string) error {
	return m.Called(userID, email).Error(0)
}
func (m *MockEventPublisher) PublishUserDeleted(userID string) error {
	return m.Called(userID).Error(0)
}

// ── Cache ─────────────────────────────────────────────────────────────────────

type MockCache struct{ mock.Mock }

func (m *MockCache) Set(ctx context.Context, key string, value any, ttl time.Duration) error {
	return m.Called(ctx, key, value, ttl).Error(0)
}
func (m *MockCache) Get(ctx context.Context, key string) (string, error) {
	args := m.Called(ctx, key)
	return args.String(0), args.Error(1)
}
func (m *MockCache) Delete(ctx context.Context, key string) error {
	return m.Called(ctx, key).Error(0)
}
