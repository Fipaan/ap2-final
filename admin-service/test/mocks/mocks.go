package mocks

import (
	"context"
	"time"

	"github.com/stretchr/testify/mock"
	"github.com/tolik-tachyon/AP2_Final/admin-service/internal/domain"
)

// ── AdminRepository ───────────────────────────────────────────────────────────

type MockAdminRepository struct{ mock.Mock }

func (m *MockAdminRepository) Create(ctx context.Context, a *domain.Admin) error {
	return m.Called(ctx, a).Error(0)
}
func (m *MockAdminRepository) GetByID(ctx context.Context, id string) (*domain.Admin, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil { return nil, args.Error(1) }
	return args.Get(0).(*domain.Admin), args.Error(1)
}
func (m *MockAdminRepository) GetByEmail(ctx context.Context, email string) (*domain.Admin, error) {
	args := m.Called(ctx, email)
	if args.Get(0) == nil { return nil, args.Error(1) }
	return args.Get(0).(*domain.Admin), args.Error(1)
}
func (m *MockAdminRepository) List(ctx context.Context, limit, offset int) ([]*domain.Admin, error) {
	args := m.Called(ctx, limit, offset)
	if args.Get(0) == nil { return nil, args.Error(1) }
	return args.Get(0).([]*domain.Admin), args.Error(1)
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
func (m *MockSessionRepository) Delete(ctx context.Context, id string) error {
	return m.Called(ctx, id).Error(0)
}

// ── FandomApprovalRepository ──────────────────────────────────────────────────

type MockFandomApprovalRepository struct{ mock.Mock }

func (m *MockFandomApprovalRepository) Create(ctx context.Context, f *domain.FandomApproval) error {
	return m.Called(ctx, f).Error(0)
}
func (m *MockFandomApprovalRepository) GetByFandomID(ctx context.Context, fandomID string) (*domain.FandomApproval, error) {
	args := m.Called(ctx, fandomID)
	if args.Get(0) == nil { return nil, args.Error(1) }
	return args.Get(0).(*domain.FandomApproval), args.Error(1)
}
func (m *MockFandomApprovalRepository) List(ctx context.Context, limit, offset int) ([]*domain.FandomApproval, error) {
	args := m.Called(ctx, limit, offset)
	if args.Get(0) == nil { return nil, args.Error(1) }
	return args.Get(0).([]*domain.FandomApproval), args.Error(1)
}

// ── ModerationRepository ──────────────────────────────────────────────────────

type MockModerationRepository struct{ mock.Mock }

func (m *MockModerationRepository) Create(ctx context.Context, a *domain.ModerationAction) error {
	return m.Called(ctx, a).Error(0)
}
func (m *MockModerationRepository) List(ctx context.Context, limit, offset int) ([]*domain.ModerationAction, error) {
	args := m.Called(ctx, limit, offset)
	if args.Get(0) == nil { return nil, args.Error(1) }
	return args.Get(0).([]*domain.ModerationAction), args.Error(1)
}

// ── EventPublisher ────────────────────────────────────────────────────────────

type MockEventPublisher struct{ mock.Mock }

func (m *MockEventPublisher) PublishFandomApproved(fandomID string) error {
	return m.Called(fandomID).Error(0)
}
func (m *MockEventPublisher) PublishFandomRejected(fandomID string) error {
	return m.Called(fandomID).Error(0)
}
func (m *MockEventPublisher) PublishUserDeleted(userID string) error {
	return m.Called(userID).Error(0)
}
func (m *MockEventPublisher) PublishMessageDeleted(messageID string) error {
	return m.Called(messageID).Error(0)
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
