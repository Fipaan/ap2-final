package domain

import (
	"context"
	"time"
)

// ── Entities ──────────────────────────────────────────────────────────────────

type Admin struct {
	ID           string
	Username     string
	Email        string
	PasswordHash string
	CreatedAt    time.Time
}

type LoginSession struct {
	ID        string
	AdminID   string
	Token     string
	ExpiresAt time.Time
	CreatedAt time.Time
}

type FandomApproval struct {
	ID        string
	FandomID  string
	AdminID   string
	Approved  bool
	CreatedAt time.Time
}

type ModerationAction struct {
	ID         string
	AdminID    string
	TargetType string // "user" | "message"
	TargetID   string
	Reason     string
	CreatedAt  time.Time
}

// ── Repository Interfaces ─────────────────────────────────────────────────────

type AdminRepository interface {
	Create(ctx context.Context, a *Admin) error
	GetByID(ctx context.Context, id string) (*Admin, error)
	GetByEmail(ctx context.Context, email string) (*Admin, error)
	List(ctx context.Context, limit, offset int) ([]*Admin, error)
}

type LoginSessionRepository interface {
	Create(ctx context.Context, s *LoginSession) error
	GetByToken(ctx context.Context, token string) (*LoginSession, error)
	Delete(ctx context.Context, id string) error
}

type FandomApprovalRepository interface {
	Create(ctx context.Context, f *FandomApproval) error
	GetByFandomID(ctx context.Context, fandomID string) (*FandomApproval, error)
	List(ctx context.Context, limit, offset int) ([]*FandomApproval, error)
}

type ModerationRepository interface {
	Create(ctx context.Context, m *ModerationAction) error
	List(ctx context.Context, limit, offset int) ([]*ModerationAction, error)
}

// ── Usecase Interfaces ────────────────────────────────────────────────────────

type AdminAuthUsecase interface {
	Login(ctx context.Context, email, password string) (*LoginSession, error)
	Logout(ctx context.Context, token string) error
	ValidateToken(ctx context.Context, token string) (*Admin, error)
}

type AdminUsecase interface {
	GetAdmin(ctx context.Context, id string) (*Admin, error)
	ListAdmins(ctx context.Context, limit, offset int) ([]*Admin, error)
	CreateAdmin(ctx context.Context, email, username, password string) (*Admin, error)
}

type FandomApprovalUsecase interface {
	ApproveFandom(ctx context.Context, fandomID, adminID string) error
	RejectFandom(ctx context.Context, fandomID, adminID string) error
	ListApprovals(ctx context.Context, limit, offset int) ([]*FandomApproval, error)
}

type ModerationUsecase interface {
	DeleteUser(ctx context.Context, adminID, userID, reason string) error
	DeleteMessage(ctx context.Context, adminID, messageID, reason string) error
	ListActions(ctx context.Context, limit, offset int) ([]*ModerationAction, error)
}

// ── External Interfaces ───────────────────────────────────────────────────────

type EventPublisher interface {
	PublishFandomApproved(fandomID string) error
	PublishFandomRejected(fandomID string) error
	PublishUserDeleted(userID string) error
	PublishMessageDeleted(messageID string) error
}

type Cache interface {
	Set(ctx context.Context, key string, value any, ttl time.Duration) error
	Get(ctx context.Context, key string) (string, error)
	Delete(ctx context.Context, key string) error
}
