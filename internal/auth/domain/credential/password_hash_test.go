package credential_test

import (
	"testing"

	"flowchestra/internal/auth/domain/credential"
)

func TestNewPasswordHash(t *testing.T) {
	t.Run("accepts non-empty hash", func(t *testing.T) {
		hash, err := credential.NewPasswordHash("$2a$10$hash")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got := hash.String(); got != "$2a$10$hash" {
			t.Fatalf("got %q", got)
		}
	})

	t.Run("rejects empty hash", func(t *testing.T) {
		if _, err := credential.NewPasswordHash(""); err == nil {
			t.Fatal("expected error")
		}
	})
}
