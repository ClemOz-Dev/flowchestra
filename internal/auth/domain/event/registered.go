package event

import (
	"time"

	"flowchestra/internal/auth/domain/credential"
	"flowchestra/internal/auth/domain/user"
)

// UserRegistered is emitted when a new auth user is created.
// Domain events are distinct from audit events.
type UserRegistered struct {
	UserID     user.ID
	Email      credential.Email
	OccurredAt time.Time
}
