package storage

import "errors"

type InMemoryTokenStore struct {
	tokens map[string]string
}

func NewInMemoryTokenStore() *InMemoryTokenStore {
	return &InMemoryTokenStore{
		tokens: make(map[string]string),
	}
}

func (s *InMemoryTokenStore) Save(token string, userID string) error {
	s.tokens[token] = userID
	return nil
}

func (s *InMemoryTokenStore) GetUserID(token string) (string, error) {
	userID, exists := s.tokens[token]
	if !exists {
		return "", errors.New("token not found")
	}

	return userID, nil
}

func (s *InMemoryTokenStore) Delete(token string) error {
	if _, exists := s.tokens[token]; !exists {
		return errors.New("token not found")
	}

	delete(s.tokens, token)
	return nil
}
