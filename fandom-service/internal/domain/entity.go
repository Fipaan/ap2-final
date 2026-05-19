package domain

import "time"

// ── Fandom ──────────────────────────────────────────────────────────────────

type Fandom struct {
	ID          string    `db:"id"`
	Name        string    `db:"name"`
	Description string    `db:"description"`
	ImageURL    string    `db:"image_url"`
	Approved    bool      `db:"approved"`
	OwnerID     string    `db:"owner_id"`
	CreatedAt   time.Time `db:"created_at"`
}

// ── Thread ───────────────────────────────────────────────────────────────────

type Thread struct {
	ID        string    `db:"id"`
	FandomID  string    `db:"fandom_id"`
	Title     string    `db:"title"`
	AuthorID  string    `db:"author_id"`
	Pinned    bool      `db:"pinned"`
	CreatedAt time.Time `db:"created_at"`
}

// ── Message ──────────────────────────────────────────────────────────────────

type Message struct {
	ID        string    `db:"id"`
	ThreadID  string    `db:"thread_id"`
	AuthorID  string    `db:"author_id"`
	Content   string    `db:"content"`
	CreatedAt time.Time `db:"created_at"`
}

// ── Group ────────────────────────────────────────────────────────────────────

type Group struct {
	ID          string    `db:"id"`
	FandomID    string    `db:"fandom_id"`
	Name        string    `db:"name"`
	Description string    `db:"description"`
	OwnerID     string    `db:"owner_id"`
	CreatedAt   time.Time `db:"created_at"`
}

// ── GroupMember ──────────────────────────────────────────────────────────────

type GroupMember struct {
	GroupID  string    `db:"group_id"`
	UserID   string    `db:"user_id"`
	Role     string    `db:"role"` // "member" | "admin"
	JoinedAt time.Time `db:"joined_at"`
}

// ── GroupInvite ──────────────────────────────────────────────────────────────

type GroupInvite struct {
	ID        string    `db:"id"`
	GroupID   string    `db:"group_id"`
	UserID    string    `db:"user_id"`
	Token     string    `db:"token"`
	CreatedAt time.Time `db:"created_at"`
	ExpiresAt time.Time `db:"expires_at"`
	Used      bool      `db:"used"`
}
