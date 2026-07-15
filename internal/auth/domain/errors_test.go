package domain_test

import (
	"errors"
	"testing"

	"flowchestra/internal/auth/domain"
	"flowchestra/internal/auth/domain/workflow"
)

func TestNewBlockedError(t *testing.T) {
	err := domain.NewBlockedError(workflow.PendingEmailVerification)

	var blocked *domain.BlockedError
	if !errors.As(err, &blocked) {
		t.Fatalf("expected BlockedError, got %T", err)
	}
	if blocked.Workflow != workflow.PendingEmailVerification {
		t.Fatalf("workflow: got %q", blocked.Workflow)
	}
	if blocked.Workflow.BlockingReason() != "email_verification_required" {
		t.Fatalf("reason: got %q", blocked.Workflow.BlockingReason())
	}
	if string(blocked.AppError.Code) != string(domain.CodeUserBlocked) {
		t.Fatalf("code: got %q", blocked.AppError.Code)
	}
}
