package fake

import (
	"context"

	"flowchestra/internal/auth/domain/user"
)

type TokenIssuer struct {
	Token string
}

func NewTokenIssuer() *TokenIssuer {
	return &TokenIssuer{Token: "jwt-token"}
}

func (i *TokenIssuer) Issue(_ context.Context, u user.AuthUser) (string, error) {
	return i.Token + ":" + u.ID().String(), nil
}
