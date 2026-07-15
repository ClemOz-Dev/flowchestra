package domain

import (
	"flowchestra/internal/auth/domain/workflow"
	"flowchestra/internal/platform/apperror"
)

const (
	CodeEmailAlreadyUsed     apperror.Code = "EMAIL_ALREADY_USED"
	CodeInvalidCredentials   apperror.Code = "INVALID_CREDENTIALS"
	CodeOTPExpired           apperror.Code = "OTP_EXPIRED"
	CodeUserBlocked          apperror.Code = "USER_BLOCKED"
	CodeInvalidUserID        apperror.Code = "INVALID_USER_ID"
	CodeInvalidWorkflowState apperror.Code = "INVALID_WORKFLOW_STATE"
)

var (
	ErrEmailAlreadyUsed     = apperror.New(CodeEmailAlreadyUsed, "email is already registered")
	ErrInvalidCredentials   = apperror.New(CodeInvalidCredentials, "invalid email or password")
	ErrOTPExpired           = apperror.New(CodeOTPExpired, "one-time password has expired")
	ErrInvalidUserID        = apperror.New(CodeInvalidUserID, "invalid user id")
	ErrInvalidWorkflowState = apperror.New(CodeInvalidWorkflowState, "invalid workflow state")
)

// BlockedError carries the specific workflow blocking reason.
type BlockedError struct {
	AppError *apperror.Error
	Workflow workflow.State
}

func (e *BlockedError) Error() string {
	return e.AppError.Error()
}

func (e *BlockedError) Unwrap() error {
	return e.AppError
}

func NewBlockedError(state workflow.State) *BlockedError {
	return &BlockedError{
		AppError: apperror.New(CodeUserBlocked, "user account is blocked"),
		Workflow: state,
	}
}
