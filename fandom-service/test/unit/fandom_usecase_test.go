package unit_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/tolik-tachyon/AP2_Final/fandom-service/internal/domain"
	uc "github.com/tolik-tachyon/AP2_Final/fandom-service/internal/usecase"
)

// ── Mocks ─────────────────────────────────────────────────────────────────────

type mockFandomRepo struct{ mock.Mock }

func (m *mockFandomRepo) Create(ctx context.Context, f *domain.Fandom) error {
	return m.Called(ctx, f).Error(0)
}
func (m *mockFandomRepo) GetByID(ctx context.Context, id string) (*domain.Fandom, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Fandom), args.Error(1)
}
func (m *mockFandomRepo) List(ctx context.Context, page, limit int) ([]*domain.Fandom, int, error) {
	args := m.Called(ctx, page, limit)
	return args.Get(0).([]*domain.Fandom), args.Int(1), args.Error(2)
}
func (m *mockFandomRepo) Update(ctx context.Context, f *domain.Fandom) error {
	return m.Called(ctx, f).Error(0)
}
func (m *mockFandomRepo) Delete(ctx context.Context, id string) error {
	return m.Called(ctx, id).Error(0)
}

type mockCache struct{ mock.Mock }

func (m *mockCache) Set(ctx context.Context, key string, value any, ttl int) error {
	return m.Called(ctx, key, value, ttl).Error(0)
}
func (m *mockCache) Get(ctx context.Context, key string, dest any) error {
	return m.Called(ctx, key, dest).Error(0)
}
func (m *mockCache) Delete(ctx context.Context, key string) error {
	return m.Called(ctx, key).Error(0)
}

type mockPublisher struct{ mock.Mock }

func (m *mockPublisher) Publish(subject string, payload any) error {
	return m.Called(subject, payload).Error(0)
}

// ── Tests ─────────────────────────────────────────────────────────────────────

func TestFandomUsecase_Create_Success(t *testing.T) {
	repo := new(mockFandomRepo)
	cache := new(mockCache)
	pub := new(mockPublisher)

	repo.On("Create", mock.Anything, mock.AnythingOfType("*domain.Fandom")).Return(nil)
	pub.On("Publish", "fandom.created", mock.Anything).Return(nil)

	u := uc.NewFandomUsecase(repo, cache, pub)
	f, err := u.Create(context.Background(), "Naruto", "Naruto fandom", "", "user-1")

	assert.NoError(t, err)
	assert.NotEmpty(t, f.ID)
	assert.Equal(t, "Naruto", f.Name)
	assert.False(t, f.Approved) // new fandom is not approved by default
	repo.AssertExpectations(t)
}

func TestFandomUsecase_Create_RepoError(t *testing.T) {
	repo := new(mockFandomRepo)
	cache := new(mockCache)
	pub := new(mockPublisher)

	repo.On("Create", mock.Anything, mock.Anything).Return(errors.New("db error"))

	u := uc.NewFandomUsecase(repo, cache, pub)
	_, err := u.Create(context.Background(), "Test", "", "", "user-1")

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "db error")
}

func TestFandomUsecase_GetByID_CacheHit(t *testing.T) {
	repo := new(mockFandomRepo)
	cache := new(mockCache)
	pub := new(mockPublisher)

	existing := &domain.Fandom{ID: "fandom-1", Name: "One Piece", CreatedAt: time.Now()}
	cache.On("Get", mock.Anything, "fandom:fandom-1", mock.Anything).
		Run(func(args mock.Arguments) {
			dest := args.Get(2).(*domain.Fandom)
			*dest = *existing
		}).Return(nil)

	u := uc.NewFandomUsecase(repo, cache, pub)
	f, err := u.GetByID(context.Background(), "fandom-1")

	assert.NoError(t, err)
	assert.Equal(t, "One Piece", f.Name)
	repo.AssertNotCalled(t, "GetByID") // repo should NOT be called on cache hit
}

func TestFandomUsecase_GetByID_CacheMiss(t *testing.T) {
	repo := new(mockFandomRepo)
	cache := new(mockCache)
	pub := new(mockPublisher)

	existing := &domain.Fandom{ID: "fandom-1", Name: "Bleach", CreatedAt: time.Now()}
	cache.On("Get", mock.Anything, "fandom:fandom-1", mock.Anything).Return(errors.New("miss"))
	repo.On("GetByID", mock.Anything, "fandom-1").Return(existing, nil)
	cache.On("Set", mock.Anything, "fandom:fandom-1", mock.Anything, 300).Return(nil)

	u := uc.NewFandomUsecase(repo, cache, pub)
	f, err := u.GetByID(context.Background(), "fandom-1")

	assert.NoError(t, err)
	assert.Equal(t, "Bleach", f.Name)
	repo.AssertExpectations(t)
}

func TestFandomUsecase_Delete_Success(t *testing.T) {
	repo := new(mockFandomRepo)
	cache := new(mockCache)
	pub := new(mockPublisher)

	repo.On("Delete", mock.Anything, "fandom-1").Return(nil)
	cache.On("Delete", mock.Anything, "fandom:fandom-1").Return(nil)
	pub.On("Publish", "fandom.deleted", mock.Anything).Return(nil)

	u := uc.NewFandomUsecase(repo, cache, pub)
	err := u.Delete(context.Background(), "fandom-1")

	assert.NoError(t, err)
	repo.AssertExpectations(t)
	cache.AssertExpectations(t)
}

func TestFandomUsecase_List(t *testing.T) {
	repo := new(mockFandomRepo)
	cache := new(mockCache)
	pub := new(mockPublisher)

	fandoms := []*domain.Fandom{
		{ID: "1", Name: "A"}, {ID: "2", Name: "B"},
	}
	repo.On("List", mock.Anything, 1, 10).Return(fandoms, 2, nil)

	u := uc.NewFandomUsecase(repo, cache, pub)
	result, total, err := u.List(context.Background(), 1, 10)

	assert.NoError(t, err)
	assert.Equal(t, 2, total)
	assert.Len(t, result, 2)
}
