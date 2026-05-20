package postgres

import (
	"context"
	"fmt"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/tolik-tachyon/AP2_Final/user-service/internal/domain"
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

// ── UserRepo ──────────────────────────────────────────────────────────────────

type userRepo struct{ db *pgxpool.Pool }

func NewUserRepo(db *pgxpool.Pool) domain.UserRepository { return &userRepo{db} }

func (r *userRepo) Create(ctx context.Context, u *domain.User) error {
	_, err := r.db.Exec(ctx,
		`INSERT INTO users (id, username, email, password_hash, is_verified, created_at)
		 VALUES ($1,$2,$3,$4,$5,$6)`,
		u.ID, u.Username, u.Email, u.PasswordHash, u.IsVerified, u.CreatedAt,
	)
	return err
}

func (r *userRepo) GetByID(ctx context.Context, id string) (*domain.User, error) {
	u := &domain.User{}
	err := r.db.QueryRow(ctx,
		`SELECT id, username, email, password_hash, is_verified, created_at FROM users WHERE id=$1`, id,
	).Scan(&u.ID, &u.Username, &u.Email, &u.PasswordHash, &u.IsVerified, &u.CreatedAt)
	if err != nil {
		return nil, err
	}
	return u, nil
}

func (r *userRepo) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	u := &domain.User{}
	err := r.db.QueryRow(ctx,
		`SELECT id, username, email, password_hash, is_verified, created_at FROM users WHERE email=$1`, email,
	).Scan(&u.ID, &u.Username, &u.Email, &u.PasswordHash, &u.IsVerified, &u.CreatedAt)
	if err != nil {
		return nil, err
	}
	return u, nil
}

func (r *userRepo) GetByUsername(ctx context.Context, username string) (*domain.User, error) {
	u := &domain.User{}
	err := r.db.QueryRow(ctx,
		`SELECT id, username, email, password_hash, is_verified, created_at FROM users WHERE username=$1`, username,
	).Scan(&u.ID, &u.Username, &u.Email, &u.PasswordHash, &u.IsVerified, &u.CreatedAt)
	if err != nil {
		return nil, err
	}
	return u, nil
}

func (r *userRepo) Update(ctx context.Context, u *domain.User) error {
	_, err := r.db.Exec(ctx,
		`UPDATE users SET username=$1, email=$2, is_verified=$3 WHERE id=$4`,
		u.Username, u.Email, u.IsVerified, u.ID,
	)
	return err
}

func (r *userRepo) Delete(ctx context.Context, id string) error {
	_, err := r.db.Exec(ctx, `DELETE FROM users WHERE id=$1`, id)
	return err
}

func (r *userRepo) List(ctx context.Context, limit, offset int) ([]*domain.User, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id, username, email, password_hash, is_verified, created_at FROM users ORDER BY created_at DESC LIMIT $1 OFFSET $2`,
		limit, offset,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []*domain.User
	for rows.Next() {
		u := &domain.User{}
		if err := rows.Scan(&u.ID, &u.Username, &u.Email, &u.PasswordHash, &u.IsVerified, &u.CreatedAt); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, nil
}

// ── LoginSessionRepo ──────────────────────────────────────────────────────────

type sessionRepo struct{ db *pgxpool.Pool }

func NewSessionRepo(db *pgxpool.Pool) domain.LoginSessionRepository { return &sessionRepo{db} }

func (r *sessionRepo) Create(ctx context.Context, s *domain.LoginSession) error {
	_, err := r.db.Exec(ctx,
		`INSERT INTO login_sessions (id, user_id, token, expires_at, created_at) VALUES ($1,$2,$3,$4,$5)`,
		s.ID, s.UserID, s.Token, s.ExpiresAt, s.CreatedAt,
	)
	return err
}

func (r *sessionRepo) GetByToken(ctx context.Context, token string) (*domain.LoginSession, error) {
	s := &domain.LoginSession{}
	err := r.db.QueryRow(ctx,
		`SELECT id, user_id, token, expires_at, created_at FROM login_sessions WHERE token=$1`, token,
	).Scan(&s.ID, &s.UserID, &s.Token, &s.ExpiresAt, &s.CreatedAt)
	if err != nil {
		return nil, err
	}
	return s, nil
}

func (r *sessionRepo) GetByUserID(ctx context.Context, userID string) ([]*domain.LoginSession, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id, user_id, token, expires_at, created_at FROM login_sessions WHERE user_id=$1`, userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var sessions []*domain.LoginSession
	for rows.Next() {
		s := &domain.LoginSession{}
		if err := rows.Scan(&s.ID, &s.UserID, &s.Token, &s.ExpiresAt, &s.CreatedAt); err != nil {
			return nil, err
		}
		sessions = append(sessions, s)
	}
	return sessions, nil
}

func (r *sessionRepo) Delete(ctx context.Context, id string) error {
	_, err := r.db.Exec(ctx, `DELETE FROM login_sessions WHERE id=$1`, id)
	return err
}

func (r *sessionRepo) DeleteByUserID(ctx context.Context, userID string) error {
	_, err := r.db.Exec(ctx, `DELETE FROM login_sessions WHERE user_id=$1`, userID)
	return err
}

// ── RegistrationRepo ──────────────────────────────────────────────────────────

type registrationRepo struct{ db *pgxpool.Pool }

func NewRegistrationRepo(db *pgxpool.Pool) domain.RegistrationRepository {
	return &registrationRepo{db}
}

func (r *registrationRepo) Create(ctx context.Context, reg *domain.Registration) error {
	_, err := r.db.Exec(ctx,
		`INSERT INTO registrations (id, email, username, token, expires_at, created_at) VALUES ($1,$2,$3,$4,$5,$6)`,
		reg.ID, reg.Email, reg.Username, reg.Token, reg.ExpiresAt, reg.CreatedAt,
	)
	return err
}

func (r *registrationRepo) GetByToken(ctx context.Context, token string) (*domain.Registration, error) {
	reg := &domain.Registration{}
	err := r.db.QueryRow(ctx,
		`SELECT id, email, username, token, expires_at, created_at FROM registrations WHERE token=$1`, token,
	).Scan(&reg.ID, &reg.Email, &reg.Username, &reg.Token, &reg.ExpiresAt, &reg.CreatedAt)
	if err != nil {
		return nil, err
	}
	return reg, nil
}

func (r *registrationRepo) GetByEmail(ctx context.Context, email string) (*domain.Registration, error) {
	reg := &domain.Registration{}
	err := r.db.QueryRow(ctx,
		`SELECT id, email, username, token, expires_at, created_at FROM registrations WHERE email=$1`, email,
	).Scan(&reg.ID, &reg.Email, &reg.Username, &reg.Token, &reg.ExpiresAt, &reg.CreatedAt)
	if err != nil {
		return nil, err
	}
	return reg, nil
}

func (r *registrationRepo) Delete(ctx context.Context, id string) error {
	_, err := r.db.Exec(ctx, `DELETE FROM registrations WHERE id=$1`, id)
	return err
}
