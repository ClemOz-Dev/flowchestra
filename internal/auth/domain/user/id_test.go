package user_test

import (
	"testing"

	"flowchestra/internal/auth/domain/user"

	"github.com/google/uuid"
)

func TestNewID(t *testing.T) {
	t.Run("accepts valid uuid", func(t *testing.T) {
		raw := uuid.New()
		id, err := user.NewID(raw)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if id.String() != raw.String() {
			t.Fatalf("got %q, want %q", id.String(), raw.String())
		}
		if id.UUID() != raw {
			t.Fatal("UUID mismatch")
		}
	})

	t.Run("rejects nil uuid", func(t *testing.T) {
		if _, err := user.NewID(uuid.Nil); err == nil {
			t.Fatal("expected error")
		}
	})
}

func TestParseID(t *testing.T) {
	raw := uuid.New()

	t.Run("parses valid string", func(t *testing.T) {
		id, err := user.ParseID(raw.String())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if id.String() != raw.String() {
			t.Fatalf("got %q, want %q", id.String(), raw.String())
		}
	})

	t.Run("rejects invalid string", func(t *testing.T) {
		if _, err := user.ParseID("not-a-uuid"); err == nil {
			t.Fatal("expected error")
		}
	})
}

func TestID_IsZero(t *testing.T) {
	zero := user.ID{}
	if !zero.IsZero() {
		t.Fatal("expected zero ID")
	}

	id, _ := user.NewID(uuid.New())
	if id.IsZero() {
		t.Fatal("expected non-zero ID")
	}
}
