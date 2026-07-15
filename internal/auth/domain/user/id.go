package user

import (
	"fmt"

	"github.com/google/uuid"
)

// ID identifies an authenticated user within the auth context.
type ID struct {
	value uuid.UUID
}

func NewID(id uuid.UUID) (ID, error) {
	if id == uuid.Nil {
		return ID{}, fmt.Errorf("user id cannot be nil")
	}
	return ID{value: id}, nil
}

func ParseID(raw string) (ID, error) {
	id, err := uuid.Parse(raw)
	if err != nil {
		return ID{}, fmt.Errorf("invalid user id: %w", err)
	}
	return NewID(id)
}

func (id ID) String() string {
	return id.value.String()
}

func (id ID) UUID() uuid.UUID {
	return id.value
}

func (id ID) IsZero() bool {
	return id.value == uuid.Nil
}
