package application

import (
	"context"
	"time"

	"flowchestra/internal/auth/domain"
	"flowchestra/internal/auth/domain/credential"
	"flowchestra/internal/auth/domain/user"
	"flowchestra/internal/platform/apperror"
	"flowchestra/internal/platform/audit"
	"flowchestra/internal/platform/correlation"
)

type LoginInput struct {
	Email    string
	Password string
}

type LoginOutput struct {
	UserID string
	Token  string
}

type TokenIssuer interface {
	Issue(ctx context.Context, u user.AuthUser) (string, error)
}

type LoginUseCase struct {
	users  AuthUserRepository
	hasher PasswordHasher
	tokens TokenIssuer
	audit  audit.Recorder
}

func NewLoginUseCase(
	users AuthUserRepository,
	hasher PasswordHasher,
	tokens TokenIssuer,
	auditRecorder audit.Recorder,
) *LoginUseCase {
	return &LoginUseCase{
		users:  users,
		hasher: hasher,
		tokens: tokens,
		audit:  auditRecorder,
	}
}

func (uc *LoginUseCase) Execute(ctx context.Context, input LoginInput) (LoginOutput, error) {
	email, err := credential.NewEmail(input.Email)
	if err != nil {
		return LoginOutput{}, err
	}

	authUser, err := uc.users.FindByEmail(ctx, email)
	if err != nil {
		uc.recordFailure(ctx, "", domain.CodeInvalidCredentials)
		return LoginOutput{}, domain.ErrInvalidCredentials
	}

	if err := authUser.CanAuthenticate(); err != nil {
		code := domain.CodeUserBlocked
		if blocked, ok := err.(*domain.BlockedError); ok {
			uc.recordFailure(ctx, authUser.ID().String(), apperror.Code(blocked.Workflow.BlockingReason()))
			return LoginOutput{}, err
		}
		uc.recordFailure(ctx, authUser.ID().String(), code)
		return LoginOutput{}, err
	}

	if !uc.hasher.Verify(authUser.PasswordHash().String(), input.Password) {
		uc.recordFailure(ctx, authUser.ID().String(), domain.CodeInvalidCredentials)
		return LoginOutput{}, domain.ErrInvalidCredentials
	}

	token, err := uc.tokens.Issue(ctx, authUser)
	if err != nil {
		return LoginOutput{}, err
	}

	uc.recordSuccess(ctx, authUser.ID().String())

	return LoginOutput{
		UserID: authUser.ID().String(),
		Token:  token,
	}, nil
}

func (uc *LoginUseCase) recordSuccess(ctx context.Context, entityID string) {
	_ = uc.audit.Record(ctx, audit.Event{
		Type:          "auth.user.logged_in",
		ActorID:       entityID,
		EntityType:    "auth_user",
		EntityID:      entityID,
		Outcome:       audit.OutcomeSuccess,
		CorrelationID: correlation.FromContext(ctx),
		Timestamp:     time.Now().UTC(),
	})
}

func (uc *LoginUseCase) recordFailure(ctx context.Context, entityID string, reason apperror.Code) {
	_ = uc.audit.Record(ctx, audit.Event{
		Type:          "auth.user.login_failed",
		ActorID:       entityID,
		EntityType:    "auth_user",
		EntityID:      entityID,
		Outcome:       audit.OutcomeFailure,
		ReasonCode:    string(reason),
		CorrelationID: correlation.FromContext(ctx),
		Timestamp:     time.Now().UTC(),
	})
}
