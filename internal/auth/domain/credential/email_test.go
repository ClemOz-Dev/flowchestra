package credential_test

import (
	"testing"

	"flowchestra/internal/auth/domain/credential"
)

func TestNewEmail(t *testing.T) {
	tests := []struct {
		name    string
		raw     string
		want    string
		wantErr bool
	}{
		{
			name: "normalizes and validates",
			raw:  "  User@Example.COM ",
			want: "user@example.com",
		},
		{
			name:    "rejects empty",
			raw:     "   ",
			wantErr: true,
		},
		{
			name:    "rejects invalid format",
			raw:     "not-an-email",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			email, err := credential.NewEmail(tt.raw)
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got := email.String(); got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}
