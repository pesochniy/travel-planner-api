package storage

import (
	"errors"
	"travel-planner-api/internal/domain"
)

type InMemoryUserStore struct {
	users map[string]domain.User
}

func NewInMemoryUserStore() *InMemoryUserStore {
	return &InMemoryUserStore{
		users: make(map[string]domain.User),
	}
}

func (s *InMemoryUserStore) Create(user domain.User) error {
	if _, exists := s.users[user.Username]; exists {
		return errors.New("user already exists")
	}
	s.users[user.Username] = user
	return nil
}

func (s *InMemoryUserStore) FindByUsername(username string) (*domain.User, error) {
	user, exists := s.users[username]
	if !exists {
		return nil, errors.New("user not found")
	}

	return &user, nil
}
