package credential

import "fmt"

// PasswordHash stores a credential hash. Plain passwords never enter the domain.
type PasswordHash struct {
	value string
}

func NewPasswordHash(hash string) (PasswordHash, error) {
	if hash == "" {
		return PasswordHash{}, fmt.Errorf("password hash is required")
	}
	return PasswordHash{value: hash}, nil
}

func (h PasswordHash) String() string {
	return h.value
}
