package domain

import "context"

// ── FandomRepository ─────────────────────────────────────────────────────────

type FandomRepository interface {
	Create(ctx context.Context, f *Fandom) error
	GetByID(ctx context.Context, id string) (*Fandom, error)
	List(ctx context.Context, page, limit int) ([]*Fandom, int, error)
	Update(ctx context.Context, f *Fandom) error
	Delete(ctx context.Context, id string) error
}

// ── ThreadRepository ─────────────────────────────────────────────────────────

type ThreadRepository interface {
	Create(ctx context.Context, t *Thread) error
	GetByID(ctx context.Context, id string) (*Thread, error)
	ListByFandom(ctx context.Context, fandomID string, page, limit int) ([]*Thread, int, error)
	SetPinned(ctx context.Context, id string, pinned bool) (*Thread, error)
	Delete(ctx context.Context, id string) error
}

// ── MessageRepository ────────────────────────────────────────────────────────

type MessageRepository interface {
	Create(ctx context.Context, m *Message) error
	GetByID(ctx context.Context, id string) (*Message, error)
	ListByThread(ctx context.Context, threadID string, page, limit int) ([]*Message, int, error)
	Delete(ctx context.Context, id string) error
}

// ── GroupRepository ──────────────────────────────────────────────────────────

type GroupRepository interface {
	Create(ctx context.Context, g *Group) error
	GetByID(ctx context.Context, id string) (*Group, error)
	ListByFandom(ctx context.Context, fandomID string, page, limit int) ([]*Group, int, error)
}

// ── GroupMemberRepository ────────────────────────────────────────────────────

type GroupMemberRepository interface {
	Add(ctx context.Context, m *GroupMember) error
	List(ctx context.Context, groupID string) ([]*GroupMember, error)
	Remove(ctx context.Context, groupID, userID string) error
	IsMember(ctx context.Context, groupID, userID string) (bool, error)
}

// ── GroupInviteRepository ────────────────────────────────────────────────────

type GroupInviteRepository interface {
	Create(ctx context.Context, inv *GroupInvite) error
	GetByToken(ctx context.Context, token string) (*GroupInvite, error)
	MarkUsed(ctx context.Context, token string) error
}

// ── Cache ────────────────────────────────────────────────────────────────────

type Cache interface {
	Set(ctx context.Context, key string, value any, ttlSeconds int) error
	Get(ctx context.Context, key string, dest any) error
	Delete(ctx context.Context, key string) error
}

// ── EventPublisher ───────────────────────────────────────────────────────────

type EventPublisher interface {
	Publish(subject string, payload any) error
}

// ── EmailSender ──────────────────────────────────────────────────────────────

type EmailSender interface {
	SendGroupInvite(ctx context.Context, toEmail, inviteToken, groupName string) error
}
