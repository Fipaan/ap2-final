package usecase

import (
	"context"
	"fmt"

	"github.com/tolik-tachyon/AP2_Final/user-service/internal/domain"
)

type userUsecase struct {
	userRepo  domain.UserRepository
	publisher domain.EventPublisher
}

func NewUserUsecase(userRepo domain.UserRepository, publisher domain.EventPublisher) domain.UserUsecase {
	return &userUsecase{userRepo, publisher}
}

func (u *userUsecase) GetUser(ctx context.Context, id string) (*domain.User, error) {
	user, err := u.userRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get user: %w", err)
	}
	return user, nil
}

func (u *userUsecase) UpdateUser(ctx context.Context, user *domain.User) error {
	return u.userRepo.Update(ctx, user)
}

func (u *userUsecase) DeleteUser(ctx context.Context, id string) error {
	if err := u.userRepo.Delete(ctx, id); err != nil {
		return err
	}
	_ = u.publisher.PublishUserDeleted(id)
	return nil
}

func (u *userUsecase) ListUsers(ctx context.Context, limit, offset int) ([]*domain.User, error) {
	return u.userRepo.List(ctx, limit, offset)
}

func (u *userUsecase) GetUserByUsername(ctx context.Context, username string) (*domain.User, error) {
	user, err := u.userRepo.GetByUsername(ctx, username)
	if err != nil {
		return nil, fmt.Errorf("get user by username: %w", err)
	}
	return user, nil
}

func (u *userUsecase) GetUserByEmail(ctx context.Context, email string) (*domain.User, error) {
	user, err := u.userRepo.GetByEmail(ctx, email)
	if err != nil {
		return nil, fmt.Errorf("get user by email: %w", err)
	}
	return user, nil
}
