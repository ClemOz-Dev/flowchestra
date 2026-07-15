package application

import (
	"context"

	"flowchestra/internal/auth/domain/credential"
	"flowchestra/internal/auth/domain/user"
)

// AuthUserRepository persists auth-specific user projections.
type AuthUserRepository interface {
	FindByEmail(ctx context.Context, email credential.Email) (user.AuthUser, error)
	FindByID(ctx context.Context, id user.ID) (user.AuthUser, error)
	Save(ctx context.Context, u user.AuthUser) error
	ExistsByEmail(ctx context.Context, email credential.Email) (bool, error)
}

// PasswordHasher hashes and verifies passwords outside the domain.
type PasswordHasher interface {
	Hash(plain string) (string, error)
	Verify(hash, plain string) bool
}

// EventDispatcher publishes domain events to infrastructure handlers.
type EventDispatcher interface {
	Dispatch(ctx context.Context, events ...any) error
}

// UnitOfWork coordinates transactional writes across repositories.
type UnitOfWork interface {
	WithinTransaction(ctx context.Context, fn func(ctx context.Context) error) error
}
