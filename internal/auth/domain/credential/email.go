package credential

import (
	"fmt"
	"net/mail"
	"strings"
)

// Email is a normalized email address.
type Email struct {
	value string
}

func NewEmail(raw string) (Email, error) {
	normalized := strings.TrimSpace(strings.ToLower(raw))
	if normalized == "" {
		return Email{}, fmt.Errorf("email is required")
	}
	addr, err := mail.ParseAddress(normalized)
	if err != nil {
		return Email{}, fmt.Errorf("invalid email: %w", err)
	}
	return Email{value: addr.Address}, nil
}

func (e Email) String() string {
	return e.value
}
