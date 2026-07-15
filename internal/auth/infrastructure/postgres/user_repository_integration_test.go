//go:build integration

package postgres_test

import (
	"context"
	"errors"
	"testing"
	"time"

	authpostgres "flowchestra/internal/auth/infrastructure/postgres"
	"flowchestra/internal/auth/domain/credential"
	"flowchestra/internal/auth/domain/user"
	"flowchestra/internal/auth/domain/workflow"
	platformpostgres "flowchestra/internal/platform/postgres"

	"github.com/google/uuid"
)

func TestUserRepository_SaveAndFindByEmail(t *testing.T) {
	pool := setupPool(t)
	repo := authpostgres.NewUserRepository(pool)
	ctx := context.Background()

	authUser := mustAuthUser(t, "save-find@example.com", workflow.PendingEmailVerification)

	if err := repo.Save(ctx, authUser); err != nil {
		t.Fatalf("save: %v", err)
	}

	found, err := repo.FindByEmail(ctx, authUser.Email())
	if err != nil {
		t.Fatalf("find by email: %v", err)
	}

	assertAuthUserEqual(t, authUser, found)
}

func TestUserRepository_SaveAndFindByID(t *testing.T) {
	pool := setupPool(t)
	repo := authpostgres.NewUserRepository(pool)
	ctx := context.Background()

	authUser := mustAuthUser(t, "save-id@example.com", workflow.Active)

	if err := repo.Save(ctx, authUser); err != nil {
		t.Fatalf("save: %v", err)
	}

	found, err := repo.FindByID(ctx, authUser.ID())
	if err != nil {
		t.Fatalf("find by id: %v", err)
	}

	assertAuthUserEqual(t, authUser, found)
}

func TestUserRepository_ExistsByEmail(t *testing.T) {
	pool := setupPool(t)
	repo := authpostgres.NewUserRepository(pool)
	ctx := context.Background()

	email := mustEmail(t, "exists@example.com")

	exists, err := repo.ExistsByEmail(ctx, email)
	if err != nil {
		t.Fatalf("exists before save: %v", err)
	}
	if exists {
		t.Fatal("expected user to not exist")
	}

	authUser := mustAuthUserWithEmail(t, email, workflow.Active)
	if err := repo.Save(ctx, authUser); err != nil {
		t.Fatalf("save: %v", err)
	}

	exists, err = repo.ExistsByEmail(ctx, email)
	if err != nil {
		t.Fatalf("exists after save: %v", err)
	}
	if !exists {
		t.Fatal("expected user to exist")
	}
}

func TestUserRepository_FindByEmail_NotFound(t *testing.T) {
	pool := setupPool(t)
	repo := authpostgres.NewUserRepository(pool)
	ctx := context.Background()

	_, err := repo.FindByEmail(ctx, mustEmail(t, "missing@example.com"))
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestUserRepository_Save_UpdatesOnConflict(t *testing.T) {
	pool := setupPool(t)
	repo := authpostgres.NewUserRepository(pool)
	ctx := context.Background()

	authUser := mustAuthUser(t, "update@example.com", workflow.PendingEmailVerification)
	if err := repo.Save(ctx, authUser); err != nil {
		t.Fatalf("save: %v", err)
	}

	newHash, err := credential.NewPasswordHash("hash:new-password")
	if err != nil {
		t.Fatalf("hash: %v", err)
	}
	updated := user.ReconstructAuthUser(
		authUser.ID(),
		authUser.Email(),
		newHash,
		workflow.Active,
		authUser.CreatedAt(),
	)

	if err := repo.Save(ctx, updated); err != nil {
		t.Fatalf("update save: %v", err)
	}

	found, err := repo.FindByID(ctx, authUser.ID())
	if err != nil {
		t.Fatalf("find: %v", err)
	}
	if found.Workflow() != workflow.Active {
		t.Fatalf("workflow: got %q, want %q", found.Workflow(), workflow.Active)
	}
	if found.PasswordHash().String() != "hash:new-password" {
		t.Fatalf("password hash not updated")
	}
}

func TestUserRepository_Save_UniqueEmailConstraint(t *testing.T) {
	pool := setupPool(t)
	repo := authpostgres.NewUserRepository(pool)
	ctx := context.Background()

	email := mustEmail(t, "unique@example.com")
	first := mustAuthUserWithEmail(t, email, workflow.Active)
	second := mustAuthUserWithEmail(t, email, workflow.Active)

	if err := repo.Save(ctx, first); err != nil {
		t.Fatalf("save first: %v", err)
	}
	if err := repo.Save(ctx, second); err == nil {
		t.Fatal("expected unique email violation")
	}
}

func TestUserRepository_WithinTransaction_Commits(t *testing.T) {
	pool := setupPool(t)
	repo := authpostgres.NewUserRepository(pool)
	uow := platformpostgres.NewUnitOfWork(pool)
	ctx := context.Background()

	authUser := mustAuthUser(t, "tx-commit@example.com", workflow.Active)

	err := uow.WithinTransaction(ctx, func(txCtx context.Context) error {
		return repo.Save(txCtx, authUser)
	})
	if err != nil {
		t.Fatalf("transaction: %v", err)
	}

	exists, err := repo.ExistsByEmail(ctx, authUser.Email())
	if err != nil {
		t.Fatalf("exists: %v", err)
	}
	if !exists {
		t.Fatal("expected committed user")
	}
}

func TestUserRepository_WithinTransaction_RollsBack(t *testing.T) {
	pool := setupPool(t)
	repo := authpostgres.NewUserRepository(pool)
	uow := platformpostgres.NewUnitOfWork(pool)
	ctx := context.Background()

	authUser := mustAuthUser(t, "tx-rollback@example.com", workflow.Active)
	sentinel := errors.New("rollback")

	err := uow.WithinTransaction(ctx, func(txCtx context.Context) error {
		if err := repo.Save(txCtx, authUser); err != nil {
			return err
		}
		return sentinel
	})
	if !errors.Is(err, sentinel) {
		t.Fatalf("expected sentinel error, got %v", err)
	}

	exists, err := repo.ExistsByEmail(ctx, authUser.Email())
	if err != nil {
		t.Fatalf("exists: %v", err)
	}
	if exists {
		t.Fatal("expected rolled back user to be absent")
	}
}

func mustEmail(t *testing.T, raw string) credential.Email {
	t.Helper()
	email, err := credential.NewEmail(raw)
	if err != nil {
		t.Fatalf("email: %v", err)
	}
	return email
}

func mustAuthUser(t *testing.T, emailRaw string, state workflow.State) user.AuthUser {
	t.Helper()
	return mustAuthUserWithEmail(t, mustEmail(t, emailRaw), state)
}

func mustAuthUserWithEmail(t *testing.T, email credential.Email, state workflow.State) user.AuthUser {
	t.Helper()

	id, err := user.NewID(uuid.New())
	if err != nil {
		t.Fatalf("id: %v", err)
	}
	hash, err := credential.NewPasswordHash("hash:password123")
	if err != nil {
		t.Fatalf("hash: %v", err)
	}
	authUser, err := user.NewAuthUser(id, email, hash, state, time.Date(2026, 6, 11, 10, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatalf("user: %v", err)
	}
	return authUser
}

func assertAuthUserEqual(t *testing.T, want, got user.AuthUser) {
	t.Helper()

	if got.ID().String() != want.ID().String() {
		t.Fatalf("id: got %q, want %q", got.ID(), want.ID())
	}
	if got.Email().String() != want.Email().String() {
		t.Fatalf("email: got %q, want %q", got.Email(), want.Email())
	}
	if got.PasswordHash().String() != want.PasswordHash().String() {
		t.Fatalf("password hash: got %q, want %q", got.PasswordHash(), want.PasswordHash())
	}
	if got.Workflow() != want.Workflow() {
		t.Fatalf("workflow: got %q, want %q", got.Workflow(), want.Workflow())
	}
	if !got.CreatedAt().Equal(want.CreatedAt()) {
		t.Fatalf("created at: got %s, want %s", got.CreatedAt(), want.CreatedAt())
	}
}
