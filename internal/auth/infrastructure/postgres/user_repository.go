package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"flowchestra/internal/auth/application"
	"flowchestra/internal/auth/domain/credential"
	"flowchestra/internal/auth/domain/user"
	"flowchestra/internal/auth/domain/workflow"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepository struct {
	pool *pgxpool.Pool
}

func NewUserRepository(pool *pgxpool.Pool) *UserRepository {
	return &UserRepository{pool: pool}
}

func (r *UserRepository) FindByEmail(ctx context.Context, email credential.Email) (user.AuthUser, error) {
	const query = `
		SELECT id, email, password_hash, workflow_state, created_at
		FROM users
		WHERE email = $1
	`
	var (
		id           uuid.UUID
		emailRaw     string
		passwordHash string
		state        string
		createdAt    time.Time
	)
	err := r.querier(ctx).QueryRow(ctx, query, email.String()).Scan(
		&id, &emailRaw, &passwordHash, &state, &createdAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return user.AuthUser{}, fmt.Errorf("auth user not found: %w", err)
	}
	if err != nil {
		return user.AuthUser{}, err
	}
	return r.mapRow(id, emailRaw, passwordHash, state, createdAt)
}

func (r *UserRepository) FindByID(ctx context.Context, id user.ID) (user.AuthUser, error) {
	const query = `
		SELECT id, email, password_hash, workflow_state, created_at
		FROM users
		WHERE id = $1
	`
	var (
		rawID        uuid.UUID
		emailRaw     string
		passwordHash string
		state        string
		createdAt    time.Time
	)
	err := r.querier(ctx).QueryRow(ctx, query, id.UUID()).Scan(
		&rawID, &emailRaw, &passwordHash, &state, &createdAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return user.AuthUser{}, fmt.Errorf("auth user not found: %w", err)
	}
	if err != nil {
		return user.AuthUser{}, err
	}
	return r.mapRow(rawID, emailRaw, passwordHash, state, createdAt)
}

func (r *UserRepository) Save(ctx context.Context, u user.AuthUser) error {
	const query = `
		INSERT INTO users (id, email, password_hash, workflow_state, created_at)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (id) DO UPDATE
		SET email = EXCLUDED.email,
		    password_hash = EXCLUDED.password_hash,
		    workflow_state = EXCLUDED.workflow_state
	`
	_, err := r.querier(ctx).Exec(ctx, query,
		u.ID().UUID(),
		u.Email().String(),
		u.PasswordHash().String(),
		string(u.Workflow()),
		u.CreatedAt(),
	)
	return err
}

func (r *UserRepository) ExistsByEmail(ctx context.Context, email credential.Email) (bool, error) {
	const query = `SELECT EXISTS(SELECT 1 FROM users WHERE email = $1)`
	var exists bool
	err := r.querier(ctx).QueryRow(ctx, query, email.String()).Scan(&exists)
	return exists, err
}

func (r *UserRepository) mapRow(id uuid.UUID, emailRaw, passwordHash, state string, createdAt time.Time) (user.AuthUser, error) {
	userID, err := user.NewID(id)
	if err != nil {
		return user.AuthUser{}, err
	}
	email, err := credential.NewEmail(emailRaw)
	if err != nil {
		return user.AuthUser{}, err
	}
	hash, err := credential.NewPasswordHash(passwordHash)
	if err != nil {
		return user.AuthUser{}, err
	}
	return user.ReconstructAuthUser(
		userID,
		email,
		hash,
		workflow.State(state),
		createdAt,
	), nil
}

var _ application.AuthUserRepository = (*UserRepository)(nil)
