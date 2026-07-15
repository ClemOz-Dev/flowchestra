package workflow

// State exposes explicit blocking reasons for auth-related processes.
type State string

const (
	Active                   State = "active"
	PendingEmailVerification State = "pending_email_verification"
	Pending2FA               State = "pending_2fa"
	PendingApproval          State = "pending_approval"
	Blocked                  State = "blocked"
)

func (s State) AllowsLogin() bool {
	return s == Active
}

func (s State) BlockingReason() string {
	switch s {
	case Active:
		return ""
	case PendingEmailVerification:
		return "email_verification_required"
	case Pending2FA:
		return "two_factor_required"
	case PendingApproval:
		return "approval_required"
	case Blocked:
		return "account_blocked"
	default:
		return "unknown_state"
	}
}
