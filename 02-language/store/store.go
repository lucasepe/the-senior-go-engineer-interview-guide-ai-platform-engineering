// Package store demonstrates a small consumer-owned interface.
package store

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

// ErrUserNotFound reports that a user does not exist.
var ErrUserNotFound = errors.New("user not found")

// User is the domain value returned by Service.
type User struct {
	ID   string
	Name string
}

// UserFinder describes only the behavior required by Service.
type UserFinder interface {
	FindByID(ctx context.Context, id string) (User, error)
}

// Service provides user-related operations.
type Service struct {
	users UserFinder
}

// NewService constructs a Service with its required dependency.
func NewService(users UserFinder) *Service {
	return &Service{users: users}
}

// Greeting returns a greeting for the requested user.
func (s *Service) Greeting(ctx context.Context, id string) (string, error) {
	user, err := s.users.FindByID(ctx, id)
	if err != nil {
		return "", fmt.Errorf("find user %q: %w", id, err)
	}
	return "Hello, " + user.Name, nil
}

// MemoryStore is a concurrency-safe in-memory UserFinder.
type MemoryStore struct {
	mu    sync.RWMutex
	users map[string]User
}

// NewMemoryStore creates a store containing independent copies of users.
func NewMemoryStore(users []User) *MemoryStore {
	items := make(map[string]User, len(users))
	for _, user := range users {
		items[user.ID] = user
	}
	return &MemoryStore{users: items}
}

// FindByID returns a user or ErrUserNotFound.
func (s *MemoryStore) FindByID(ctx context.Context, id string) (User, error) {
	if err := ctx.Err(); err != nil {
		return User{}, err
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	user, ok := s.users[id]
	if !ok {
		return User{}, ErrUserNotFound
	}
	return user, nil
}
