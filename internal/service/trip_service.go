package service

import (
	"time"
	"travel-planner-api/internal/domain"
	"travel-planner-api/internal/storage"
)

type TripService struct {
	store storage.TripStore
}

func NewTripService(store storage.TripStore) *TripService {
	return &TripService{
		store: store,
	}
}

func (s *TripService) CreateTrip(trip domain.Trip) error {
	existingTrips, err := s.store.ListByUser(trip.UserID)
	if err != nil {
		return err
	}

	NT_StartDate, err := time.Parse("2006-01-02", trip.StartDate)
	if err != nil {
		return ErrInvalidDate
	}
	NT_EndDate, err := time.Parse("2006-01-02", trip.EndDate)
	if err != nil {
		return ErrInvalidDate
	}
	if NT_EndDate.Before(NT_StartDate) {
		return ErrEndBeforeStart
	}

	for i := range existingTrips {
		ET_StartDate, err := time.Parse("2006-01-02", existingTrips[i].StartDate)
		if err != nil {
			return ErrInvalidDate
		}
		ET_EndDate, err := time.Parse("2006-01-02", existingTrips[i].EndDate)
		if err != nil {
			return ErrInvalidDate
		}

		if !(NT_StartDate.After(ET_EndDate) || NT_EndDate.Before(ET_StartDate)) {
			return ErrTripOverlap
		}
	}
	s.store.Create(trip)
	return nil
}

func (s *TripService) GetTrips(userID string) ([]domain.Trip, error) {
	return s.store.ListByUser(userID)
}

func (s *TripService) UpdateTrip(trip domain.Trip) error {
	return s.store.Update(trip)
}

func (s *TripService) DeleteTrip(userID, tripID string) error {
	return s.store.Delete(userID, tripID)
}

func (s *TripService) TotalDays(userID string) (int, error) {
	trips, err := s.store.ListByUser(userID)
	if err != nil {
		return 0, err
	}
	sumDays := 0
	for _, v := range trips {
		startDate, err := time.Parse("2006-01-02", v.StartDate)
		if err != nil {
			return 0, err
		}
		endDate, err := time.Parse("2006-01-02", v.EndDate)
		if err != nil {
			return 0, err
		}
		sumDays += int(endDate.Sub(startDate).Hours()/24) + 1
	}
	return sumDays, nil
}
