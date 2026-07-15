package application

import (
	"context"
	"time"

	"flowchestra/internal/auth/domain"
	"flowchestra/internal/auth/domain/credential"
	"flowchestra/internal/auth/domain/event"
	"flowchestra/internal/auth/domain/user"
	"flowchestra/internal/auth/domain/workflow"
	"flowchestra/internal/platform/apperror"
	"flowchestra/internal/platform/audit"
	"flowchestra/internal/platform/correlation"

	"github.com/google/uuid"
)

type RegisterInput struct {
	Email    string
	Password string
}

type RegisterOutput struct {
	UserID string
}

type RegisterUseCase struct {
	users      AuthUserRepository
	hasher     PasswordHasher
	audit      audit.Recorder
	events     EventDispatcher
	unitOfWork UnitOfWork
}

func NewRegisterUseCase(
	users AuthUserRepository,
	hasher PasswordHasher,
	auditRecorder audit.Recorder,
	events EventDispatcher,
	unitOfWork UnitOfWork,
) *RegisterUseCase {
	return &RegisterUseCase{
		users:      users,
		hasher:     hasher,
		audit:      auditRecorder,
		events:     events,
		unitOfWork: unitOfWork,
	}
}

func (uc *RegisterUseCase) Execute(ctx context.Context, input RegisterInput) (RegisterOutput, error) {
	email, err := credential.NewEmail(input.Email)
	if err != nil {
		return RegisterOutput{}, err
	}

	return uc.execute(ctx, email, input.Password)
}

func (uc *RegisterUseCase) execute(ctx context.Context, email credential.Email, plainPassword string) (RegisterOutput, error) {
	var output RegisterOutput

	err := uc.unitOfWork.WithinTransaction(ctx, func(txCtx context.Context) error {
		exists, err := uc.users.ExistsByEmail(txCtx, email)
		if err != nil {
			return err
		}
		if exists {
			uc.recordAudit(txCtx, "", audit.OutcomeFailure, domain.CodeEmailAlreadyUsed)
			return domain.ErrEmailAlreadyUsed
		}

		hash, err := uc.hasher.Hash(plainPassword)
		if err != nil {
			return err
		}
		passwordHash, err := credential.NewPasswordHash(hash)
		if err != nil {
			return err
		}

		userID, err := user.NewID(uuid.New())
		if err != nil {
			return err
		}

		authUser, err := user.NewAuthUser(
			userID,
			email,
			passwordHash,
			workflow.PendingEmailVerification,
			time.Now().UTC(),
		)
		if err != nil {
			return err
		}

		if err := uc.users.Save(txCtx, authUser); err != nil {
			return err
		}

		if err := uc.events.Dispatch(txCtx, event.UserRegistered{
			UserID:     authUser.ID(),
			Email:      authUser.Email(),
			OccurredAt: authUser.CreatedAt(),
		}); err != nil {
			return err
		}

		uc.recordAudit(txCtx, authUser.ID().String(), audit.OutcomeSuccess, "")
		output = RegisterOutput{UserID: authUser.ID().String()}
		return nil
	})
	if err != nil {
		return RegisterOutput{}, err
	}

	return output, nil
}

func (uc *RegisterUseCase) recordAudit(ctx context.Context, entityID string, outcome audit.Outcome, reasonCode apperror.Code) {
	_ = uc.audit.Record(ctx, audit.Event{
		Type:          "auth.user.registered",
		ActorID:       entityID,
		EntityType:    "auth_user",
		EntityID:      entityID,
		Outcome:       outcome,
		ReasonCode:    string(reasonCode),
		CorrelationID: correlation.FromContext(ctx),
		Timestamp:     time.Now().UTC(),
	})
}
