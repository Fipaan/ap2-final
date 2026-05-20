package postgres

import (
	"context"
	"fmt"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/tolik-tachyon/AP2_Final/admin-service/internal/domain"
)

func Connect(dsn string) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		return nil, fmt.Errorf("pgxpool.New: %w", err)
	}
	if err := pool.Ping(context.Background()); err != nil {
		return nil, fmt.Errorf("ping: %w", err)
	}
	return pool, nil
}

func RunMigrations(dsn, migrationsPath string) error {
	m, err := migrate.New("file://"+migrationsPath, dsn)
	if err != nil {
		return fmt.Errorf("migrate.New: %w", err)
	}
	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		return fmt.Errorf("migrate.Up: %w", err)
	}
	return nil
}

// ── AdminRepo ─────────────────────────────────────────────────────────────────

type adminRepo struct{ db *pgxpool.Pool }

func NewAdminRepo(db *pgxpool.Pool) domain.AdminRepository { return &adminRepo{db} }

func (r *adminRepo) Create(ctx context.Context, a *domain.Admin) error {
	_, err := r.db.Exec(ctx,
		`INSERT INTO admins (id, username, email, password_hash, created_at) VALUES ($1,$2,$3,$4,$5)`,
		a.ID, a.Username, a.Email, a.PasswordHash, a.CreatedAt,
	)
	return err
}

func (r *adminRepo) GetByID(ctx context.Context, id string) (*domain.Admin, error) {
	a := &domain.Admin{}
	err := r.db.QueryRow(ctx,
		`SELECT id, username, email, password_hash, created_at FROM admins WHERE id=$1`, id,
	).Scan(&a.ID, &a.Username, &a.Email, &a.PasswordHash, &a.CreatedAt)
	return a, err
}

func (r *adminRepo) GetByEmail(ctx context.Context, email string) (*domain.Admin, error) {
	a := &domain.Admin{}
	err := r.db.QueryRow(ctx,
		`SELECT id, username, email, password_hash, created_at FROM admins WHERE email=$1`, email,
	).Scan(&a.ID, &a.Username, &a.Email, &a.PasswordHash, &a.CreatedAt)
	return a, err
}

func (r *adminRepo) List(ctx context.Context, limit, offset int) ([]*domain.Admin, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id, username, email, password_hash, created_at FROM admins ORDER BY created_at DESC LIMIT $1 OFFSET $2`,
		limit, offset,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var admins []*domain.Admin
	for rows.Next() {
		a := &domain.Admin{}
		if err := rows.Scan(&a.ID, &a.Username, &a.Email, &a.PasswordHash, &a.CreatedAt); err != nil {
			return nil, err
		}
		admins = append(admins, a)
	}
	return admins, nil
}

// ── SessionRepo ───────────────────────────────────────────────────────────────

type sessionRepo struct{ db *pgxpool.Pool }

func NewSessionRepo(db *pgxpool.Pool) domain.LoginSessionRepository { return &sessionRepo{db} }

func (r *sessionRepo) Create(ctx context.Context, s *domain.LoginSession) error {
	_, err := r.db.Exec(ctx,
		`INSERT INTO login_sessions (id, admin_id, token, expires_at, created_at) VALUES ($1,$2,$3,$4,$5)`,
		s.ID, s.AdminID, s.Token, s.ExpiresAt, s.CreatedAt,
	)
	return err
}

func (r *sessionRepo) GetByToken(ctx context.Context, token string) (*domain.LoginSession, error) {
	s := &domain.LoginSession{}
	err := r.db.QueryRow(ctx,
		`SELECT id, admin_id, token, expires_at, created_at FROM login_sessions WHERE token=$1`, token,
	).Scan(&s.ID, &s.AdminID, &s.Token, &s.ExpiresAt, &s.CreatedAt)
	return s, err
}

func (r *sessionRepo) Delete(ctx context.Context, id string) error {
	_, err := r.db.Exec(ctx, `DELETE FROM login_sessions WHERE id=$1`, id)
	return err
}

// ── FandomApprovalRepo ────────────────────────────────────────────────────────

type fandomApprovalRepo struct{ db *pgxpool.Pool }

func NewFandomApprovalRepo(db *pgxpool.Pool) domain.FandomApprovalRepository {
	return &fandomApprovalRepo{db}
}

func (r *fandomApprovalRepo) Create(ctx context.Context, f *domain.FandomApproval) error {
	_, err := r.db.Exec(ctx,
		`INSERT INTO fandom_approvals (id, fandom_id, admin_id, approved, created_at) VALUES ($1,$2,$3,$4,$5)`,
		f.ID, f.FandomID, f.AdminID, f.Approved, f.CreatedAt,
	)
	return err
}

func (r *fandomApprovalRepo) GetByFandomID(ctx context.Context, fandomID string) (*domain.FandomApproval, error) {
	f := &domain.FandomApproval{}
	err := r.db.QueryRow(ctx,
		`SELECT id, fandom_id, admin_id, approved, created_at FROM fandom_approvals WHERE fandom_id=$1 ORDER BY created_at DESC LIMIT 1`, fandomID,
	).Scan(&f.ID, &f.FandomID, &f.AdminID, &f.Approved, &f.CreatedAt)
	return f, err
}

func (r *fandomApprovalRepo) List(ctx context.Context, limit, offset int) ([]*domain.FandomApproval, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id, fandom_id, admin_id, approved, created_at FROM fandom_approvals ORDER BY created_at DESC LIMIT $1 OFFSET $2`,
		limit, offset,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var approvals []*domain.FandomApproval
	for rows.Next() {
		f := &domain.FandomApproval{}
		if err := rows.Scan(&f.ID, &f.FandomID, &f.AdminID, &f.Approved, &f.CreatedAt); err != nil {
			return nil, err
		}
		approvals = append(approvals, f)
	}
	return approvals, nil
}

// ── ModerationRepo ────────────────────────────────────────────────────────────

type moderationRepo struct{ db *pgxpool.Pool }

func NewModerationRepo(db *pgxpool.Pool) domain.ModerationRepository { return &moderationRepo{db} }

func (r *moderationRepo) Create(ctx context.Context, m *domain.ModerationAction) error {
	_, err := r.db.Exec(ctx,
		`INSERT INTO moderation_actions (id, admin_id, target_type, target_id, reason, created_at) VALUES ($1,$2,$3,$4,$5,$6)`,
		m.ID, m.AdminID, m.TargetType, m.TargetID, m.Reason, m.CreatedAt,
	)
	return err
}

func (r *moderationRepo) List(ctx context.Context, limit, offset int) ([]*domain.ModerationAction, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id, admin_id, target_type, target_id, reason, created_at FROM moderation_actions ORDER BY created_at DESC LIMIT $1 OFFSET $2`,
		limit, offset,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var actions []*domain.ModerationAction
	for rows.Next() {
		m := &domain.ModerationAction{}
		if err := rows.Scan(&m.ID, &m.AdminID, &m.TargetType, &m.TargetID, &m.Reason, &m.CreatedAt); err != nil {
			return nil, err
		}
		actions = append(actions, m)
	}
	return actions, nil
}
