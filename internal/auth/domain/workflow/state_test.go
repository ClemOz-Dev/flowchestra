package workflow_test

import (
	"testing"

	"flowchestra/internal/auth/domain/workflow"
)

func TestState_AllowsLogin(t *testing.T) {
	tests := []struct {
		state workflow.State
		want  bool
	}{
		{workflow.Active, true},
		{workflow.PendingEmailVerification, false},
		{workflow.Pending2FA, false},
		{workflow.PendingApproval, false},
		{workflow.Blocked, false},
	}

	for _, tt := range tests {
		t.Run(string(tt.state), func(t *testing.T) {
			if got := tt.state.AllowsLogin(); got != tt.want {
				t.Fatalf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestState_BlockingReason(t *testing.T) {
	tests := []struct {
		state workflow.State
		want  string
	}{
		{workflow.Active, ""},
		{workflow.PendingEmailVerification, "email_verification_required"},
		{workflow.Pending2FA, "two_factor_required"},
		{workflow.PendingApproval, "approval_required"},
		{workflow.Blocked, "account_blocked"},
		{workflow.State("unknown"), "unknown_state"},
	}

	for _, tt := range tests {
		t.Run(string(tt.state), func(t *testing.T) {
			if got := tt.state.BlockingReason(); got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}
