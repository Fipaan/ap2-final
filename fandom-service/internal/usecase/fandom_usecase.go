package usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/tolik-tachyon/AP2_Final/fandom-service/internal/domain"
)

// ── FandomUsecase ─────────────────────────────────────────────────────────────

type FandomUsecase struct {
	repo      domain.FandomRepository
	cache     domain.Cache
	publisher domain.EventPublisher
}

func NewFandomUsecase(r domain.FandomRepository, c domain.Cache, p domain.EventPublisher) *FandomUsecase {
	return &FandomUsecase{repo: r, cache: c, publisher: p}
}

func (u *FandomUsecase) Create(ctx context.Context, name, description, imageURL, ownerID string) (*domain.Fandom, error) {
	f := &domain.Fandom{
		ID:          uuid.NewString(),
		Name:        name,
		Description: description,
		ImageURL:    imageURL,
		OwnerID:     ownerID,
		Approved:    false,
		CreatedAt:   time.Now(),
	}
	if err := u.repo.Create(ctx, f); err != nil {
		return nil, fmt.Errorf("fandom create: %w", err)
	}
	_ = u.publisher.Publish("fandom.created", f)
	return f, nil
}

func (u *FandomUsecase) GetByID(ctx context.Context, id string) (*domain.Fandom, error) {
	var cached domain.Fandom
	if err := u.cache.Get(ctx, "fandom:"+id, &cached); err == nil {
		return &cached, nil
	}
	f, err := u.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	_ = u.cache.Set(ctx, "fandom:"+id, f, 300)
	return f, nil
}

func (u *FandomUsecase) List(ctx context.Context, page, limit int) ([]*domain.Fandom, int, error) {
	return u.repo.List(ctx, page, limit)
}

func (u *FandomUsecase) Update(ctx context.Context, id, name, description, imageURL string) (*domain.Fandom, error) {
	f, err := u.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if name != "" {
		f.Name = name
	}
	if description != "" {
		f.Description = description
	}
	if imageURL != "" {
		f.ImageURL = imageURL
	}
	if err := u.repo.Update(ctx, f); err != nil {
		return nil, err
	}
	_ = u.cache.Delete(ctx, "fandom:"+id)
	return f, nil
}

func (u *FandomUsecase) Delete(ctx context.Context, id string) error {
	if err := u.repo.Delete(ctx, id); err != nil {
		return err
	}
	_ = u.cache.Delete(ctx, "fandom:"+id)
	_ = u.publisher.Publish("fandom.deleted", map[string]string{"id": id})
	return nil
}

// ── ThreadUsecase ─────────────────────────────────────────────────────────────

type ThreadUsecase struct {
	repo      domain.ThreadRepository
	publisher domain.EventPublisher
}

func NewThreadUsecase(r domain.ThreadRepository, p domain.EventPublisher) *ThreadUsecase {
	return &ThreadUsecase{repo: r, publisher: p}
}

func (u *ThreadUsecase) Create(ctx context.Context, fandomID, title, authorID string) (*domain.Thread, error) {
	t := &domain.Thread{
		ID:        uuid.NewString(),
		FandomID:  fandomID,
		Title:     title,
		AuthorID:  authorID,
		CreatedAt: time.Now(),
	}
	if err := u.repo.Create(ctx, t); err != nil {
		return nil, err
	}
	_ = u.publisher.Publish("thread.created", t)
	return t, nil
}

func (u *ThreadUsecase) GetByID(ctx context.Context, id string) (*domain.Thread, error) {
	return u.repo.GetByID(ctx, id)
}

func (u *ThreadUsecase) ListByFandom(ctx context.Context, fandomID string, page, limit int) ([]*domain.Thread, int, error) {
	return u.repo.ListByFandom(ctx, fandomID, page, limit)
}

func (u *ThreadUsecase) SetPinned(ctx context.Context, id string, pinned bool) (*domain.Thread, error) {
	return u.repo.SetPinned(ctx, id, pinned)
}

func (u *ThreadUsecase) Delete(ctx context.Context, id string) error {
	if err := u.repo.Delete(ctx, id); err != nil {
		return err
	}
	_ = u.publisher.Publish("thread.deleted", map[string]string{"id": id})
	return nil
}

// ── MessageUsecase ────────────────────────────────────────────────────────────

type MessageUsecase struct {
	repo      domain.MessageRepository
	publisher domain.EventPublisher
}

func NewMessageUsecase(r domain.MessageRepository, p domain.EventPublisher) *MessageUsecase {
	return &MessageUsecase{repo: r, publisher: p}
}

func (u *MessageUsecase) Create(ctx context.Context, threadID, authorID, content string) (*domain.Message, error) {
	m := &domain.Message{
		ID:        uuid.NewString(),
		ThreadID:  threadID,
		AuthorID:  authorID,
		Content:   content,
		CreatedAt: time.Now(),
	}
	if err := u.repo.Create(ctx, m); err != nil {
		return nil, err
	}
	_ = u.publisher.Publish("message.created", m)
	return m, nil
}

func (u *MessageUsecase) GetByID(ctx context.Context, id string) (*domain.Message, error) {
	return u.repo.GetByID(ctx, id)
}

func (u *MessageUsecase) ListByThread(ctx context.Context, threadID string, page, limit int) ([]*domain.Message, int, error) {
	return u.repo.ListByThread(ctx, threadID, page, limit)
}

func (u *MessageUsecase) Delete(ctx context.Context, id string) error {
	if err := u.repo.Delete(ctx, id); err != nil {
		return err
	}
	_ = u.publisher.Publish("message.deleted", map[string]string{"id": id})
	return nil
}

// ── GroupUsecase ──────────────────────────────────────────────────────────────

type GroupUsecase struct {
	groupRepo  domain.GroupRepository
	memberRepo domain.GroupMemberRepository
	inviteRepo domain.GroupInviteRepository
	email      domain.EmailSender
	publisher  domain.EventPublisher
}

func NewGroupUsecase(
	gr domain.GroupRepository,
	mr domain.GroupMemberRepository,
	ir domain.GroupInviteRepository,
	e domain.EmailSender,
	p domain.EventPublisher,
) *GroupUsecase {
	return &GroupUsecase{groupRepo: gr, memberRepo: mr, inviteRepo: ir, email: e, publisher: p}
}

func (u *GroupUsecase) Create(ctx context.Context, fandomID, name, description, ownerID string) (*domain.Group, error) {
	g := &domain.Group{
		ID:          uuid.NewString(),
		FandomID:    fandomID,
		Name:        name,
		Description: description,
		OwnerID:     ownerID,
		CreatedAt:   time.Now(),
	}
	if err := u.groupRepo.Create(ctx, g); err != nil {
		return nil, err
	}
	// owner is auto-added as admin member
	owner := &domain.GroupMember{GroupID: g.ID, UserID: ownerID, Role: "admin", JoinedAt: time.Now()}
	_ = u.memberRepo.Add(ctx, owner)
	return g, nil
}

func (u *GroupUsecase) GetByID(ctx context.Context, id string) (*domain.Group, error) {
	return u.groupRepo.GetByID(ctx, id)
}

func (u *GroupUsecase) ListByFandom(ctx context.Context, fandomID string, page, limit int) ([]*domain.Group, int, error) {
	return u.groupRepo.ListByFandom(ctx, fandomID, page, limit)
}

func (u *GroupUsecase) InviteUser(ctx context.Context, groupID, userID, toEmail string) error {
	g, err := u.groupRepo.GetByID(ctx, groupID)
	if err != nil {
		return err
	}
	token := uuid.NewString()
	inv := &domain.GroupInvite{
		ID:        uuid.NewString(),
		GroupID:   groupID,
		UserID:    userID,
		Token:     token,
		CreatedAt: time.Now(),
		ExpiresAt: time.Now().Add(48 * time.Hour),
	}
	if err := u.inviteRepo.Create(ctx, inv); err != nil {
		return err
	}
	return u.email.SendGroupInvite(ctx, toEmail, token, g.Name)
}

func (u *GroupUsecase) JoinByToken(ctx context.Context, groupID, userID, token string) (*domain.GroupMember, error) {
	inv, err := u.inviteRepo.GetByToken(ctx, token)
	if err != nil {
		return nil, fmt.Errorf("invalid invite token: %w", err)
	}
	if inv.Used || time.Now().After(inv.ExpiresAt) {
		return nil, fmt.Errorf("invite token expired or already used")
	}
	if inv.GroupID != groupID {
		return nil, fmt.Errorf("token does not match group")
	}
	m := &domain.GroupMember{GroupID: groupID, UserID: userID, Role: "member", JoinedAt: time.Now()}
	if err := u.memberRepo.Add(ctx, m); err != nil {
		return nil, err
	}
	_ = u.inviteRepo.MarkUsed(ctx, token)
	_ = u.publisher.Publish("group.member_joined", m)
	return m, nil
}

func (u *GroupUsecase) ListMembers(ctx context.Context, groupID string) ([]*domain.GroupMember, error) {
	return u.memberRepo.List(ctx, groupID)
}

func (u *GroupUsecase) RemoveMember(ctx context.Context, groupID, userID string) error {
	return u.memberRepo.Remove(ctx, groupID, userID)
}
