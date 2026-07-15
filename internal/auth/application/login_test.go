package application_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"flowchestra/internal/auth/application"
	"flowchestra/internal/auth/application/fake"
	"flowchestra/internal/auth/domain"
	"flowchestra/internal/auth/domain/credential"
	"flowchestra/internal/auth/domain/user"
	"flowchestra/internal/auth/domain/workflow"
	"flowchestra/internal/platform/audit"
	"flowchestra/internal/platform/correlation"

	"github.com/google/uuid"
)

func seedUser(t *testing.T, state workflow.State, plainPassword string) user.AuthUser {
	t.Helper()

	id, err := user.NewID(uuid.New())
	if err != nil {
		t.Fatalf("id: %v", err)
	}
	email, err := credential.NewEmail("user@example.com")
	if err != nil {
		t.Fatalf("email: %v", err)
	}
	hash, err := credential.NewPasswordHash("hash:" + plainPassword)
	if err != nil {
		t.Fatalf("hash: %v", err)
	}
	authUser, err := user.NewAuthUser(id, email, hash, state, time.Now().UTC())
	if err != nil {
		t.Fatalf("user: %v", err)
	}
	return authUser
}

func TestLoginUseCase_Execute(t *testing.T) {
	ctx := correlation.WithID(context.Background(), "corr-login")

	t.Run("logs in active user", func(t *testing.T) {
		repo := fake.NewUserRepository()
		auditRecorder := fake.NewAuditRecorder()
		authUser := seedUser(t, workflow.Active, "password123")
		repo.Seed(authUser)

		issuer := fake.NewTokenIssuer()
		uc := application.NewLoginUseCase(repo, fake.NewHasher(), issuer, auditRecorder)

		out, err := uc.Execute(ctx, application.LoginInput{
			Email:    "user@example.com",
			Password: "password123",
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if out.UserID != authUser.ID().String() {
			t.Fatalf("user id: got %q, want %q", out.UserID, authUser.ID())
		}
		if out.Token != "jwt-token:"+authUser.ID().String() {
			t.Fatalf("token: got %q", out.Token)
		}

		last, ok := auditRecorder.Last()
		if !ok {
			t.Fatal("expected audit event")
		}
		if last.Type != "auth.user.logged_in" {
			t.Fatalf("audit type: got %q", last.Type)
		}
		if last.Outcome != audit.OutcomeSuccess {
			t.Fatalf("audit outcome: got %q", last.Outcome)
		}
	})

	t.Run("rejects unknown email", func(t *testing.T) {
		auditRecorder := fake.NewAuditRecorder()
		uc := application.NewLoginUseCase(
			fake.NewUserRepository(),
			fake.NewHasher(),
			fake.NewTokenIssuer(),
			auditRecorder,
		)

		_, err := uc.Execute(ctx, application.LoginInput{
			Email:    "unknown@example.com",
			Password: "password123",
		})
		if !errors.Is(err, domain.ErrInvalidCredentials) {
			t.Fatalf("got %v, want ErrInvalidCredentials", err)
		}

		last, ok := auditRecorder.Last()
		if !ok {
			t.Fatal("expected audit event")
		}
		if last.Type != "auth.user.login_failed" {
			t.Fatalf("audit type: got %q", last.Type)
		}
		if last.ReasonCode != string(domain.CodeInvalidCredentials) {
			t.Fatalf("reason code: got %q", last.ReasonCode)
		}
	})

	t.Run("rejects wrong password", func(t *testing.T) {
		repo := fake.NewUserRepository()
		auditRecorder := fake.NewAuditRecorder()
		repo.Seed(seedUser(t, workflow.Active, "password123"))

		uc := application.NewLoginUseCase(repo, fake.NewHasher(), fake.NewTokenIssuer(), auditRecorder)

		_, err := uc.Execute(ctx, application.LoginInput{
			Email:    "user@example.com",
			Password: "wrong-password",
		})
		if !errors.Is(err, domain.ErrInvalidCredentials) {
			t.Fatalf("got %v, want ErrInvalidCredentials", err)
		}
	})

	t.Run("rejects blocked workflow", func(t *testing.T) {
		repo := fake.NewUserRepository()
		auditRecorder := fake.NewAuditRecorder()
		repo.Seed(seedUser(t, workflow.PendingEmailVerification, "password123"))

		uc := application.NewLoginUseCase(repo, fake.NewHasher(), fake.NewTokenIssuer(), auditRecorder)

		_, err := uc.Execute(ctx, application.LoginInput{
			Email:    "user@example.com",
			Password: "password123",
		})

		var blocked *domain.BlockedError
		if !errors.As(err, &blocked) {
			t.Fatalf("expected BlockedError, got %v", err)
		}
		if blocked.Workflow.BlockingReason() != "email_verification_required" {
			t.Fatalf("reason: got %q", blocked.Workflow.BlockingReason())
		}

		last, ok := auditRecorder.Last()
		if !ok {
			t.Fatal("expected audit event")
		}
		if last.ReasonCode != "email_verification_required" {
			t.Fatalf("audit reason: got %q", last.ReasonCode)
		}
	})
}
