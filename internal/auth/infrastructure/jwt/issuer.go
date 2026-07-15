package jwt

import (
	"context"
	"fmt"
	"time"

	"flowchestra/internal/auth/application"
	"flowchestra/internal/auth/domain/user"

	"github.com/golang-jwt/jwt/v5"
)

type Issuer struct {
	secret []byte
	ttl    time.Duration
}

func NewIssuer(secret string, ttl time.Duration) *Issuer {
	return &Issuer{secret: []byte(secret), ttl: ttl}
}

type claims struct {
	jwt.RegisteredClaims
	Email string `json:"email"`
}

func (i *Issuer) Issue(_ context.Context, u user.AuthUser) (string, error) {
	now := time.Now().UTC()
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   u.ID().String(),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(i.ttl)),
		},
		Email: u.Email().String(),
	})
	return token.SignedString(i.secret)
}

func (i *Issuer) Parse(tokenString string) (user.ID, error) {
	parsed, err := jwt.ParseWithClaims(tokenString, &claims{}, func(t *jwt.Token) (any, error) {
		if t.Method != jwt.SigningMethodHS256 {
			return nil, fmt.Errorf("unexpected signing method")
		}
		return i.secret, nil
	})
	if err != nil {
		return user.ID{}, err
	}
	claims, ok := parsed.Claims.(*claims)
	if !ok || !parsed.Valid {
		return user.ID{}, fmt.Errorf("invalid token")
	}
	return user.ParseID(claims.Subject)
}

var _ application.TokenIssuer = (*Issuer)(nil)
