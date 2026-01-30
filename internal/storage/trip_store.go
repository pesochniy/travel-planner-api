package storage

import (
	"travel-planner-api/internal/domain"
)

type TripStore interface {
	Create(trip domain.Trip) error
	ListByUser(userID string) ([]domain.Trip, error)
	Delete(userID, tripID string) error
	Update(trip domain.Trip) error
}
