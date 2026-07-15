package user_test

import (
	"errors"
	"testing"
	"time"

	"flowchestra/internal/auth/domain"
	"flowchestra/internal/auth/domain/credential"
	"flowchestra/internal/auth/domain/user"
	"flowchestra/internal/auth/domain/workflow"

	"github.com/google/uuid"
)

func mustEmail(t *testing.T, raw string) credential.Email {
	t.Helper()
	email, err := credential.NewEmail(raw)
	if err != nil {
		t.Fatalf("email: %v", err)
	}
	return email
}

func mustHash(t *testing.T) credential.PasswordHash {
	t.Helper()
	hash, err := credential.NewPasswordHash("hashed-password")
	if err != nil {
		t.Fatalf("hash: %v", err)
	}
	return hash
}

func mustID(t *testing.T) user.ID {
	t.Helper()
	id, err := user.NewID(uuid.New())
	if err != nil {
		t.Fatalf("id: %v", err)
	}
	return id
}

func TestNewAuthUser(t *testing.T) {
	t.Run("creates valid user", func(t *testing.T) {
		createdAt := time.Date(2026, 1, 15, 10, 0, 0, 0, time.UTC)
		authUser, err := user.NewAuthUser(
			mustID(t),
			mustEmail(t, "user@example.com"),
			mustHash(t),
			workflow.PendingEmailVerification,
			createdAt,
		)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if authUser.Email().String() != "user@example.com" {
			t.Fatalf("unexpected email: %s", authUser.Email())
		}
		if authUser.Workflow() != workflow.PendingEmailVerification {
			t.Fatalf("unexpected workflow: %s", authUser.Workflow())
		}
		if !authUser.CreatedAt().Equal(createdAt) {
			t.Fatalf("unexpected created at: %s", authUser.CreatedAt())
		}
	})

	t.Run("rejects zero id", func(t *testing.T) {
		_, err := user.NewAuthUser(
			user.ID{},
			mustEmail(t, "user@example.com"),
			mustHash(t),
			workflow.Active,
			time.Now().UTC(),
		)
		if !errors.Is(err, domain.ErrInvalidUserID) {
			t.Fatalf("got %v, want ErrInvalidUserID", err)
		}
	})

	t.Run("rejects empty workflow", func(t *testing.T) {
		_, err := user.NewAuthUser(
			mustID(t),
			mustEmail(t, "user@example.com"),
			mustHash(t),
			workflow.State(""),
			time.Now().UTC(),
		)
		if !errors.Is(err, domain.ErrInvalidWorkflowState) {
			t.Fatalf("got %v, want ErrInvalidWorkflowState", err)
		}
	})
}

func TestAuthUser_CanAuthenticate(t *testing.T) {
	tests := []struct {
		name      string
		workflow  workflow.State
		wantErr   bool
		wantCode  string
		wantReason string
	}{
		{
			name:     "active user can authenticate",
			workflow: workflow.Active,
		},
		{
			name:       "pending email verification is blocked",
			workflow:   workflow.PendingEmailVerification,
			wantErr:    true,
			wantCode:   string(domain.CodeUserBlocked),
			wantReason: "email_verification_required",
		},
		{
			name:       "pending 2fa is blocked",
			workflow:   workflow.Pending2FA,
			wantErr:    true,
			wantCode:   string(domain.CodeUserBlocked),
			wantReason: "two_factor_required",
		},
		{
			name:       "blocked account is blocked",
			workflow:   workflow.Blocked,
			wantErr:    true,
			wantCode:   string(domain.CodeUserBlocked),
			wantReason: "account_blocked",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			authUser, err := user.NewAuthUser(
				mustID(t),
				mustEmail(t, "user@example.com"),
				mustHash(t),
				tt.workflow,
				time.Now().UTC(),
			)
			if err != nil {
				t.Fatalf("setup: %v", err)
			}

			err = authUser.CanAuthenticate()
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error")
				}
				var blocked *domain.BlockedError
				if !errors.As(err, &blocked) {
					t.Fatalf("expected BlockedError, got %T", err)
				}
				if string(blocked.AppError.Code) != tt.wantCode {
					t.Fatalf("code: got %q, want %q", blocked.AppError.Code, tt.wantCode)
				}
				if blocked.Workflow.BlockingReason() != tt.wantReason {
					t.Fatalf("reason: got %q, want %q", blocked.Workflow.BlockingReason(), tt.wantReason)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}
