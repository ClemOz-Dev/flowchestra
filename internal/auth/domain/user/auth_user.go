package user

import (
	"time"

	"flowchestra/internal/auth/domain"
	"flowchestra/internal/auth/domain/credential"
	"flowchestra/internal/auth/domain/workflow"
)

// AuthUser models credentials and auth workflow for the auth bounded context.
// This is intentionally separate from user.User in the user context.
type AuthUser struct {
	id           ID
	email        credential.Email
	passwordHash credential.PasswordHash
	workflow     workflow.State
	createdAt    time.Time
}

func NewAuthUser(
	id ID,
	email credential.Email,
	passwordHash credential.PasswordHash,
	state workflow.State,
	createdAt time.Time,
) (AuthUser, error) {
	if id.IsZero() {
		return AuthUser{}, domain.ErrInvalidUserID
	}
	if state == "" {
		return AuthUser{}, domain.ErrInvalidWorkflowState
	}
	return AuthUser{
		id:           id,
		email:        email,
		passwordHash: passwordHash,
		workflow:     state,
		createdAt:    createdAt,
	}, nil
}

func ReconstructAuthUser(
	id ID,
	email credential.Email,
	passwordHash credential.PasswordHash,
	state workflow.State,
	createdAt time.Time,
) AuthUser {
	return AuthUser{
		id:           id,
		email:        email,
		passwordHash: passwordHash,
		workflow:     state,
		createdAt:    createdAt,
	}
}

func (u AuthUser) ID() ID                             { return u.id }
func (u AuthUser) Email() credential.Email            { return u.email }
func (u AuthUser) PasswordHash() credential.PasswordHash { return u.passwordHash }
func (u AuthUser) Workflow() workflow.State           { return u.workflow }
func (u AuthUser) CreatedAt() time.Time               { return u.createdAt }

func (u AuthUser) CanAuthenticate() error {
	if !u.workflow.AllowsLogin() {
		return domain.NewBlockedError(u.workflow)
	}
	return nil
}
