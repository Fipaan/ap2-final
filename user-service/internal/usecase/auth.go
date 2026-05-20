package usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"github.com/tolik-tachyon/AP2_Final/user-service/internal/domain"
)

type authUsecase struct {
	userRepo  domain.UserRepository
	sessRepo  domain.LoginSessionRepository
	regRepo   domain.RegistrationRepository
	email     domain.EmailSender
	publisher domain.EventPublisher
	secret    string
	expireH   int
}

func NewAuthUsecase(
	userRepo domain.UserRepository,
	sessRepo domain.LoginSessionRepository,
	regRepo domain.RegistrationRepository,
	email domain.EmailSender,
	publisher domain.EventPublisher,
	secret string,
	expireH int,
) domain.AuthUsecase {
	return &authUsecase{userRepo, sessRepo, regRepo, email, publisher, secret, expireH}
}

func (a *authUsecase) Register(ctx context.Context, email, username, password string) error {
	// check duplicate email
	if existing, _ := a.userRepo.GetByEmail(ctx, email); existing != nil {
		return fmt.Errorf("email already in use")
	}
	if existing, _ := a.userRepo.GetByUsername(ctx, username); existing != nil {
		return fmt.Errorf("username already in use")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}

	token := uuid.NewString()
	reg := &domain.Registration{
		ID:        uuid.NewString(),
		Email:     email,
		Username:  username,
		Token:     token,
		ExpiresAt: time.Now().Add(24 * time.Hour),
		CreatedAt: time.Now(),
	}

	// store pending registration with hashed password embedded in token context
	// For simplicity: create user as unverified immediately
	user := &domain.User{
		ID:           uuid.NewString(),
		Username:     username,
		Email:        email,
		PasswordHash: string(hash),
		IsVerified:   false,
		CreatedAt:    time.Now(),
	}
	if err := a.userRepo.Create(ctx, user); err != nil {
		return fmt.Errorf("create user: %w", err)
	}

	reg.ID = user.ID // tie registration to user
	if err := a.regRepo.Create(ctx, reg); err != nil {
		return fmt.Errorf("create registration: %w", err)
	}

	if err := a.email.SendVerification(email, username, token); err != nil {
		return fmt.Errorf("send verification: %w", err)
	}

	_ = a.publisher.PublishUserRegistered(user.ID, email)
	return nil
}

func (a *authUsecase) VerifyEmail(ctx context.Context, token string) error {
	reg, err := a.regRepo.GetByToken(ctx, token)
	if err != nil {
		return fmt.Errorf("invalid token")
	}
	if time.Now().After(reg.ExpiresAt) {
		return fmt.Errorf("token expired")
	}

	user, err := a.userRepo.GetByID(ctx, reg.ID)
	if err != nil {
		return err
	}
	user.IsVerified = true
	if err := a.userRepo.Update(ctx, user); err != nil {
		return err
	}
	return a.regRepo.Delete(ctx, reg.ID)
}

func (a *authUsecase) Login(ctx context.Context, email, password string) (*domain.LoginSession, error) {
	user, err := a.userRepo.GetByEmail(ctx, email)
	if err != nil {
		return nil, fmt.Errorf("invalid credentials")
	}
	if !user.IsVerified {
		return nil, fmt.Errorf("email not verified")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return nil, fmt.Errorf("invalid credentials")
	}

	claims := jwt.MapClaims{
		"sub": user.ID,
		"exp": time.Now().Add(time.Duration(a.expireH) * time.Hour).Unix(),
	}
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenStr, err := t.SignedString([]byte(a.secret))
	if err != nil {
		return nil, fmt.Errorf("sign token: %w", err)
	}

	sess := &domain.LoginSession{
		ID:        uuid.NewString(),
		UserID:    user.ID,
		Token:     tokenStr,
		ExpiresAt: time.Now().Add(time.Duration(a.expireH) * time.Hour),
		CreatedAt: time.Now(),
	}
	if err := a.sessRepo.Create(ctx, sess); err != nil {
		return nil, fmt.Errorf("create session: %w", err)
	}
	return sess, nil
}

func (a *authUsecase) Logout(ctx context.Context, token string) error {
	sess, err := a.sessRepo.GetByToken(ctx, token)
	if err != nil {
		return fmt.Errorf("session not found")
	}
	return a.sessRepo.Delete(ctx, sess.ID)
}

func (a *authUsecase) ValidateToken(ctx context.Context, token string) (*domain.User, error) {
	sess, err := a.sessRepo.GetByToken(ctx, token)
	if err != nil {
		return nil, fmt.Errorf("invalid token")
	}
	if time.Now().After(sess.ExpiresAt) {
		_ = a.sessRepo.Delete(ctx, sess.ID)
		return nil, fmt.Errorf("token expired")
	}
	return a.userRepo.GetByID(ctx, sess.UserID)
}

func (a *authUsecase) ResendVerification(ctx context.Context, email string) error {
	user, err := a.userRepo.GetByEmail(ctx, email)
	if err != nil {
		return fmt.Errorf("user not found")
	}
	if user.IsVerified {
		return fmt.Errorf("email already verified")
	}

	// delete old registration if exists
	if reg, err := a.regRepo.GetByEmail(ctx, email); err == nil {
		_ = a.regRepo.Delete(ctx, reg.ID)
	}

	token := uuid.NewString()
	reg := &domain.Registration{
		ID:        user.ID,
		Email:     email,
		Username:  user.Username,
		Token:     token,
		ExpiresAt: time.Now().Add(24 * time.Hour),
		CreatedAt: time.Now(),
	}
	if err := a.regRepo.Create(ctx, reg); err != nil {
		return fmt.Errorf("create registration: %w", err)
	}
	return a.email.SendVerification(email, user.Username, token)
}
