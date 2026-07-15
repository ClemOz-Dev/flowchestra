package application_test

import (
	"context"
	"errors"
	"testing"

	"flowchestra/internal/auth/application"
	"flowchestra/internal/auth/application/fake"
	"flowchestra/internal/auth/domain"
	"flowchestra/internal/auth/domain/credential"
	"flowchestra/internal/platform/audit"
	"flowchestra/internal/platform/correlation"
)

func TestRegisterUseCase_Execute(t *testing.T) {
	ctx := correlation.WithID(context.Background(), "corr-register")

	t.Run("registers new user", func(t *testing.T) {
		repo := fake.NewUserRepository()
		events := fake.NewEventDispatcher()
		auditRecorder := fake.NewAuditRecorder()

		uc := application.NewRegisterUseCase(
			repo,
			fake.NewHasher(),
			auditRecorder,
			events,
			fake.NewUnitOfWork(),
		)

		out, err := uc.Execute(ctx, application.RegisterInput{
			Email:    "user@example.com",
			Password: "password123",
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if out.UserID == "" {
			t.Fatal("expected user id")
		}

		email, _ := credential.NewEmail("user@example.com")
		exists, err := repo.ExistsByEmail(ctx, email)
		if err != nil {
			t.Fatalf("exists: %v", err)
		}
		if !exists {
			t.Fatal("expected user to be saved")
		}
		if events.Count() != 1 {
			t.Fatalf("expected 1 domain event, got %d", events.Count())
		}

		last, ok := auditRecorder.Last()
		if !ok {
			t.Fatal("expected audit event")
		}
		if last.Type != "auth.user.registered" {
			t.Fatalf("audit type: got %q", last.Type)
		}
		if last.Outcome != audit.OutcomeSuccess {
			t.Fatalf("audit outcome: got %q", last.Outcome)
		}
		if last.CorrelationID != "corr-register" {
			t.Fatalf("correlation id: got %q", last.CorrelationID)
		}
	})

	t.Run("rejects duplicate email", func(t *testing.T) {
		repo := fake.NewUserRepository()
		auditRecorder := fake.NewAuditRecorder()

		uc := application.NewRegisterUseCase(
			repo,
			fake.NewHasher(),
			auditRecorder,
			fake.NewEventDispatcher(),
			fake.NewUnitOfWork(),
		)

		input := application.RegisterInput{
			Email:    "dup@example.com",
			Password: "password123",
		}
		if _, err := uc.Execute(ctx, input); err != nil {
			t.Fatalf("first register: %v", err)
		}

		_, err := uc.Execute(ctx, input)
		if !errors.Is(err, domain.ErrEmailAlreadyUsed) {
			t.Fatalf("got %v, want ErrEmailAlreadyUsed", err)
		}

		last, ok := auditRecorder.Last()
		if !ok {
			t.Fatal("expected audit event")
		}
		if last.Outcome != audit.OutcomeFailure {
			t.Fatalf("audit outcome: got %q", last.Outcome)
		}
		if last.ReasonCode != string(domain.CodeEmailAlreadyUsed) {
			t.Fatalf("reason code: got %q", last.ReasonCode)
		}
	})

	t.Run("rejects invalid email", func(t *testing.T) {
		uc := application.NewRegisterUseCase(
			fake.NewUserRepository(),
			fake.NewHasher(),
			fake.NewAuditRecorder(),
			fake.NewEventDispatcher(),
			fake.NewUnitOfWork(),
		)

		_, err := uc.Execute(ctx, application.RegisterInput{
			Email:    "not-an-email",
			Password: "password123",
		})
		if err == nil {
			t.Fatal("expected validation error")
		}
	})
}
