package usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"github.com/tolik-tachyon/AP2_Final/admin-service/internal/domain"
)

// ── Auth ──────────────────────────────────────────────────────────────────────

type adminAuthUsecase struct {
	adminRepo domain.AdminRepository
	sessRepo  domain.LoginSessionRepository
	secret    string
	expireH   int
}

func NewAdminAuthUsecase(adminRepo domain.AdminRepository, sessRepo domain.LoginSessionRepository, secret string, expireH int) domain.AdminAuthUsecase {
	return &adminAuthUsecase{adminRepo, sessRepo, secret, expireH}
}

func (a *adminAuthUsecase) Login(ctx context.Context, email, password string) (*domain.LoginSession, error) {
	admin, err := a.adminRepo.GetByEmail(ctx, email)
	if err != nil {
		return nil, fmt.Errorf("invalid credentials")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(admin.PasswordHash), []byte(password)); err != nil {
		return nil, fmt.Errorf("invalid credentials")
	}

	claims := jwt.MapClaims{
		"sub":  admin.ID,
		"role": "admin",
		"exp":  time.Now().Add(time.Duration(a.expireH) * time.Hour).Unix(),
	}
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenStr, err := t.SignedString([]byte(a.secret))
	if err != nil {
		return nil, fmt.Errorf("sign token: %w", err)
	}

	sess := &domain.LoginSession{
		ID:        uuid.NewString(),
		AdminID:   admin.ID,
		Token:     tokenStr,
		ExpiresAt: time.Now().Add(time.Duration(a.expireH) * time.Hour),
		CreatedAt: time.Now(),
	}
	if err := a.sessRepo.Create(ctx, sess); err != nil {
		return nil, fmt.Errorf("create session: %w", err)
	}
	return sess, nil
}

func (a *adminAuthUsecase) Logout(ctx context.Context, token string) error {
	sess, err := a.sessRepo.GetByToken(ctx, token)
	if err != nil {
		return fmt.Errorf("session not found")
	}
	return a.sessRepo.Delete(ctx, sess.ID)
}

func (a *adminAuthUsecase) ValidateToken(ctx context.Context, token string) (*domain.Admin, error) {
	sess, err := a.sessRepo.GetByToken(ctx, token)
	if err != nil {
		return nil, fmt.Errorf("invalid token")
	}
	if time.Now().After(sess.ExpiresAt) {
		_ = a.sessRepo.Delete(ctx, sess.ID)
		return nil, fmt.Errorf("token expired")
	}
	return a.adminRepo.GetByID(ctx, sess.AdminID)
}

// ── Admin CRUD ────────────────────────────────────────────────────────────────

type adminUsecase struct{ repo domain.AdminRepository }

func NewAdminUsecase(repo domain.AdminRepository) domain.AdminUsecase {
	return &adminUsecase{repo}
}

func (u *adminUsecase) GetAdmin(ctx context.Context, id string) (*domain.Admin, error) {
	return u.repo.GetByID(ctx, id)
}

func (u *adminUsecase) ListAdmins(ctx context.Context, limit, offset int) ([]*domain.Admin, error) {
	return u.repo.List(ctx, limit, offset)
}

func (u *adminUsecase) CreateAdmin(ctx context.Context, email, username, password string) (*domain.Admin, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}
	admin := &domain.Admin{
		ID:           uuid.NewString(),
		Username:     username,
		Email:        email,
		PasswordHash: string(hash),
		CreatedAt:    time.Now(),
	}
	if err := u.repo.Create(ctx, admin); err != nil {
		return nil, err
	}
	return admin, nil
}

// ── Fandom Approval ───────────────────────────────────────────────────────────

type fandomApprovalUsecase struct {
	repo      domain.FandomApprovalRepository
	publisher domain.EventPublisher
}

func NewFandomApprovalUsecase(repo domain.FandomApprovalRepository, publisher domain.EventPublisher) domain.FandomApprovalUsecase {
	return &fandomApprovalUsecase{repo, publisher}
}

func (u *fandomApprovalUsecase) ApproveFandom(ctx context.Context, fandomID, adminID string) error {
	f := &domain.FandomApproval{
		ID:        uuid.NewString(),
		FandomID:  fandomID,
		AdminID:   adminID,
		Approved:  true,
		CreatedAt: time.Now(),
	}
	if err := u.repo.Create(ctx, f); err != nil {
		return err
	}
	return u.publisher.PublishFandomApproved(fandomID)
}

func (u *fandomApprovalUsecase) RejectFandom(ctx context.Context, fandomID, adminID string) error {
	f := &domain.FandomApproval{
		ID:        uuid.NewString(),
		FandomID:  fandomID,
		AdminID:   adminID,
		Approved:  false,
		CreatedAt: time.Now(),
	}
	if err := u.repo.Create(ctx, f); err != nil {
		return err
	}
	return u.publisher.PublishFandomRejected(fandomID)
}

func (u *fandomApprovalUsecase) ListApprovals(ctx context.Context, limit, offset int) ([]*domain.FandomApproval, error) {
	return u.repo.List(ctx, limit, offset)
}

// ── Moderation ────────────────────────────────────────────────────────────────

type moderationUsecase struct {
	repo      domain.ModerationRepository
	publisher domain.EventPublisher
}

func NewModerationUsecase(repo domain.ModerationRepository, publisher domain.EventPublisher) domain.ModerationUsecase {
	return &moderationUsecase{repo, publisher}
}

func (u *moderationUsecase) DeleteUser(ctx context.Context, adminID, userID, reason string) error {
	action := &domain.ModerationAction{
		ID: uuid.NewString(), AdminID: adminID,
		TargetType: "user", TargetID: userID,
		Reason: reason, CreatedAt: time.Now(),
	}
	if err := u.repo.Create(ctx, action); err != nil {
		return err
	}
	return u.publisher.PublishUserDeleted(userID)
}

func (u *moderationUsecase) DeleteMessage(ctx context.Context, adminID, messageID, reason string) error {
	action := &domain.ModerationAction{
		ID: uuid.NewString(), AdminID: adminID,
		TargetType: "message", TargetID: messageID,
		Reason: reason, CreatedAt: time.Now(),
	}
	if err := u.repo.Create(ctx, action); err != nil {
		return err
	}
	return u.publisher.PublishMessageDeleted(messageID)
}

func (u *moderationUsecase) ListActions(ctx context.Context, limit, offset int) ([]*domain.ModerationAction, error) {
	return u.repo.List(ctx, limit, offset)
}
