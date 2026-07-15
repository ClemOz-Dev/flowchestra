package fake

import (
	"context"
	"fmt"
	"sync"

	"flowchestra/internal/auth/domain/credential"
	"flowchestra/internal/auth/domain/user"
)

type UserRepository struct {
	mu    sync.Mutex
	byID  map[string]user.AuthUser
	byEmail map[string]user.AuthUser
}

func NewUserRepository() *UserRepository {
	return &UserRepository{
		byID:    make(map[string]user.AuthUser),
		byEmail: make(map[string]user.AuthUser),
	}
}

func (r *UserRepository) Seed(users ...user.AuthUser) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, u := range users {
		r.byID[u.ID().String()] = u
		r.byEmail[u.Email().String()] = u
	}
}

func (r *UserRepository) FindByEmail(_ context.Context, email credential.Email) (user.AuthUser, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	u, ok := r.byEmail[email.String()]
	if !ok {
		return user.AuthUser{}, fmt.Errorf("auth user not found")
	}
	return u, nil
}

func (r *UserRepository) FindByID(_ context.Context, id user.ID) (user.AuthUser, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	u, ok := r.byID[id.String()]
	if !ok {
		return user.AuthUser{}, fmt.Errorf("auth user not found")
	}
	return u, nil
}

func (r *UserRepository) Save(_ context.Context, u user.AuthUser) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.byID[u.ID().String()] = u
	r.byEmail[u.Email().String()] = u
	return nil
}

func (r *UserRepository) ExistsByEmail(_ context.Context, email credential.Email) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	_, ok := r.byEmail[email.String()]
	return ok, nil
}
