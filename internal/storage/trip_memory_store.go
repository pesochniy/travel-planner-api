package storage

import (
	"errors"
	"travel-planner-api/internal/domain"
)

type InMemoryTripStore struct {
	trips map[string][]domain.Trip
}

func NewInMemoryTripStore() *InMemoryTripStore {
	return &InMemoryTripStore{
		trips: make(map[string][]domain.Trip),
	}
}

func (s *InMemoryTripStore) Create(trip domain.Trip) error {
	s.trips[trip.UserID] = append(s.trips[trip.UserID], trip)
	return nil
}

func (s *InMemoryTripStore) ListByUser(userID string) ([]domain.Trip, error) {
	trips := s.trips[userID]

	if trips == nil {
		return []domain.Trip{}, nil
	}

	return trips, nil
}

func (s *InMemoryTripStore) Delete(userID, tripID string) error {
	trips := s.trips[userID]

	for i, t := range trips {
		if t.ID == tripID {
			trips = append(trips[:i], trips[i+1:]...)
			s.trips[userID] = trips
			return nil
		}
	}

	return errors.New("trip not found")
}

func (s *InMemoryTripStore) Update(trip domain.Trip) error {
	trips := s.trips[trip.UserID]

	for i := range trips {
		if trips[i].ID == trip.ID {
			trips[i].Country = trip.Country
			trips[i].StartDate = trip.StartDate
			trips[i].EndDate = trip.EndDate

			s.trips[trip.UserID] = trips
			return nil
		}
	}

	return errors.New("trip not found")
}
