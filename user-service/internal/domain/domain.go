package domain

import (
	"context"
	"time"
)

// ── Entities ──────────────────────────────────────────────────────────────────

type User struct {
	ID           string
	Username     string
	Email        string
	PasswordHash string
	IsVerified   bool
	CreatedAt    time.Time
}

type LoginSession struct {
	ID        string
	UserID    string
	Token     string
	ExpiresAt time.Time
	CreatedAt time.Time
}

type Registration struct {
	ID        string
	Email     string
	Username  string
	Token     string // email verification token
	ExpiresAt time.Time
	CreatedAt time.Time
}

// ── Repository Interfaces ─────────────────────────────────────────────────────

type UserRepository interface {
	Create(ctx context.Context, u *User) error
	GetByID(ctx context.Context, id string) (*User, error)
	GetByEmail(ctx context.Context, email string) (*User, error)
	GetByUsername(ctx context.Context, username string) (*User, error)
	Update(ctx context.Context, u *User) error
	Delete(ctx context.Context, id string) error
	List(ctx context.Context, limit, offset int) ([]*User, error)
}

type LoginSessionRepository interface {
	Create(ctx context.Context, s *LoginSession) error
	GetByToken(ctx context.Context, token string) (*LoginSession, error)
	GetByUserID(ctx context.Context, userID string) ([]*LoginSession, error)
	Delete(ctx context.Context, id string) error
	DeleteByUserID(ctx context.Context, userID string) error
}

type RegistrationRepository interface {
	Create(ctx context.Context, r *Registration) error
	GetByToken(ctx context.Context, token string) (*Registration, error)
	GetByEmail(ctx context.Context, email string) (*Registration, error)
	Delete(ctx context.Context, id string) error
}

// ── Service Interfaces ────────────────────────────────────────────────────────

type UserUsecase interface {
	GetUser(ctx context.Context, id string) (*User, error)
	UpdateUser(ctx context.Context, u *User) error
	DeleteUser(ctx context.Context, id string) error
	ListUsers(ctx context.Context, limit, offset int) ([]*User, error)
	GetUserByUsername(ctx context.Context, username string) (*User, error)
	GetUserByEmail(ctx context.Context, email string) (*User, error)
}

type AuthUsecase interface {
	Register(ctx context.Context, email, username, password string) error
	VerifyEmail(ctx context.Context, token string) error
	Login(ctx context.Context, email, password string) (*LoginSession, error)
	Logout(ctx context.Context, token string) error
	ValidateToken(ctx context.Context, token string) (*User, error)
	ResendVerification(ctx context.Context, email string) error
}

type EmailSender interface {
	SendVerification(to, username, token string) error
}

type Cache interface {
	Set(ctx context.Context, key string, value any, ttl time.Duration) error
	Get(ctx context.Context, key string) (string, error)
	Delete(ctx context.Context, key string) error
}

type EventPublisher interface {
	PublishUserRegistered(userID, email string) error
	PublishUserDeleted(userID string) error
}
