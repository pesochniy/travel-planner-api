package storage

import (
	"travel-planner-api/internal/domain"
)

type UserStore interface {
	Create(user domain.User) error
	FindByUsername(username string) (*domain.User, error)
}
