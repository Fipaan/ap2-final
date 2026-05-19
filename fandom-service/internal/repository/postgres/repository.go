package postgres

import (
	"context"
	"fmt"

	"github.com/jmoiron/sqlx"

	"github.com/tolik-tachyon/AP2_Final/fandom-service/internal/domain"
)

// ── FandomRepo ────────────────────────────────────────────────────────────────

type FandomRepo struct{ db *sqlx.DB }

func NewFandomRepo(db *sqlx.DB) *FandomRepo { return &FandomRepo{db: db} }

func (r *FandomRepo) Create(ctx context.Context, f *domain.Fandom) error {
	_, err := r.db.NamedExecContext(ctx, `
		INSERT INTO fandoms (id, name, description, image_url, approved, owner_id, created_at)
		VALUES (:id, :name, :description, :image_url, :approved, :owner_id, :created_at)`, f)
	return err
}

func (r *FandomRepo) GetByID(ctx context.Context, id string) (*domain.Fandom, error) {
	var f domain.Fandom
	if err := r.db.GetContext(ctx, &f, `SELECT * FROM fandoms WHERE id=$1`, id); err != nil {
		return nil, fmt.Errorf("fandom not found: %w", err)
	}
	return &f, nil
}

func (r *FandomRepo) List(ctx context.Context, page, limit int) ([]*domain.Fandom, int, error) {
	offset := (page - 1) * limit
	var fandoms []*domain.Fandom
	if err := r.db.SelectContext(ctx, &fandoms, `SELECT * FROM fandoms ORDER BY created_at DESC LIMIT $1 OFFSET $2`, limit, offset); err != nil {
		return nil, 0, err
	}
	var total int
	_ = r.db.GetContext(ctx, &total, `SELECT COUNT(*) FROM fandoms`)
	return fandoms, total, nil
}

func (r *FandomRepo) Update(ctx context.Context, f *domain.Fandom) error {
	_, err := r.db.NamedExecContext(ctx, `
		UPDATE fandoms SET name=:name, description=:description, image_url=:image_url WHERE id=:id`, f)
	return err
}

func (r *FandomRepo) Delete(ctx context.Context, id string) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM fandoms WHERE id=$1`, id)
	return err
}

// ── ThreadRepo ────────────────────────────────────────────────────────────────

type ThreadRepo struct{ db *sqlx.DB }

func NewThreadRepo(db *sqlx.DB) *ThreadRepo { return &ThreadRepo{db: db} }

func (r *ThreadRepo) Create(ctx context.Context, t *domain.Thread) error {
	_, err := r.db.NamedExecContext(ctx, `
		INSERT INTO threads (id, fandom_id, title, author_id, pinned, created_at)
		VALUES (:id, :fandom_id, :title, :author_id, :pinned, :created_at)`, t)
	return err
}

func (r *ThreadRepo) GetByID(ctx context.Context, id string) (*domain.Thread, error) {
	var t domain.Thread
	if err := r.db.GetContext(ctx, &t, `SELECT * FROM threads WHERE id=$1`, id); err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *ThreadRepo) ListByFandom(ctx context.Context, fandomID string, page, limit int) ([]*domain.Thread, int, error) {
	offset := (page - 1) * limit
	var threads []*domain.Thread
	err := r.db.SelectContext(ctx, &threads,
		`SELECT * FROM threads WHERE fandom_id=$1 ORDER BY pinned DESC, created_at DESC LIMIT $2 OFFSET $3`,
		fandomID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	var total int
	_ = r.db.GetContext(ctx, &total, `SELECT COUNT(*) FROM threads WHERE fandom_id=$1`, fandomID)
	return threads, total, nil
}

func (r *ThreadRepo) SetPinned(ctx context.Context, id string, pinned bool) (*domain.Thread, error) {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `UPDATE threads SET pinned=$1 WHERE id=$2`, pinned, id); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return r.GetByID(ctx, id)
}

func (r *ThreadRepo) Delete(ctx context.Context, id string) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM threads WHERE id=$1`, id)
	return err
}

// ── MessageRepo ───────────────────────────────────────────────────────────────

type MessageRepo struct{ db *sqlx.DB }

func NewMessageRepo(db *sqlx.DB) *MessageRepo { return &MessageRepo{db: db} }

func (r *MessageRepo) Create(ctx context.Context, m *domain.Message) error {
	_, err := r.db.NamedExecContext(ctx, `
		INSERT INTO messages (id, thread_id, author_id, content, created_at)
		VALUES (:id, :thread_id, :author_id, :content, :created_at)`, m)
	return err
}

func (r *MessageRepo) GetByID(ctx context.Context, id string) (*domain.Message, error) {
	var m domain.Message
	if err := r.db.GetContext(ctx, &m, `SELECT * FROM messages WHERE id=$1`, id); err != nil {
		return nil, err
	}
	return &m, nil
}

func (r *MessageRepo) ListByThread(ctx context.Context, threadID string, page, limit int) ([]*domain.Message, int, error) {
	offset := (page - 1) * limit
	var msgs []*domain.Message
	err := r.db.SelectContext(ctx, &msgs,
		`SELECT * FROM messages WHERE thread_id=$1 ORDER BY created_at ASC LIMIT $2 OFFSET $3`,
		threadID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	var total int
	_ = r.db.GetContext(ctx, &total, `SELECT COUNT(*) FROM messages WHERE thread_id=$1`, threadID)
	return msgs, total, nil
}

func (r *MessageRepo) Delete(ctx context.Context, id string) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM messages WHERE id=$1`, id)
	return err
}

// ── GroupRepo ─────────────────────────────────────────────────────────────────

type GroupRepo struct{ db *sqlx.DB }

func NewGroupRepo(db *sqlx.DB) *GroupRepo { return &GroupRepo{db: db} }

func (r *GroupRepo) Create(ctx context.Context, g *domain.Group) error {
	_, err := r.db.NamedExecContext(ctx, `
		INSERT INTO groups (id, fandom_id, name, description, owner_id, created_at)
		VALUES (:id, :fandom_id, :name, :description, :owner_id, :created_at)`, g)
	return err
}

func (r *GroupRepo) GetByID(ctx context.Context, id string) (*domain.Group, error) {
	var g domain.Group
	if err := r.db.GetContext(ctx, &g, `SELECT * FROM groups WHERE id=$1`, id); err != nil {
		return nil, err
	}
	return &g, nil
}

func (r *GroupRepo) ListByFandom(ctx context.Context, fandomID string, page, limit int) ([]*domain.Group, int, error) {
	offset := (page - 1) * limit
	var groups []*domain.Group
	err := r.db.SelectContext(ctx, &groups,
		`SELECT * FROM groups WHERE fandom_id=$1 ORDER BY created_at DESC LIMIT $2 OFFSET $3`,
		fandomID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	var total int
	_ = r.db.GetContext(ctx, &total, `SELECT COUNT(*) FROM groups WHERE fandom_id=$1`, fandomID)
	return groups, total, nil
}

// ── GroupMemberRepo ───────────────────────────────────────────────────────────

type GroupMemberRepo struct{ db *sqlx.DB }

func NewGroupMemberRepo(db *sqlx.DB) *GroupMemberRepo { return &GroupMemberRepo{db: db} }

func (r *GroupMemberRepo) Add(ctx context.Context, m *domain.GroupMember) error {
	_, err := r.db.NamedExecContext(ctx, `
		INSERT INTO group_members (group_id, user_id, role, joined_at)
		VALUES (:group_id, :user_id, :role, :joined_at)
		ON CONFLICT (group_id, user_id) DO NOTHING`, m)
	return err
}

func (r *GroupMemberRepo) List(ctx context.Context, groupID string) ([]*domain.GroupMember, error) {
	var members []*domain.GroupMember
	err := r.db.SelectContext(ctx, &members, `SELECT * FROM group_members WHERE group_id=$1`, groupID)
	return members, err
}

func (r *GroupMemberRepo) Remove(ctx context.Context, groupID, userID string) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM group_members WHERE group_id=$1 AND user_id=$2`, groupID, userID)
	return err
}

func (r *GroupMemberRepo) IsMember(ctx context.Context, groupID, userID string) (bool, error) {
	var count int
	err := r.db.GetContext(ctx, &count, `SELECT COUNT(*) FROM group_members WHERE group_id=$1 AND user_id=$2`, groupID, userID)
	return count > 0, err
}

// ── GroupInviteRepo ───────────────────────────────────────────────────────────

type GroupInviteRepo struct{ db *sqlx.DB }

func NewGroupInviteRepo(db *sqlx.DB) *GroupInviteRepo { return &GroupInviteRepo{db: db} }

func (r *GroupInviteRepo) Create(ctx context.Context, inv *domain.GroupInvite) error {
	_, err := r.db.NamedExecContext(ctx, `
		INSERT INTO group_invites (id, group_id, user_id, token, created_at, expires_at, used)
		VALUES (:id, :group_id, :user_id, :token, :created_at, :expires_at, :used)`, inv)
	return err
}

func (r *GroupInviteRepo) GetByToken(ctx context.Context, token string) (*domain.GroupInvite, error) {
	var inv domain.GroupInvite
	if err := r.db.GetContext(ctx, &inv, `SELECT * FROM group_invites WHERE token=$1`, token); err != nil {
		return nil, err
	}
	return &inv, nil
}

func (r *GroupInviteRepo) MarkUsed(ctx context.Context, token string) error {
	_, err := r.db.ExecContext(ctx, `UPDATE group_invites SET used=true WHERE token=$1`, token)
	return err
}
